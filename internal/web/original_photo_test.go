package web

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/hwyc888/FaceSign/internal/store"
)

func TestOriginalSampleAccess(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "school.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	data := []byte{0xff, 0xd8, 0xff, 0x00}
	student, sample, err := db.CreateStudentWithPhoto(ctx, "001", "测试", "", "正面", "test", []byte{1}, data)
	if err != nil {
		t.Fatal(err)
	}
	old, err := db.AddFaceSampleWithVersion(ctx, student.ID, "其他", "test", []byte{2})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	server := &Server{store: db}
	check := func(studentID, sampleID int64, admin bool, status int) {
		t.Helper()
		req := httptest.NewRequest("GET", fmt.Sprintf("/api/students/%d/faces/%d/original", studentID, sampleID), nil)
		req = req.WithContext(context.WithValue(ctx, authContextKey{}, store.User{ID: 1, IsAdmin: admin}))
		w := httptest.NewRecorder()
		server.studentAction(w, req)
		if w.Code != status {
			t.Fatalf("got %d, want %d", w.Code, status)
		}
		if status == 200 && (!bytes.Equal(w.Body.Bytes(), data) || w.Header().Get("Cache-Control") != "private, no-store") {
			t.Fatal("photo or cache mismatch")
		}
	}
	check(student.ID, sample.ID, false, 403)
	check(student.ID, sample.ID, true, 200)
	check(student.ID+1, sample.ID, true, 404)
	check(student.ID, old.ID, true, 404)
	if err := db.DeleteFaceSample(ctx, student.ID, sample.ID); err != nil {
		t.Fatal(err)
	}
	check(student.ID, sample.ID, true, 404)
}
