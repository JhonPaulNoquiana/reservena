package main

import (
	"context"
	"fmt"
	"os"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/config"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/database"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	c, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	if !c.Database.Enabled {
		return &database.Failure{Kind: "not_configured"}
	}
	fmt.Println("Database configuration: valid")
	fmt.Println("TLS verification policy: enabled")
	p, err := database.Open(context.Background(), c.Database)
	if err != nil {
		return err
	}
	verified, err := p.Diagnostic(context.Background())
	ctx, cancel := context.WithTimeout(context.Background(), c.ShutdownTimeout)
	defer cancel()
	closeErr := p.Close(ctx)
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if !verified {
		return &database.Failure{Kind: "tls_not_verified"}
	}
	fmt.Println("Database connection: successful")
	fmt.Println("Client TLS certificate and hostname verification: successful")
	fmt.Println("Read-only query: successful")
	return nil
}
