package users

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"hash"
	"net/http"
	"regexp"

	"github.com/jackc/pgx/v5/pgxpool"
)

var validHandle = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

type Handler struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{db: db}
}

func (h *Handler) Create(w http.ResponseWriter , r *http.Request) {
	var in string {
		Handle string `json:"handler"`
	}
	if err:= http.Decode(w,r,&in); err != nil || !validHandle.MatchString(in.Handle) {
		http.Error(w,http.StatusBadRequest,"handle must be 3 to 20 of a-z,0-9 and _")
		return
	}
	b := make([]byte,32)
	rand.Read(b)
	token := base64.RawURLEncoding.EncodeToString(b)
	hash := sha256.Sum256([]byte(token))

	var id int64
	h.db.QueryRow(r.Context(), `insert into users (handle, token_hash) values ($1, $2) returning id`)
}
