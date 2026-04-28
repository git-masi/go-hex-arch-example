package user

import (
	"context"
	"errors"
	"net/mail"
)

type Service struct {
	repo Repository
}

func NewService(r Repository) *Service {
	return &Service{
		r,
	}
}

func (svc Service) CreateUser(ctx context.Context, u User) (int64, error) {
	if u.Email == "" {
		return 0, errors.New("missing email")
	}
	_, err := mail.ParseAddress(u.Email)
	if err != nil {
		return 0, err
	}

	u.Status = StatusPending

	err = svc.repo.Atomic(ctx, func(r Repository) error {
		id, err := r.Create(ctx, u)
		if err != nil {
			return err
		}
		u.ID = id

		err = r.SendWelcomeEmail(ctx, NewWelcomeEmailArgs(u))
		if err != nil {
			return err
		}

		return nil
	})

	return u.ID, nil
}
