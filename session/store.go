package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/felipeselau/GinDeck/models"
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type Store struct {
	client *redis.Client
}

func NewStore(redisURL string) (*Store, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(opts)
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}
	return &Store{client: client}, nil
}

func (s *Store) Save(session *models.Session) error {
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	key := "session:" + session.ID
	return s.client.Set(ctx, key, data, 2*time.Hour).Err()
}

func (s *Store) Get(id string) (*models.Session, error) {
	key := "session:" + id
	data, err := s.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}
	var session models.Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, err
	}
	return &session, nil
}
