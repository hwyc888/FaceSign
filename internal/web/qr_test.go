package web

import (
	"context"
	"encoding/json"
	"github.com/hwyc888/FaceSign/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestQRWindow(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	q := qrSession{qrConfig: qrConfig{Day: "2026-12-01", Start: "09:00", Late: "09:15", End: "09:30", Class: "A", Interval: 30, Live: true}}
	if !q.configure(now) || q.active(now.Add(-1)) || !q.active(now) || q.active(q.end) {
		t.Fatal("invalid time boundaries")
	}
	for _, seconds := range []int{1, 2, 3, 4, 5, 9, 10, 301, 900, 3600, int(^uint(0) >> 1)} {
		q.Interval = seconds
		if !q.configure(now) || q.rotate(now) != nil {
			t.Fatalf("rejected interval %d", seconds)
		}
		want := now.Add(time.Duration(min(seconds, 1800)) * time.Second)
		if !q.expires.Equal(want) {
			t.Fatalf("interval %d: expiry %v, want %v", seconds, q.expires, want)
		}
	}
	for _, seconds := range []int{-1, 0} {
		q.Interval = seconds
		if q.configure(now) {
			t.Fatalf("accepted invalid interval %d", seconds)
		}
	}
	q.Interval = 30
	q.Late = "10:00"
	if q.configure(now) {
		t.Fatal("accepted late time after deadline")
	}
}
func TestQRRotateAndConsume(t *testing.T) {
	const origin = "https://school.example"
	now := time.Now()
	q := &qrSession{qrConfig: qrConfig{Interval: 30, Class: "A", Live: true}, origin: origin, start: now.Add(-time.Minute), end: now.Add(time.Hour), tickets: map[string]time.Time{}}
	s := &Server{}
	s.qr.sessions = map[int64]*qrSession{1: q}
	scan := func(header, token string, status int) string {
		t.Helper()
		r := httptest.NewRequest("POST", origin+"/qr/scan", nil)
		r.Header.Set("Origin", origin)
		r.Header.Set(header, token)
		w := httptest.NewRecorder()
		s.qrScan(w, r)
		if w.Code != status {
			t.Fatalf("got %d want %d", w.Code, status)
		}
		var resp struct{ Ticket string }
		json.Unmarshal(w.Body.Bytes(), &resp)
		return resp.Ticket
	}
	if err := q.rotate(now); err != nil {
		t.Fatal(err)
	}
	old := q.code
	ticket := scan("X-FaceSign-Code", old, 200)
	if ticket == "" {
		t.Fatal("no ticket")
	}
	if err := q.rotate(now); err != nil {
		t.Fatal(err)
	}
	scan("X-FaceSign-Code", old, 410)
	scan("X-FaceSign-Ticket", ticket, 400)
	scan("X-FaceSign-Ticket", ticket, 410)
	q.expires = now
	scan("X-FaceSign-Code", q.code, 410)
}
func TestQRControl(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	u, err := db.CreateInitialAdmin(ctx, "teacher", "hash")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.CreateClass(ctx, "A")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.CreateAuthSession(ctx, sessionTokenHash("test"), u.ID, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	s := &Server{store: db}
	day := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	control := func(class string, live bool, want int) {
		t.Helper()
		data, _ := json.Marshal(map[string]any{"action": "start", "config": qrConfig{Class: class, Day: day, Start: "09:00", Late: "09:10", End: "10:00", Interval: 30, Live: live}})
		r := httptest.NewRequest("POST", "https://school.example/api/qr-session", strings.NewReader(string(data)))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "https://school.example")
		r.AddCookie(&http.Cookie{Name: authCookieName, Value: "test"})
		r = r.WithContext(context.WithValue(ctx, authContextKey{}, u))
		w := httptest.NewRecorder()
		s.qrControl(w, r)
		if w.Code != want {
			t.Fatalf("%d want %d %s", w.Code, want, w.Body.String())
		}
	}
	control("missing", true, 400)
	control("A", false, 403)
	control("A", true, 200)
	control("A", true, 409)
}
