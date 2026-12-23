package identity

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/authn"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/response"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type verifier interface {
	Verify(context.Context, string) (authn.Identity, error)
}

type identityKey struct{}

type accounts interface {
	Profile(context.Context, pgtype.UUID, bool) (Profile, error)
	Memberships(context.Context, pgtype.UUID) ([]Membership, error)
	Membership(context.Context, pgtype.UUID, pgtype.UUID) (Membership, error)
}

type handler struct {
	v      verifier
	store  accounts
	mu     sync.Mutex
	window time.Time
	counts map[[16]byte]int
}

func Routes(v verifier, store accounts) http.Handler {
	h := &handler{v: v, store: store}
	r := chi.NewRouter()
	r.Use(h.authenticate)
	r.Get("/me", h.profile(false))
	r.Post("/profile/sync", h.profile(true))
	r.Get("/memberships", h.memberships)
	r.Get("/memberships/{businessID}", h.membership)
	return r
}

func DisabledRoutes() http.Handler { return Routes(nil, nil) }

func (h *handler) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if h.v == nil || h.store == nil {
			response.Error(w, http.StatusServiceUnavailable, "auth_disabled", "Account access is unavailable.")
			return
		}
		values := r.Header.Values("Authorization")
		if len(values) == 1 {
			scheme, token, ok := strings.Cut(values[0], " ")
			if ok && strings.EqualFold(scheme, "Bearer") && len(token) <= 8192 && token != "" && !strings.ContainsAny(token, " \t\r\n,") {
				if id, err := h.v.Verify(r.Context(), token); err == nil {
					next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityKey{}, id)))
					return
				}
			}
		}
		w.Header().Set("WWW-Authenticate", "Bearer")
		response.Error(w, http.StatusUnauthorized, "authentication_required", "Sign in to continue.")
	})
}

func subject(r *http.Request) pgtype.UUID {
	return r.Context().Value(identityKey{}).(authn.Identity).Subject
}

func (h *handler) allowSync(subject pgtype.UUID) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	if !now.Before(h.window) {
		h.window = now.Add(time.Minute)
		h.counts = make(map[[16]byte]int)
	}
	count, known := h.counts[subject.Bytes]
	if count >= 10 || (!known && len(h.counts) >= 4096) {
		return false
	}
	h.counts[subject.Bytes] = count + 1
	return true
}

func (h *handler) profile(sync bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := subject(r)
		if sync {
			if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
				response.Error(w, http.StatusBadRequest, "unexpected_body", "This operation does not accept profile attributes.")
				return
			}
			if !h.allowSync(id) {
				w.Header().Set("Retry-After", "60")
				response.Error(w, http.StatusTooManyRequests, "rate_limited", "Wait a minute before trying again.")
				return
			}
		}
		value, err := h.store.Profile(r.Context(), id, sync)
		send(w, value, err)
	}
}

func (h *handler) memberships(w http.ResponseWriter, r *http.Request) {
	value, err := h.store.Memberships(r.Context(), subject(r))
	send(w, value, err)
}

func (h *handler) membership(w http.ResponseWriter, r *http.Request) {
	business, ok := authn.ParseID(chi.URLParam(r, "businessID"))
	if !ok {
		response.Error(w, http.StatusBadRequest, "invalid_business", "The business identifier is invalid.")
		return
	}
	value, err := h.store.Membership(r.Context(), subject(r), business)
	send(w, value, err)
}

func send(w http.ResponseWriter, data any, err error) {
	switch {
	case err == nil:
		response.JSON(w, http.StatusOK, map[string]any{"data": data, "request_id": w.Header().Get("X-Request-ID")})
	case errors.Is(err, ErrProfileMissing):
		response.Error(w, http.StatusNotFound, "profile_missing", "Set up your account profile to continue.")
	case errors.Is(err, ErrForbidden):
		response.Error(w, http.StatusForbidden, "access_denied", "You do not have access to this resource.")
	default:
		response.Error(w, http.StatusServiceUnavailable, "account_unavailable", "Account information is temporarily unavailable.")
	}
}
