// Package store is the PostgreSQL persistence layer, including the embedded schema migrations.
package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store wraps the connection pool and provides all database access.
type Store struct {
	pool  db
	conns *pgxpool.Pool
}

// db is the connection pool, or the transaction of InTx.
type db interface {
	querier
	Begin(ctx context.Context) (pgx.Tx, error)
}

// InTx runs fn in one transaction: everything fn does through the store it gets is saved together or, when fn returns
// an error, not at all. Using the outer store inside fn would escape the transaction.
func (s *Store) InTx(ctx context.Context, fn func(*Store) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return fn(&Store{pool: tx, conns: s.conns}) })
}

// New opens a connection pool for the given PostgreSQL URL.
func New(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	return &Store{pool: pool, conns: pool}, nil
}

// Close releases all pooled connections.
func (s *Store) Close() { s.conns.Close() }

// Ping checks that the database is reachable.
func (s *Store) Ping(ctx context.Context) error { return s.conns.Ping(ctx) }

// ConnString returns the connection string the pool was created with.
func (s *Store) ConnString() string { return s.conns.Config().ConnString() }
