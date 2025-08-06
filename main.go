package main

import (
	"log"
	"net/http"
	"time"

	"github.com/devfajar/go-totp/db"
	. "github.com/devfajar/go-totp/internal/handler"
	"github.com/devfajar/go-totp/internal/middleware"
	"github.com/gorilla/mux"
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

func main() {
	db.InitDB()
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	// Setup router...
	r := mux.NewRouter()

	r.HandleFunc("/login", LoginHandler).Methods("POST")
	r.HandleFunc("/2fa/setup", SetupTOTPHandler).Methods("POST")
	r.HandleFunc("/2fa/verify", Verify2FAHandler(rdb)).Methods("POST")
	r.Handle("/feature", middleware.Middleware2FA(rdb)(http.HandlerFunc(FeatureHandler))).Methods("GET")

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      enableCORS(r),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("Server running on :8080")
	log.Fatal(srv.ListenAndServe())
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			return
		}
		next.ServeHTTP(w, r)
	})
}
