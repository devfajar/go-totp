package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"net/http"
	"time"

	"github.com/devfajar/go-totp/internal/models"
	"github.com/devfajar/go-totp/internal/services"
)

type SetupResp struct {
	Secret string `json:"secret"`
	URL    string `json:"url"`
}

type VerifyReq struct {
	Feature string `json:"feature"`
	Code    string `json:"code"`
	UserID  string `json:"user_id"`
}

type VerifyResp struct {
	Success bool `json:"success"`
}

type LoginRequest struct {
	UserID string `json:"user_id"`
}

type LoginResponse struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
}

func SetupTOTPHandler(w http.ResponseWriter, r *http.Request) {
	userID := "11111111-1111-1111-1111-111111111111" // simulate login

	secret, url, err := services.GenerateTOTPSecret()
	if err != nil {
		http.Error(w, "cannot generate secret", http.StatusInternalServerError)
		return
	}

	if err := models.SetUserTOTPSecret(userID, secret); err != nil {
		http.Error(w, "failed to save secret", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(SetupResp{Secret: secret, URL: url})
}

func Verify2FAHandler(rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req VerifyReq
		json.NewDecoder(r.Body).Decode(&req)

		user, err := models.GetUserByID(req.UserID)
		if err != nil || !user.TOTPSecret.Valid {
			http.Error(w, "user not found or not setup", http.StatusBadRequest)
			return
		}

		valid := services.ValidateTOTP(req.Code, user.TOTPSecret.String)
		if !valid {
			json.NewEncoder(w).Encode(VerifyResp{Success: false})
			return
		}

		key := fmt.Sprintf("2fa:%s:%s", req.UserID, req.Feature)
		err = rdb.Set(context.Background(), key, "true", 3*time.Hour).Err()
		if err != nil {
			http.Error(w, "error saving 2FA", http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(VerifyResp{Success: true})
	}
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil || req.UserID == "" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	user, err := models.GetUserByID(req.UserID)
	if err != nil {
		http.Error(w, "user not found", http.StatusUnauthorized)
		return
	}

	res := LoginResponse{
		UserID: user.ID,
		Email:  user.Email,
	}
	json.NewEncoder(w).Encode(res)
}

func FeatureHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprintln(w, "🔐 Selamat! Kamu telah mengakses fitur premium yang dilindungi 2FA.")
	if err != nil {
		return
	}
}
