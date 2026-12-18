package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const issuer = "mirea-pz10"
const AccessTTL = 15 * time.Minute
const RefreshTTL = 7 * 24 * time.Hour

var ErrInvalid = errors.New("invalid or already used token")

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type Claims struct {
	Role string `json:"role"`
	Kind string `json:"kind"`
	jwt.RegisteredClaims
}

type Pair struct {
	Access    string `json:"access_token"`
	Refresh   string `json:"refresh_token"`
	ExpiresIn int    `json:"expires_in"`
}

type Tokens struct {
	secret  []byte
	mu      sync.Mutex
	revoked map[string]time.Time
}

func NewTokens(secret []byte) *Tokens {
	return &Tokens{secret: append([]byte(nil), secret...), revoked: make(map[string]time.Time)}
}

func (t *Tokens) Issue(user User) (Pair, error) {
	access, err := t.sign(user, "access", AccessTTL)
	if err != nil {
		return Pair{}, err
	}
	refresh, err := t.sign(user, "refresh", RefreshTTL)
	if err != nil {
		return Pair{}, err
	}
	return Pair{Access: access, Refresh: refresh, ExpiresIn: int(AccessTTL.Seconds())}, nil
}

func (t *Tokens) Rotate(raw string, lookup func(string) (User, bool)) (Pair, error) {
	claims, err := t.Parse(raw, "refresh")
	if err != nil {
		return Pair{}, err
	}
	user, ok := lookup(claims.Subject)
	if !ok {
		return Pair{}, ErrInvalid
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	for id, expires := range t.revoked {
		if !expires.After(now) {
			delete(t.revoked, id)
		}
	}
	if _, used := t.revoked[claims.ID]; used || !claims.ExpiresAt.After(now) {
		return Pair{}, ErrInvalid
	}
	pair, err := t.Issue(user)
	if err != nil {
		return Pair{}, err
	}
	t.revoked[claims.ID] = claims.ExpiresAt.Time
	return pair, nil
}

func (t *Tokens) Parse(raw, kind string) (*Claims, error) {
	claims := new(Claims)
	token, err := jwt.ParseWithClaims(raw, claims, func(_ *jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithAudience("mirea-api"), jwt.WithExpirationRequired())
	if err != nil || !token.Valid || claims.Kind != kind || claims.Subject == "" || claims.ID == "" {
		return nil, ErrInvalid
	}
	return claims, nil
}

func (t *Tokens) sign(u User, kind string, ttl time.Duration) (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	now := time.Now()
	c := Claims{Role: u.Role, Kind: kind, RegisteredClaims: jwt.RegisteredClaims{
		Issuer: issuer, Subject: u.ID, Audience: jwt.ClaimStrings{"mirea-api"}, IssuedAt: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)), ID: hex.EncodeToString(id[:]),
	}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(t.secret)
}
