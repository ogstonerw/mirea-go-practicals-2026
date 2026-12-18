package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"example.com/mirea/pz10-jwt/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

type claimKey struct{}

func main() {
	secret := os.Getenv("JWT_SECRET")
	password := os.Getenv("DEMO_PASSWORD")
	if len(secret) < 32 || len(password) < 8 {
		log.Fatal("set JWT_SECRET (32+ bytes) and DEMO_PASSWORD (8–72 bytes)")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	users := map[string]auth.User{
		"1": {ID: "1", Email: "admin@example.test", Role: "admin"},
		"2": {ID: "2", Email: "user@example.test", Role: "user"},
	}
	byID := func(id string) (auth.User, bool) { u, ok := users[id]; return u, ok }
	byEmail := map[string]auth.User{users["1"].Email: users["1"], users["2"].Email: users["2"]}
	tokens := auth.NewTokens([]byte(secret))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { reply(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("POST /api/v1/login", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Email    string
			Password string
		}
		if !decode(w, r, &input) {
			return
		}
		u, ok := byEmail[strings.ToLower(strings.TrimSpace(input.Email))]
		valid := bcrypt.CompareHashAndPassword(hash, []byte(input.Password)) == nil
		if !ok || !valid {
			problem(w, 401, "invalid_credentials")
			return
		}
		pair, err := tokens.Issue(u)
		sendPair(w, pair, err)
	})
	mux.HandleFunc("POST /api/v1/refresh", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Token string `json:"refresh_token"`
		}
		if !decode(w, r, &input) {
			return
		}
		pair, err := tokens.Rotate(input.Token, byID)
		sendPair(w, pair, err)
	})
	mux.Handle("GET /api/v1/me", authenticate(tokens, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, _ := byID(claims(r).Subject)
		reply(w, 200, u)
	})))
	mux.Handle("GET /api/v1/admin/stats", authenticate(tokens, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if claims(r).Role != "admin" {
			problem(w, 403, "forbidden")
			return
		}
		reply(w, 200, map[string]int{"users": len(users)})
	})))
	mux.Handle("GET /api/v1/users/{id}", authenticate(tokens, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		c := claims(r)
		if c.Role != "admin" && c.Subject != id {
			problem(w, 403, "forbidden")
			return
		}
		u, ok := byID(id)
		if !ok {
			problem(w, 404, "user_not_found")
			return
		}
		reply(w, 200, u)
	})))
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	srv := http.Server{Addr: "127.0.0.1:" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("JWT API on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}

func claims(r *http.Request) *auth.Claims { return r.Context().Value(claimKey{}).(*auth.Claims) }

func authenticate(tokens *auth.Tokens, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			problem(w, 401, "bearer_token_required")
			return
		}
		c, err := tokens.Parse(parts[1], "access")
		if err != nil {
			problem(w, 401, "invalid_access_token")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimKey{}, c)))
	})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(dst); err != nil {
		problem(w, 400, "invalid_json")
		return false
	}
	return true
}
func sendPair(w http.ResponseWriter, pair auth.Pair, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalid):
		problem(w, 401, "invalid_refresh_token")
	case err != nil:
		log.Print(err)
		problem(w, 500, "token_issue_failed")
	default:
		w.Header().Set("Cache-Control", "no-store")
		reply(w, 200, pair)
	}
}
func problem(w http.ResponseWriter, status int, message string) {
	reply(w, status, map[string]string{"error": message})
}
func reply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Print(err)
	}
}
