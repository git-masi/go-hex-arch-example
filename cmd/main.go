package main

import (
	"context"
	"flag"
	"fmt"
	"go-hex-arch-example/cmd/domain/user"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

func main() {
	var err error
	ctx := context.Background()

	port := flag.Int("port", 8080, "A port to listen on")
	dsn := flag.String("dsn", "", "Postgresql DSN")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	pool, err := pgxpool.New(ctx, *dsn)
	if err != nil {
		logger.Error("cannot create connection pool", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	workers := river.NewWorkers()
	river.AddWorker(workers,
		user.NewWelcomeEmailWorker(logger),
	)

	riverClient, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 2},
		},
		Workers: workers,
	})
	if err != nil {
		logger.Error("cannot create river client", slog.String("error", err.Error()))
		os.Exit(1)
	}

	err = riverClient.Start(ctx)
	if err != nil {
		logger.Error("cannot start river client", slog.String("error", err.Error()))
		os.Exit(1)
	}

	userRepo := user.NewPostgresRepository(pool, user.NewRiverAdapter(riverClient))
	userSvc := user.NewService(userRepo)
	userHandler := user.NewUserHandler(logger, userSvc)

	mux := http.NewServeMux()

	// This is a simple route to prove our application works
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		fmt.Fprint(w, "ok")
	})

	mux.Handle("/users/", http.StripPrefix("/users", userHandler.NewRouter()))

	commonMiddleware := NewMiddlewareStack(RecoverPanic(logger))

	server := http.Server{
		Addr:    fmt.Sprintf(":%d", *port),
		Handler: commonMiddleware(mux),
	}

	logger.Info("starting server", slog.Int("port", *port))

	err = server.ListenAndServe()
	if err != nil {
		logger.Error("cannot start server", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

type Middleware = func(http.Handler) http.Handler

func NewMiddlewareStack(mw ...Middleware) Middleware {
	return func(next http.Handler) http.Handler {
		// We loop in reverse so that middleware wrap each other in the order they are added.
		// So if you have a `handler` and middleware `a`, `b`, and `c` then you get:
		// 		a(b(c(handler)))
		// where `a` wraps `b` wraps `c` wraps `handler`.
		for i := len(mw) - 1; i >= 0; i-- {
			next = mw[i](next)
		}

		return next
	}
}

func RecoverPanic(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				// Check if a panic occurred.
				pv := recover()

				if pv != nil {
					// Tell the frontend the connection is closed
					w.Header().Set("Connection", "close")

					logger.Error("panic recovered", slog.Any("panic_value", pv))

					// TODO: send templ template
					// panicMessage().Render(r.Context(), w)
					fmt.Fprint(w, "something went wrong!")
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
