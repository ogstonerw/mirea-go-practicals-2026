package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"os"
	"strconv"
	"strings"
	"time"

	"example.com/mirea/pz09-auth/internal/users"
	"golang.org/x/crypto/bcrypt"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN is required")
	}
	cost := bcrypt.DefaultCost
	if raw := os.Getenv("BCRYPT_COST"); raw != "" {
		var err error
		cost, err = strconv.Atoi(raw)
		if err != nil || cost < 10 || cost > 15 {
			log.Fatal("BCRYPT_COST must be between 10 and 15")
		}
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	store := users.Store{DB: db}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = store.Migrate(ctx)
	cancel()
	if err != nil {
		log.Fatal("migrate users: ", err)
	}
	dummy, err := bcrypt.GenerateFromPassword([]byte("unused comparison input"), cost)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { reply(w, 200, map[string]string{"status": "ok"}) })
	mux.HandleFunc("POST /auth/register", register(store, cost))
	mux.HandleFunc("POST /auth/login", login(store, dummy))
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("authentication API on %s", addr)
	log.Fatal(server.ListenAndServe())
}

func register(store users.Store, cost int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		in, ok := readCredentials(w, r)
		if !ok {
			return
		}
		email, err := mail.ParseAddress(in.Email)
		if err != nil || email.Address != in.Email || len(in.Email) > 254 || len(in.Password) < 8 {
			replyError(w, 400, "invalid_email_or_password")
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), cost)
		if err != nil {
			replyError(w, 500, "password_hash_failed")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		u, err := store.Create(ctx, in.Email, hash)
		switch {
		case errors.Is(err, users.ErrDuplicate):
			replyError(w, 409, "email_in_use")
		case err != nil:
			log.Print(err)
			replyError(w, 500, "database_error")
		default:
			reply(w, 201, u)
		}
	}
}

func login(store users.Store, dummy []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		in, ok := readCredentials(w, r)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		u, err := store.ByEmail(ctx, in.Email)
		if errors.Is(err, sql.ErrNoRows) {
			_ = bcrypt.CompareHashAndPassword(dummy, []byte(in.Password))
			replyError(w, 401, "invalid_credentials")
			return
		}
		if err != nil {
			log.Print(err)
			replyError(w, 500, "database_error")
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
			replyError(w, 401, "invalid_credentials")
			return
		}
		reply(w, 200, u)
	}
}

func readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var in credentials
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil || in.Password == "" || len(in.Password) > 72 || strings.TrimSpace(in.Email) == "" {
		replyError(w, 400, "invalid_payload")
		return credentials{}, false
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	return in, true
}

func replyError(w http.ResponseWriter, status int, message string) {
	reply(w, status, map[string]string{"error": message})
}
func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Print(err)
	}
}
