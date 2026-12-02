package users

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type SessionStorage struct {
	rdb *redis.Client
}

type SessionData struct {
	SessionID string `json:"session_id"`
	UserID    int    `json:"user_id"`
	Role      string `json:"role"`
}

func NewSessionStorage(rdb *redis.Client) *SessionStorage {
	return &SessionStorage{rdb: rdb}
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
