// Command reset-password resets one verified school account with operator access.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"golang.org/x/term"

	"github.com/ghalitsar-coder/backend-ifter/internal/auth"
	"github.com/ghalitsar-coder/backend-ifter/internal/config"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

func main() {
	npsn := flag.String("npsn", "", "school's eight-digit NPSN")
	username := flag.String("username", "", "account username")
	flag.Parse()
	if *npsn == "" || *username == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*npsn, *username); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Password reset. Previous sessions are invalid.")
}

func run(npsn, username string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return errors.New("password entry requires an interactive terminal")
	}
	password, err := readPassword(fd, "New password")
	if err != nil {
		return err
	}
	defer clear(password)
	confirmation, err := readPassword(fd, "Confirm new password")
	if err != nil {
		return err
	}
	defer clear(confirmation)
	if !bytes.Equal(password, confirmation) {
		return errors.New("passwords differ")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := database.NewPool(ctx, cfg.DB)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()
	return auth.ResetPassword(ctx, auth.NewPostgresRepository(pool), npsn, username, string(password))
}

func readPassword(fd int, prompt string) ([]byte, error) {
	fmt.Fprintf(os.Stderr, "%s: ", prompt)
	password, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("read password: %w", err)
	}
	return password, nil
}
