package user

import (
	"context"
	"errors"
	"go-hex-arch-example/cmd/domain/user/repo"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

// Pulled this from sqlc.
// Represents a common abstraction for transactional and non-transactional queries.
type DBTX interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (int64, error)
}

type JobClient interface {
	InsertTx(ctx context.Context, tx DBTX, args river.JobArgs, opts *river.InsertOpts) error
	Insert(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error
}

type RiverAdapter struct {
	client *river.Client[pgx.Tx]
}

func NewRiverAdapter(client *river.Client[pgx.Tx]) *RiverAdapter {
	return &RiverAdapter{
		client: client,
	}
}

func (r RiverAdapter) InsertTx(ctx context.Context, tx DBTX, args river.JobArgs, opts *river.InsertOpts) error {
	_tx, ok := tx.(pgx.Tx)
	if !ok {
		return errors.New("cannot adapt DBTX to pgx.Tx")
	}
	_, err := r.client.InsertTx(ctx, _tx, args, opts)
	return err
}

func (r RiverAdapter) Insert(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error {
	_, err := r.client.Insert(ctx, args, opts)
	return err
}

type PostgresRepository struct {
	pool    *pgxpool.Pool
	db      DBTX
	client  JobClient
	hasTX   bool
	queries *repo.Queries
}

func NewPostgresRepository(pool *pgxpool.Pool, client JobClient) *PostgresRepository {
	return &PostgresRepository{
		pool:    pool,
		db:      pool,
		client:  client,
		hasTX:   false,
		queries: repo.New(pool),
	}
}

func (r *PostgresRepository) Atomic(ctx context.Context, cb AtomicCallback) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	err = cb(
		&PostgresRepository{
			pool:    r.pool,
			db:      tx,
			client:  r.client,
			hasTX:   true,
			queries: r.queries.WithTx(tx),
		},
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostgresRepository) Create(ctx context.Context, u User) (int64, error) {
	return r.queries.CreateUser(ctx, repo.CreateUserParams{
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Email:     u.Email,
		Status:    repo.UserStatusEnum(u.Status),
	})
}

func (r *PostgresRepository) SendWelcomeEmail(ctx context.Context, args WelcomeEmailArgs) error {
	if r.hasTX {
		return r.client.InsertTx(ctx, r.db, args, nil)
	}

	return r.client.Insert(ctx, args, nil)
}
