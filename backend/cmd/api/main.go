package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"wcommerce/common"
	"wcommerce/product"
	"wcommerce/transaction"
	"wcommerce/user"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil {
		log.Printf(".env file not found, using system environment variables")
	}

	if err := common.InitAuth(); err != nil {
		return fmt.Errorf("initialize auth: %w", err)
	}

	if err := common.InitCosmos(); err != nil {
		return fmt.Errorf("initialize Cosmos DB: %w", err)
	}
	defer common.CosmosClient.Close()

	if err := common.InitImageStorage(); err != nil {
		return fmt.Errorf("initialize image storage: %w", err)
	}

	if err := seedAdmin(); err != nil {
		return fmt.Errorf("seed admin account: %w", err)
	}

	handler := newHandler(parseOrigins(os.Getenv("ALLOWED_ORIGINS")))

	port := strings.TrimSpace(os.Getenv("FUNCTIONS_CUSTOMHANDLER_PORT"))
	if port == "" {
		port = strings.TrimSpace(os.Getenv("SERVER_PORT"))
		if port == "" {
			port = "8090"
		}
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	return listenAndShutdownGracefully(server)
}

func newHandler(allowedOrigins []string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		common.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /api/auth/register", user.Register)
	mux.HandleFunc("POST /api/auth/login", user.Login)

	mux.HandleFunc("GET /api/products", product.List)
	mux.HandleFunc("GET /api/products/{id}", product.Get)
	mux.HandleFunc("POST /api/products", product.Create)
	mux.HandleFunc("PUT /api/products/{id}", product.Update)
	mux.HandleFunc("DELETE /api/products/{id}", product.Delete)

	mux.HandleFunc("GET /api/transactions", transaction.List)
	mux.HandleFunc("POST /api/transactions", transaction.Checkout)
	mux.HandleFunc("PATCH /api/transactions/{id}/status", transaction.UpdateStatus)

	mux.Handle("GET "+common.UploadURLPrefix, common.ImageFileServer())

	return common.Recovered(common.WithCORS(mux.ServeHTTP, allowedOrigins))
}

func seedAdmin() error {
	username := strings.TrimSpace(os.Getenv("SEED_ADMIN_USERNAME"))
	password := os.Getenv("SEED_ADMIN_PASSWORD")

	if username == "" || password == "" {
		log.Printf(
			"SEED_ADMIN_USERNAME / SEED_ADMIN_PASSWORD are not set; " +
				"skipping the seller account seed",
		)
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	created, err := user.EnsureAdmin(ctx, username, password)
	if err != nil {
		return err
	}

	if created {
		log.Printf("created seller account %q", common.NormalizeUsername(username))
	}

	return nil
}

func parseOrigins(value string) []string {
	if strings.TrimSpace(value) == "" {
		value = "*"
	}

	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))

	for _, part := range parts {
		if origin := strings.TrimSpace(part); origin != "" {
			origins = append(origins, origin)
		}
	}

	return origins
}

func listenAndShutdownGracefully(server *http.Server) error {
	shutdownSignals := make(chan os.Signal, 1)
	signal.Notify(shutdownSignals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(shutdownSignals)

	listenErrors := make(chan error, 1)

	go func() {
		log.Printf("API listening on http://localhost%s", server.Addr)

		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			listenErrors <- err
			return
		}

		listenErrors <- nil
	}()

	select {
	case err := <-listenErrors:
		return err

	case <-shutdownSignals:
		log.Printf("shutting down")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		return server.Shutdown(ctx)
	}
}
