//go:build integration

package main

import (
	"crypto/rand"
	"fmt"
	"os"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/testsupport"
)

func main() {
	if err := testsupport.Certificates("/fixtures", "postgres-test"); err != nil {
		fmt.Fprintln(os.Stderr, "test certificate generation failed")
		os.Exit(1)
	}
	if err := os.WriteFile("/fixtures/password", []byte(rand.Text()), 0600); err != nil {
		os.Exit(1)
	}
	if err := os.Chown("/fixtures/server.key", 999, 999); err != nil {
		os.Exit(1)
	}
	if err := os.Chown("/fixtures/password", 999, 0); err != nil {
		os.Exit(1)
	}
	if err := os.Chmod("/fixtures/password", 0640); err != nil {
		os.Exit(1)
	}
	for _, role := range []string{"migrator", "runtime", "diagnostic"} {
		if err := os.WriteFile("/fixtures/"+role+"-password", []byte(rand.Text()), 0600); err != nil {
			os.Exit(1)
		}
	}
	fmt.Println("Ephemeral isolated test fixtures generated (values withheld).")
}
