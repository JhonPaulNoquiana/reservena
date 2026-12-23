import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { Providers } from '@/app/providers';
import { ErrorBoundary } from '@/components/shared/error-boundary';
import { appRoutes } from '@/routes/routes';
import { ApiError } from '@/lib/api-client';

const response = {
  data: { status: 'ok', service: 'reservena-api' },
  request_id: 'test-request-123',
};
function mount(path = '/', development = true) {
  const router = createMemoryRouter(
    appRoutes({ apiBaseUrl: 'http://localhost:8080/api/v1', development }),
    { initialEntries: [path] },
  );
  return render(
    <Providers>
      <RouterProvider router={router} />
    </Providers>,
  );
}

describe('welcome and routing', () => {
  beforeAll(async () => {
    await import('@/features/health/development-status');
  });
  it('shows an actionable timeout state', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockRejectedValue(
          new ApiError('timeout', 'The backend took too long to respond.'),
        ),
    );
    mount();
    expect(await screen.findByText('Backend request timed out')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Check again' })).toBeEnabled();
  });
  it('uses the safe route error page instead of exposing loader errors', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {});
    const routes = appRoutes({
      apiBaseUrl: 'http://localhost:8080/api/v1',
      development: false,
    });
    const root = routes[0];
    if (!root) throw new Error('Missing root route');
    root.loader = () => {
      throw new Error('private loader detail');
    };
    const router = createMemoryRouter(routes, { initialEntries: ['/'] });
    render(<RouterProvider router={router} />);
    expect(
      await screen.findByRole('heading', { name: 'Something went wrong.' }),
    ).toBeVisible();
    expect(screen.queryByText('private loader detail')).not.toBeInTheDocument();
  });
  it('renders the brand, both taglines and the validated connection state', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(Response.json(response)));
    mount();
    expect(
      screen.getByRole('heading', { name: 'Book local. Book easy.' }),
    ).toBeVisible();
    expect(screen.getByText('Ayaw nag hulat, ReserveNa!')).toHaveAttribute(
      'lang',
      'ceb',
    );
    expect(screen.getByRole('link', { name: 'ReserveNa home' })).toBeVisible();
    expect(await screen.findByText('Backend connected')).toBeVisible();
  });
  it('keeps the welcome page usable when the backend is unavailable, then retries successfully', async () => {
    const fetchMock = vi
      .fn()
      .mockRejectedValueOnce(new TypeError('network failed'))
      .mockResolvedValue(Response.json(response));
    vi.stubGlobal('fetch', fetchMock);
    mount();
    expect(await screen.findByText('Backend unavailable')).toBeVisible();
    expect(screen.getByRole('heading')).toBeVisible();
    expect(fetchMock).toHaveBeenCalledTimes(1);
    await userEvent.click(screen.getByRole('button', { name: 'Check again' }));
    expect(await screen.findByText('Backend connected')).toBeVisible();
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });
  it('never shows connected while a real check is pending', async () => {
    vi.stubGlobal('fetch', () => new Promise(() => {}));
    mount();
    expect(await screen.findByText('Checking backend…')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Check again' })).toBeDisabled();
    expect(screen.queryByText('Backend connected')).not.toBeInTheDocument();
  });
  it.each([
    'invalid json',
    '{"data":{"status":"ok","service":"different"},"request_id":"test-request-123"}',
    '{}',
  ])('rejects invalid health payload: %s', async (body) => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(body)));
    mount();
    expect(await screen.findByText('Invalid backend response')).toBeVisible();
    expect(screen.queryByText('Backend connected')).not.toBeInTheDocument();
  });
  it('shows backend failure for non-success HTTP responses', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(
          Response.json({ code: 'internal_error' }, { status: 500 }),
        ),
    );
    mount();
    expect(await screen.findByText('Backend unavailable')).toBeVisible();
  });
  it('renders no development information or health requests in production mode', async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal('fetch', fetchMock);
    mount('/', false);
    expect(
      screen.queryByLabelText('Development environment'),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: 'Check again' }),
    ).not.toBeInTheDocument();
    await waitFor(() => expect(screen.getByRole('heading')).toBeVisible());
    expect(fetchMock).not.toHaveBeenCalled();
  });
  it('routes unknown URLs to a working return-home link', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(Response.json(response)));
    mount('/missing');
    expect(
      screen.getByRole('heading', { name: 'This page isn’t here.' }),
    ).toBeVisible();
    await userEvent.click(screen.getByRole('link', { name: 'Return home' }));
    expect(
      screen.getByRole('heading', { name: 'Book local. Book easy.' }),
    ).toBeVisible();
  });
  it('shows a safe boundary fallback for a rendering failure', () => {
    vi.spyOn(console, 'error').mockImplementation(() => {});
    function Broken(): never {
      throw new Error('sensitive internal detail');
    }
    render(
      <ErrorBoundary>
        <Broken />
      </ErrorBoundary>,
    );
    expect(
      screen.getByRole('heading', { name: 'Something went wrong.' }),
    ).toBeVisible();
    expect(
      screen.queryByText('sensitive internal detail'),
    ).not.toBeInTheDocument();
    expect(
      screen.getByRole('link', { name: 'Return to ReserveNa' }),
    ).toHaveAttribute('href', '/');
  });
});
