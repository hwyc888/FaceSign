package store

import (
	"context"
	"testing"
	"time"
)

func TestDailyAttendanceSource(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	u, err := s.CreateInitialAdmin(ctx, "teacher", "hash")
	if err != nil {
		t.Fatal(err)
	}
	student, err := s.CreateStudent(ctx, "101", "测试", "一班")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 16, 8, 0, 0, 0, time.Local)
	for i, want := range []string{"qr", "qr", "mixed", "mixed"} {
		mark := s.MarkQRAttendanceForUser
		if i == 2 {
			mark = s.MarkAttendanceForUser
		}
		a, _, err := mark(ctx, u.ID, student, .95, now.Add(time.Duration(i)*time.Minute))
		if err != nil || a.CheckinType != want {
			t.Fatalf("write: %+v %v", a, err)
		}
		rows, err := s.ListAttendanceForUser(ctx, u.ID, "2026-12-16")
		if err != nil || len(rows) != 1 || rows[0].CheckinType != want || rows[0].RecognitionCount != i+1 {
			t.Fatalf("read: %+v %v", rows, err)
		}
	}
}
