package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"

	_ "github.com/lib/pq"

	"jianghu-kaoqing/backend/internal/domain"
)

const stateKey = "attendance_state"

type Store interface {
	GetState(ctx context.Context) (domain.State, error)
	SaveState(ctx context.Context, state domain.State) error
}

type MemoryStore struct {
	mu    sync.RWMutex
	state domain.State
}

func NewMemoryStore(seed domain.State) *MemoryStore {
	return &MemoryStore{state: seed}
}

func (s *MemoryStore) GetState(context.Context) (domain.State, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneState(s.state)
}

func (s *MemoryStore) SaveState(_ context.Context, state domain.State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next, err := cloneState(state)
	if err != nil {
		return err
	}
	s.state = next
	return nil
}

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(ctx context.Context, databaseURL string, seed domain.State) (*PostgresStore, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, err
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	store := &PostgresStore{db: db}
	if err := store.ensureSchema(ctx); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := store.GetState(ctx); errors.Is(err, sql.ErrNoRows) {
		if err := store.SaveState(ctx, seed); err != nil {
			db.Close()
			return nil, err
		}
	}
	return store, nil
}

func (s *PostgresStore) GetState(ctx context.Context) (domain.State, error) {
	var raw []byte
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM app_state WHERE key=$1`, stateKey).Scan(&raw); err != nil {
		return domain.State{}, err
	}
	var state domain.State
	if err := json.Unmarshal(raw, &state); err != nil {
		return domain.State{}, err
	}
	domain.RefreshDerived(&state)
	return state, nil
}

func (s *PostgresStore) SaveState(ctx context.Context, state domain.State) error {
	raw, err := json.Marshal(state)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO app_state (key, value, updated_at)
		VALUES ($1, $2::jsonb, now())
		ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value, updated_at=now()
	`, stateKey, string(raw))
	return err
}

func (s *PostgresStore) ensureSchema(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS app_state (
			key text PRIMARY KEY,
			value jsonb NOT NULL,
			updated_at timestamptz NOT NULL DEFAULT now()
		)
	`)
	return err
}

func cloneState(state domain.State) (domain.State, error) {
	raw, err := json.Marshal(state)
	if err != nil {
		return domain.State{}, err
	}
	var next domain.State
	if err := json.Unmarshal(raw, &next); err != nil {
		return domain.State{}, err
	}
	domain.RefreshDerived(&next)
	return next, nil
}
