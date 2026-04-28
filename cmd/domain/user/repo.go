package user

import "context"

type AtomicCallback = func(r Repository) error

type Repository interface {
	Atomic(context.Context, AtomicCallback) error
	Storage
	Jobs
}

type Storage interface {
	Create(context.Context, User) (int64, error)
}

type Jobs interface {
	SendWelcomeEmail(context.Context, WelcomeEmailArgs) error
}
