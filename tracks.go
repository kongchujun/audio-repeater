package main

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type Track struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	CreatedAt string `json:"created_at"`
}

func handleListTracks(w http.ResponseWriter, r *http.Request, _ *User) {
	rows, err := db.Query(`SELECT id, title, created_at FROM tracks ORDER BY id DESC`)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()
	tracks := []Track{}
	for rows.Next() {
		var t Track
		if err := rows.Scan(&t.ID, &t.Title, &t.CreatedAt); err != nil {
			jsonError(w, http.StatusInternalServerError, err.Error())
			return
		}
		tracks = append(tracks, t)
	}
	writeJSON(w, http.StatusOK, tracks)
}

func trackFiles(id string) (mp3, srt string, err error) {
	err = db.QueryRow(`SELECT mp3_file, srt_file FROM tracks WHERE id = ?`, id).Scan(&mp3, &srt)
	return
}

// handleTrackAudio serves the mp3 with Range support (http.ServeFile), which
// the <audio> element needs for smooth seeking.
func handleTrackAudio(w http.ResponseWriter, r *http.Request, _ *User) {
	mp3, _, err := trackFiles(r.PathValue("id"))
	if err != nil {
		jsonError(w, http.StatusNotFound, "track not found")
		return
	}
	http.ServeFile(w, r, filepath.Join(dataDir, "media", mp3))
}

func handleTrackSubtitles(w http.ResponseWriter, r *http.Request, _ *User) {
	_, srt, err := trackFiles(r.PathValue("id"))
	if err != nil {
		jsonError(w, http.StatusNotFound, "track not found")
		return
	}
	data, err := os.ReadFile(filepath.Join(dataDir, "media", srt))
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, parseSRT(string(data)))
}

func saveUpload(r *http.Request, field, ext string) (string, error) {
	src, _, err := r.FormFile(field)
	if err != nil {
		return "", err
	}
	defer src.Close()
	b := make([]byte, 8)
	rand.Read(b)
	name := hex.EncodeToString(b) + ext
	dst, err := os.Create(filepath.Join(dataDir, "media", name))
	if err != nil {
		return "", err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(dst.Name())
		return "", err
	}
	return name, nil
}

func handleUploadTrack(w http.ResponseWriter, r *http.Request, _ *User) {
	// Stream to disk beyond 32 MiB in memory; mp3s can be large.
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid multipart form")
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		jsonError(w, http.StatusBadRequest, "标题不能为空")
		return
	}
	mp3Name, err := saveUpload(r, "mp3", ".mp3")
	if err != nil {
		jsonError(w, http.StatusBadRequest, "缺少 mp3 文件")
		return
	}
	srtName, err := saveUpload(r, "srt", ".srt")
	if err != nil {
		os.Remove(filepath.Join(dataDir, "media", mp3Name))
		jsonError(w, http.StatusBadRequest, "缺少 srt 文件")
		return
	}
	res, err := db.Exec(`INSERT INTO tracks (title, mp3_file, srt_file) VALUES (?, ?, ?)`, title, mp3Name, srtName)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusOK, Track{ID: id, Title: title})
}

func handleDeleteTrack(w http.ResponseWriter, r *http.Request, _ *User) {
	id := r.PathValue("id")
	mp3, srt, err := trackFiles(id)
	if err != nil {
		jsonError(w, http.StatusNotFound, "track not found")
		return
	}
	if _, err := db.Exec(`DELETE FROM tracks WHERE id = ?`, id); err != nil {
		jsonError(w, http.StatusInternalServerError, err.Error())
		return
	}
	os.Remove(filepath.Join(dataDir, "media", mp3))
	os.Remove(filepath.Join(dataDir, "media", srt))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
