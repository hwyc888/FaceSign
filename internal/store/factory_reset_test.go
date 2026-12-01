package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFactoryResetClearsBusinessDataAndRestoresDefaults(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "factory-reset.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	admin, err := s.CreateInitialAdmin(ctx, "factory-admin", "hash")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateUser(ctx, "factory-user", "hash", User{CanAddStudents: true}); err != nil {
		t.Fatal(err)
	}
	class, err := s.CreateClass(ctx, "恢复测试班")
	if err != nil {
		t.Fatal(err)
	}
	student, err := s.CreateStudent(ctx, "RESET-001", "恢复测试学生", class.Name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddFaceSample(ctx, student.ID, "正面", []byte{1, 2, 3, 4}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.MarkAttendanceForUser(ctx, admin.ID, student, .91, time.Date(2026, 11, 30, 8, 0, 0, 0, time.Local)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveAttendanceSnapshot(ctx, 1, []byte("snapshot-jpeg")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCamera(ctx, CameraInput{
		Name: "恢复测试摄像头", Kind: "browser", DeviceID: "user",
		Width: 1280, Height: 720, FPS: 30,
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateAppSettings(ctx, AppSettings{
		AutoStartCheckin: true, RealtimeStatusEnabled: false,
		DisableLivenessDetection: true,
	}); err != nil {
		t.Fatal(err)
	}
	defaults := RecognitionThresholds{
		MatchThreshold: .68, DetectionThreshold: .50,
		LivenessPassThreshold: .60, LivenessFrameThreshold: .55,
		LivenessSpoofThreshold: .40,
	}
	overrides := defaults
	overrides.MatchThreshold = .74
	if err := s.SaveRecognitionThresholds(ctx, overrides); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordRecognitionStats(ctx, []int64{student.ID}, []string{"unknown-track"}); err != nil {
		t.Fatal(err)
	}

	before, err := s.AttendanceSnapshotCacheStats(ctx)
	if err != nil || before.Count != 1 {
		t.Fatalf("expected one snapshot before reset: %#v err=%v", before, err)
	}
	if err := s.ResetFactory(ctx); err != nil {
		t.Fatal(err)
	}

	users, err := s.UserCount(ctx)
	if err != nil || users != 0 {
		t.Fatalf("factory reset left %d users, err=%v", users, err)
	}
	students, err := s.ListStudents(ctx)
	if err != nil || len(students) != 0 {
		t.Fatalf("factory reset left students: %#v err=%v", students, err)
	}
	classes, err := s.ListClasses(ctx)
	if err != nil || len(classes) != 0 {
		t.Fatalf("factory reset left classes: %#v err=%v", classes, err)
	}
	cameras, err := s.ListCameras(ctx)
	if err != nil || len(cameras) != 0 {
		t.Fatalf("factory reset left cameras: %#v err=%v", cameras, err)
	}
	attendance, err := s.ListAttendance(ctx, "2026-11-30")
	if err != nil || len(attendance) != 0 {
		t.Fatalf("factory reset left attendance: %#v err=%v", attendance, err)
	}
	stats, err := s.RecognitionStats(ctx)
	if err != nil || stats != (RecognitionStats{}) {
		t.Fatalf("factory reset left recognition stats: %#v err=%v", stats, err)
	}
	settings, err := s.AppSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if settings.AutoStartCheckin || !settings.RealtimeStatusEnabled || settings.DisableLivenessDetection {
		t.Fatalf("factory reset did not restore default app settings: %#v", settings)
	}
	loadedThresholds, err := s.LoadRecognitionThresholds(ctx, defaults)
	if err != nil || loadedThresholds != defaults {
		t.Fatalf("factory reset did not restore default thresholds: %#v err=%v", loadedThresholds, err)
	}
	after, err := s.AttendanceSnapshotCacheStats(ctx)
	if err != nil || after.Count != 0 || after.Bytes != 0 {
		t.Fatalf("factory reset left snapshot cache: %#v err=%v", after, err)
	}
	if _, err := s.AttendanceSnapshotPath(ctx, 1); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("factory reset should remove snapshot files: %v", err)
	}
	var faceSamples, archivedSamples int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM face_samples").Scan(&faceSamples); err != nil {
		t.Fatal(err)
	}
	var archiveTableExists int
	if err := s.db.QueryRow(
		"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='face_samples_archive'",
	).Scan(&archiveTableExists); err != nil {
		t.Fatal(err)
	}
	if archiveTableExists > 0 {
		if err := s.db.QueryRow("SELECT COUNT(*) FROM face_samples_archive").Scan(&archivedSamples); err != nil {
			t.Fatal(err)
		}
	}
	if faceSamples != 0 || archivedSamples != 0 {
		t.Fatalf("factory reset left face samples: active=%d archived=%d", faceSamples, archivedSamples)
	}

	// The database is ready for the first-admin bootstrap again.
	if _, err := s.CreateInitialAdmin(ctx, "new-primary", "new-hash"); err != nil {
		t.Fatalf("first admin should be creatable after reset: %v", err)
	}
}
