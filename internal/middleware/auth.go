package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"
	"ticketFlow/internal/users"
)

type AuthMiddleware struct {
	userService *users.Service
}

type ctxKey int

const (
	userIDKey ctxKey = iota
	roleKey
)

func NewAuthMiddleware(service *users.Service) *AuthMiddleware {
	return &AuthMiddleware{userService: service}
}

func (am AuthMiddleware) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("ticketflow_session_id")
		if err != nil {
			http.Error(w, "Unauthorized: missing cookie", http.StatusUnauthorized)
			return
		}

		userID, role, err := am.userService.ReadSessionFromRedis(r.Context(), cookie.Value)

		if err != nil {
			if errors.Is(err, users.ErrSessionNotExists) {
				http.Error(w, "Session not exists", http.StatusUnauthorized)
				return
			}

			log.Println(err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		ctx = context.WithValue(ctx, roleKey, role)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetFromContext(ctx context.Context) (userID int, role string, ok bool) {
	userID, ok = ctx.Value(userIDKey).(int)
	role, ok2 := ctx.Value(roleKey).(string)

	if !ok || !ok2 {
		return 0, "", false
	}

	return userID, role, true
}
