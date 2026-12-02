package users

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type SessionStorage struct {
	rdb *redis.Client
}

func NewSessionStorage(rdb *redis.Client) *SessionStorage {
	return &SessionStorage{rdb: rdb}
}

func (s SessionStorage) ReadSession(ctx context.Context, sessionID string) (*SessionData, error) {
	dataBytes, err := s.rdb.Get(ctx, sessionID).Bytes()

	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrSessionNotExists
		}

		return nil, fmt.Errorf("read session error: %w", err)
	}

	var sd SessionData
	if err = json.Unmarshal(dataBytes, &sd); err != nil {
		return nil, fmt.Errorf("cant read session data: %w", err)
	}

	if (sd.Role != "buyer" && sd.Role != "artist") || sd.UserID <= 0 {
		return nil, fmt.Errorf("Bad role or userId")
	}

	return &sd, nil
}

func (s SessionStorage) CreateSession(ctx context.Context, role string, userID int) (string, error) {
	sessionID, err := s.generateID()
	if err != nil {
		return "", err
	}

	err = s.saveSession(ctx, sessionID, role, userID)
	if err != nil {
		return "", err
	}

	return sessionID, nil
}

func (s SessionStorage) saveSession(ctx context.Context, sessionID, role string, userID int) error {
	session := SessionData{SessionID: sessionID, UserID: userID, Role: role}
	json, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("marshalling session data error: %w", err)
	}

	if err := s.rdb.Set(ctx, sessionID, json, 24*time.Hour).Err(); err != nil {
		return fmt.Errorf("redis set error: %w", err)
	}

	return nil
}

func (s SessionStorage) generateID() (string, error) {
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}
