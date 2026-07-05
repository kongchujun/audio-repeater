package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie = "session"
	sessionTTL    = 30 * 24 * time.Hour
)

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func jsonError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func currentUser(r *http.Request) (*User, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, err
	}
	u := &User{}
	err = db.QueryRow(`
		SELECT u.id, u.username, u.role FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > CURRENT_TIMESTAMP`, c.Value).
		Scan(&u.ID, &u.Username, &u.Role)
	if err != nil {
		return nil, err
	}
	return u, nil
}

type authedHandler func(w http.ResponseWriter, r *http.Request, u *User)

func requireUser(h authedHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := currentUser(r)
		if err != nil {
			jsonError(w, http.StatusUnauthorized, "not logged in")
			return
		}
		h(w, r, u)
	})
}

func requireAdmin(h authedHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := currentUser(r)
		if err != nil {
			jsonError(w, http.StatusUnauthorized, "not logged in")
			return
		}
		if u.Role != "admin" {
			jsonError(w, http.StatusForbidden, "admin only")
			return
		}
		h(w, r, u)
	})
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "bad request")
		return
	}
	var (
		u    User
		hash string
	)
	err := db.QueryRow(`SELECT id, username, role, password_hash FROM users WHERE username = ?`, req.Username).
		Scan(&u.ID, &u.Username, &u.Role, &hash)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil) {
		jsonError(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}

	b := make([]byte, 32)
	rand.Read(b)
	token := hex.EncodeToString(b)
	expires := time.Now().Add(sessionTTL)
	if _, err := db.Exec(`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`, token, u.ID, expires); err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, u)
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		db.Exec(`DELETE FROM sessions WHERE token = ?`, c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func handleMe(w http.ResponseWriter, r *http.Request, u *User) {
	writeJSON(w, http.StatusOK, u)
}

func handleListUsers(w http.ResponseWriter, r *http.Request, _ *User) {
	rows, err := db.Query(`SELECT id, username, role FROM users ORDER BY id`)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role); err != nil {
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}
		users = append(users, u)
	}
	writeJSON(w, http.StatusOK, users)
}

func handleCreateUser(w http.ResponseWriter, r *http.Request, _ *User) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Username == "" || len(req.Password) < 4 {
		jsonError(w, http.StatusBadRequest, "用户名不能为空,密码至少 4 位")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	res, err := db.Exec(`INSERT INTO users (username, password_hash, role) VALUES (?, ?, 'user')`, req.Username, string(hash))
	if err != nil {
		jsonError(w, http.StatusConflict, "用户名已存在")
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusOK, User{ID: id, Username: req.Username, Role: "user"})
}

func handleDeleteUser(w http.ResponseWriter, r *http.Request, admin *User) {
	id := r.PathValue("id")
	if id == "" {
		jsonError(w, http.StatusBadRequest, "missing id")
		return
	}
	// Never let the admin delete their own account.
	if _, err := db.Exec(`DELETE FROM users WHERE id = ? AND id != ?`, id, admin.ID); err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
