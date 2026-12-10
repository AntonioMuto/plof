package play

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	mrand "math/rand/v2"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrNotFound: round inesistente o scaduto.
var ErrNotFound = errors.New("play: round non trovato")

// Store conserva lo stato dei round in corso (spec §10.1: Redis).
type Store interface {
	Create(ctx context.Context, st *State) error
	// Update legge lo stato, applica fn e salva in modo atomico. Se fn restituisce un errore
	// non salva nulla e restituisce quell'errore.
	Update(ctx context.Context, id string, fn func(*State) error) (*State, error)
}

// ---------------------------------------------------------------- memoria (test, sviluppo)

// MemoryStore tiene i round in memoria. Va bene per i test e per un solo processo.
type MemoryStore struct {
	mu sync.Mutex
	m  map[string][]byte
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{m: map[string][]byte{}} }

func (s *MemoryStore) Create(_ context.Context, st *State) error {
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.m[st.ID]; ok {
		return fmt.Errorf("play: round %s già esistente", st.ID)
	}
	s.m[st.ID] = b
	return nil
}

func (s *MemoryStore) Update(_ context.Context, id string, fn func(*State) error) (*State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.m[id]
	if !ok {
		return nil, ErrNotFound
	}
	var st State
	if err := json.Unmarshal(b, &st); err != nil {
		return nil, err
	}
	if err := fn(&st); err != nil {
		return nil, err
	}
	nb, err := json.Marshal(&st)
	if err != nil {
		return nil, err
	}
	s.m[id] = nb
	return &st, nil
}

// ---------------------------------------------------------------- Redis

// RedisStore tiene i round in Redis, con scadenza. Gli aggiornamenti usano WATCH/MULTI:
// due richieste concorrenti sullo stesso round non si sovrascrivono.
type RedisStore struct {
	rdb *redis.Client
	ttl time.Duration
}

// NewRedisStore crea lo store; ttl è la vita di un round dopo l'ultimo aggiornamento.
func NewRedisStore(rdb *redis.Client, ttl time.Duration) *RedisStore {
	return &RedisStore{rdb: rdb, ttl: ttl}
}

func key(id string) string { return "plof:play:" + id }

const maxAttempts = 50

func (s *RedisStore) Create(ctx context.Context, st *State) error {
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	ok, err := s.rdb.SetNX(ctx, key(st.ID), b, s.ttl).Result()
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("play: round %s già esistente", st.ID)
	}
	return nil
}

func (s *RedisStore) Update(ctx context.Context, id string, fn func(*State) error) (*State, error) {
	var out *State
	txf := func(tx *redis.Tx) error {
		b, err := tx.Get(ctx, key(id)).Bytes()
		if errors.Is(err, redis.Nil) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var st State
		if err := json.Unmarshal(b, &st); err != nil {
			return err
		}
		if err := fn(&st); err != nil {
			return err
		}
		nb, err := json.Marshal(&st)
		if err != nil {
			return err
		}
		_, err = tx.TxPipelined(ctx, func(p redis.Pipeliner) error {
			p.Set(ctx, key(id), nb, s.ttl)
			return nil
		})
		out = &st
		return err
	}
	// Un round lo aggiorna un solo giocatore, quindi i conflitti sono rari (es. un lotto di
	// parole che si incrocia con una lettura). Si riprova con un'attesa breve e casuale.
	for attempt := range maxAttempts {
		err := s.rdb.Watch(ctx, txf, key(id))
		if !errors.Is(err, redis.TxFailedErr) {
			if err != nil {
				return nil, err
			}
			return out, nil
		}
		wait := time.Duration(1+mrand.IntN(1+attempt*2)) * time.Millisecond
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
	}
	return nil, errors.New("play: troppi conflitti aggiornando il round")
}
