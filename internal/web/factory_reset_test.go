package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/hwyc888/FaceSign/internal/store"
)

func TestFactoryResetRequiresAdminPasswordAndExactConfirmation(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "factory-reset-api.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	password := "primary-admin-password"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	createdAdmin, err := st.CreateInitialAdmin(ctx, "primary-admin", string(hash))
	if err != nil {
		t.Fatal(err)
	}
	admin, err := st.UserByUsername(ctx, createdAdmin.Username)
	if err != nil {
		t.Fatal(err)
	}
	operator, err := st.CreateUser(ctx, "operator", "operator-hash", store.User{})
	if err != nil {
		t.Fatal(err)
	}
	student, err := st.CreateStudent(ctx, "RESET-API-001", "恢复接口测试", "测试班")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddFaceSample(ctx, student.ID, "正面", []byte{1, 2, 3, 4}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.MarkAttendanceForUser(ctx, admin.ID, student, .91, time.Now()); err != nil {
		t.Fatal(err)
	}

	defaults := store.RecognitionThresholds{
		MatchThreshold: .68, DetectionThreshold: .50,
		LivenessPassThreshold: .60, LivenessFrameThreshold: .55,
		LivenessSpoofThreshold: .40,
	}
	custom := defaults
	custom.MatchThreshold = .77
	if err := st.SaveRecognitionThresholds(ctx, custom); err != nil {
		t.Fatal(err)
	}
	s := &Server{
		store: st, matchThreshold: defaults.MatchThreshold, detectionThreshold: defaults.DetectionThreshold,
		debugDefaults: defaults, debugCurrent: custom,
		tracker: newRecognitionTracker(), personTracker: newPersonTracker(),
	}

	request := func(user store.User, password, confirmation string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"password": password, "confirmation": confirmation})
		req := httptest.NewRequest(http.MethodPost, "/api/factory-reset", strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		s.factoryReset(rec, requestAsUser(req, user))
		return rec
	}

	denied := request(operator, password, factoryResetConfirmation)
	if denied.Code != http.StatusForbidden {
		t.Fatalf("ordinary account factory reset status=%d body=%s", denied.Code, denied.Body.String())
	}
	wrongPhrase := request(admin, password, "确认清空")
	if wrongPhrase.Code != http.StatusBadRequest {
		t.Fatalf("wrong confirmation status=%d body=%s", wrongPhrase.Code, wrongPhrase.Body.String())
	}
	wrongPassword := request(admin, "wrong-password", factoryResetConfirmation)
	if wrongPassword.Code != http.StatusBadRequest {
		t.Fatalf("wrong password status=%d body=%s", wrongPassword.Code, wrongPassword.Body.String())
	}
	if count, err := st.UserCount(ctx); err != nil || count != 2 {
		t.Fatalf("failed confirmations must not mutate accounts: count=%d err=%v", count, err)
	}
	if records, err := st.ListAttendance(ctx, time.Now().Format("2006-01-02")); err != nil || len(records) != 1 {
		t.Fatalf("failed confirmations must not delete attendance: %#v err=%v", records, err)
	}

	success := request(admin, password, factoryResetConfirmation)
	if success.Code != http.StatusOK {
		t.Fatalf("primary admin factory reset status=%d body=%s", success.Code, success.Body.String())
	}
	if !strings.Contains(success.Body.String(), `"setup_required":true`) {
		t.Fatalf("factory reset response should require first-admin setup: %s", success.Body.String())
	}
	if len(success.Result().Cookies()) == 0 || success.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatalf("factory reset should clear the current session cookie: %#v", success.Result().Cookies())
	}
	if current := s.currentRecognitionThresholds(); current != defaults {
		t.Fatalf("factory reset did not restore in-memory recognition defaults: %#v", current)
	}
	if s.faceCacheLoaded || len(s.faceCache) != 0 {
		t.Fatalf("factory reset should invalidate the in-memory face cache")
	}
	if _, err := st.CreateInitialAdmin(ctx, "new-primary-admin", "new-hash"); err != nil {
		t.Fatalf("initial admin setup should be available after reset: %v", err)
	}
}


func TestFactoryResetAllowsDelegatedAdmin(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "factory-reset-delegated-admin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	primaryPassword := "primary-admin-password"
	primaryHash, err := bcrypt.GenerateFromPassword([]byte(primaryPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	createdPrimary, err := st.CreateInitialAdmin(ctx, "primary-admin", string(primaryHash))
	if err != nil {
		t.Fatal(err)
	}
	primary, err := st.UserByUsername(ctx, createdPrimary.Username)
	if err != nil {
		t.Fatal(err)
	}

	delegatedPassword := "delegated-admin-password"
	delegatedHash, err := bcrypt.GenerateFromPassword([]byte(delegatedPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	createdDelegated, err := st.CreateUser(ctx, "delegated-admin", string(delegatedHash), store.User{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetUserAdminRole(ctx, primary.ID, createdDelegated.ID, true); err != nil {
		t.Fatal(err)
	}
	delegated, err := st.UserByUsername(ctx, createdDelegated.Username)
	if err != nil {
		t.Fatal(err)
	}
	if !delegated.IsAdmin || delegated.IsPrimaryAdmin {
		t.Fatalf("test account must be a delegated administrator: %#v", delegated)
	}

	s := &Server{
		store:         st,
		tracker:       newRecognitionTracker(),
		personTracker: newPersonTracker(),
	}
	body, err := json.Marshal(map[string]string{
		"password":     delegatedPassword,
		"confirmation": factoryResetConfirmation,
	})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/factory-reset", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	s.factoryReset(rec, requestAsUser(req, delegated))
	if rec.Code != http.StatusOK {
		t.Fatalf("delegated admin factory reset status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"setup_required":true`) {
		t.Fatalf("factory reset response should require first-admin setup: %s", rec.Body.String())
	}
	if count, err := st.UserCount(ctx); err != nil || count != 0 {
		t.Fatalf("delegated admin factory reset should clear all accounts: count=%d err=%v", count, err)
	}
	if len(rec.Result().Cookies()) == 0 || rec.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatalf("factory reset should clear the delegated administrator session: %#v", rec.Result().Cookies())
	}
	if _, err := st.CreateInitialAdmin(ctx, "new-primary-admin", "new-hash"); err != nil {
		t.Fatalf("initial admin setup should be available after delegated-admin reset: %v", err)
	}
}
