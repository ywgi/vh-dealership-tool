package auth

import (
	"context"
	"database/sql"
	"net/http"
)

type ctxKey int

const userKey ctxKey = 0

func UserFromContext(ctx context.Context) *User {
	u, _ := ctx.Value(userKey).(*User)
	return u
}

func RequireAuth(conn *sql.DB, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		user, err := LookupSession(conn, cookie.Value)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), userKey, user)
		next(w, r.WithContext(ctx))
	}
}

func RequireAdmin(conn *sql.DB, next http.HandlerFunc) http.HandlerFunc {
	return RequireAuth(conn, func(w http.ResponseWriter, r *http.Request) {
		user := UserFromContext(r.Context())
		if user.Role != "admin" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	})
}