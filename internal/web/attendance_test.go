package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/hwyc888/FaceSign/internal/store"
)

func TestDarkLowModelScoresDoNotWriteAttendance(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "dark-low-score-attendance.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	student, err := st.CreateStudent(ctx, "S-AUTO", "暗光低分测试学生", "测试班")
	if err != nil {
		t.Fatal(err)
	}

	tracker := newRecognitionTracker()
	now := time.Now()
	var decision trackDecision
	for i := 0; i < livenessMaxFrames; i++ {
		decision = tracker.Observe("auto-session", []recognitionObservation{{
			Student: student, Similarity: 0.86, LiveScore: 0.007,
			Exposure: 0.25, Sharpness: 0.055,
		}}, now.Add(time.Duration(i)*200*time.Millisecond))[0]
	}
	if !decision.Rejected || decision.Verified || decision.NeedsAttendance || decision.Frames != livenessMinFrames {
		t.Fatalf("three low live-model scores must be rejected without attendance: %#v", decision)
	}

	s := &Server{store: st}
	req := httptest.NewRequest(http.MethodGet, "/api/attendance?day="+now.Format("2006-01-02"), nil)
	rec := httptest.NewRecorder()
	s.attendance(rec, requestAsUser(req, store.User{ID: 1}))
	if rec.Code != http.StatusOK {
		t.Fatalf("attendance status=%d body=%s", rec.Code, rec.Body.String())
	}
	var records []store.Attendance
	if err := json.Unmarshal(rec.Body.Bytes(), &records); err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("low-score frames must not create attendance records: %#v", records)
	}
}

func TestAttendanceHistoryOnlyReturnsRecordsForLoggedInAccount(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "account-scoped-attendance.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	accountOne, err := st.CreateInitialAdmin(ctx, "attendance-account-one", "hash-one")
	if err != nil {
		t.Fatal(err)
	}
	accountTwo, err := st.CreateUser(ctx, "attendance-account-two", "hash-two", store.User{})
	if err != nil {
		t.Fatal(err)
	}
	student, err := st.CreateStudent(ctx, "ACCOUNT-HISTORY-001", "账户隔离学生", "测试班")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 30, 8, 0, 0, 0, time.Local)
	if _, _, err := st.MarkAttendanceForUser(ctx, accountOne.ID, student, .91, now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.MarkAttendanceForUser(ctx, accountTwo.ID, student, .92, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	s := &Server{store: st}
	load := func(user store.User) []store.Attendance {
		req := httptest.NewRequest(http.MethodGet, "/api/attendance?day=2026-11-30", nil)
		rec := httptest.NewRecorder()
		s.attendance(rec, requestAsUser(req, user))
		if rec.Code != http.StatusOK {
			t.Fatalf("account %s attendance status=%d body=%s", user.Username, rec.Code, rec.Body.String())
		}
		var records []store.Attendance
		if err := json.Unmarshal(rec.Body.Bytes(), &records); err != nil {
			t.Fatal(err)
		}
		return records
	}
	oneRecords := load(accountOne)
	twoRecords := load(accountTwo)
	if len(oneRecords) != 1 || len(twoRecords) != 1 {
		t.Fatalf("each account should see exactly its own record: account1=%#v account2=%#v", oneRecords, twoRecords)
	}
	if oneRecords[0].ID == twoRecords[0].ID {
		t.Fatalf("accounts unexpectedly received the same attendance record id %d", oneRecords[0].ID)
	}
}

func TestAttendanceSeatsSyncsClassForRecognizedStudent(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "runtime-seat-class-sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	student, err := st.CreateStudent(ctx, "SEAT-SYNC-001", "班级同步学生", "自动同步班")
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{store: st}
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/attendance/seats?class_name="+url.QueryEscape(student.ClassName)+"&day="+time.Now().Format("2006-01-02"),
		nil,
	)
	recorder := httptest.NewRecorder()
	server.attendanceSeats(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("attendance seat board status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var board store.AttendanceBoard
	if err := json.Unmarshal(recorder.Body.Bytes(), &board); err != nil {
		t.Fatal(err)
	}
	if board.Class.Name != student.ClassName || board.Total != 1 || board.Students[0].StudentID != student.ID {
		t.Fatalf("recognized student's class seat board was not returned: %#v", board)
	}
}

