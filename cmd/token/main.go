// Command token mints a development access token with the configured signing
// key. It is a local debugging aid, not part of the deployed service.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/ghalitsar-coder/backend-ifter/internal/auth"
	"github.com/ghalitsar-coder/backend-ifter/internal/config"
	"github.com/ghalitsar-coder/backend-ifter/internal/platform/database"
)

func main() {
	username := flag.String("username", "guru1", "username of the local account")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if cfg.App.Env != "development" {
		log.Fatal("development tokens require APP_APP_ENV=development")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := database.NewPool(ctx, cfg.DB)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer pool.Close()
	user, err := auth.NewPostgresRepository(pool).FindByUsername(ctx, strings.ToLower(strings.TrimSpace(*username)))
	if err != nil {
		log.Fatalf("resolve local account: %v", err)
	}
	token, _, err := auth.NewTokenService(cfg.Auth).IssueForUser(user)
	if err != nil {
		log.Fatalf("issue token: %v", err)
	}
	fmt.Println(token)
}
