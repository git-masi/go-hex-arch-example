package user

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"
)

type WelcomeEmailArgs struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

func NewWelcomeEmailArgs(u User) WelcomeEmailArgs {
	return WelcomeEmailArgs{
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Email:     u.Email,
	}
}

func (WelcomeEmailArgs) Kind() string { return "welcome_email" }

type WelcomeEmailWorker struct {
	// An embedded WorkerDefaults sets up default methods to fulfill the rest of the Worker interface:
	river.WorkerDefaults[WelcomeEmailArgs]

	logger *slog.Logger
}

func NewWelcomeEmailWorker(logger *slog.Logger) river.Worker[WelcomeEmailArgs] {
	return &WelcomeEmailWorker{
		logger: logger,
	}
}

func (w *WelcomeEmailWorker) Work(ctx context.Context, job *river.Job[WelcomeEmailArgs]) error {
	w.logger.Info("sent validation email", slog.String("email", job.Args.Email))
	return nil
}
