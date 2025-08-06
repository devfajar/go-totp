package middleware

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"net/http"
)

func Middleware2FA(rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := r.URL.Query().Get("user_id")
			feature := "premium-feature" // bisa dinamis juga

			key := fmt.Sprintf("2fa:%s:%s", userID, feature)
			val, err := rdb.Get(context.Background(), key).Result()
			if err == redis.Nil || val != "true" {
				http.Error(w, "2FA required", http.StatusUnauthorized)
				return
			} else if err != nil {
				http.Error(w, "server error", http.StatusInternalServerError)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
