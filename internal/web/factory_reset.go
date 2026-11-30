package web

import (
	"context"
	"errors"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const factoryResetConfirmation = "恢复出厂设置"

func (s *Server) factoryReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	user := authUser(r)
	if !user.IsAdmin || !user.IsPrimaryAdmin {
		writeError(w, http.StatusForbidden, errors.New("只有首个管理员可以恢复出厂设置"))
		return
	}

	var in struct {
		Password      string `json:"password"`
		Confirmation  string `json:"confirmation"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if in.Confirmation != factoryResetConfirmation {
		writeError(w, http.StatusBadRequest, errors.New("确认文字不正确，请完整输入“恢复出厂设置”"))
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {
		writeError(w, http.StatusUnauthorized, errors.New("管理员密码不正确"))
		return
	}

	if err := s.store.ResetFactory(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, errors.New("恢复出厂设置失败："+err.Error()))
		return
	}
	s.resetRuntimeAfterFactoryReset(r.Context())
	clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"setup_required": true,
		"message":       "系统数据已清空，请重新创建首个管理员账户",
	})
}

func (s *Server) resetRuntimeAfterFactoryReset(ctx context.Context) {
	s.stopAllNetworkCameraStreams()
	if s.engine != nil {
		s.refreshFaceCacheAfterMutation(ctx)
	} else {
		s.faceCacheMu.Lock()
		s.faceCache = nil
		s.faceCacheLoaded = false
		s.faceCacheMu.Unlock()
	}

	if s.tracker != nil {
		s.tracker.ResetSessions()
	}
	if s.personTracker != nil {
		s.personTracker.ResetSessions()
	}

	s.personDetectionMu.Lock()
	s.personDetectionCache = make(map[string]personDetectionCacheEntry)
	s.personDetectionMu.Unlock()

	s.cameraRecognitionMu.Lock()
	s.cameraRecognitionBusy = make(map[int64]bool)
	s.cameraRecognitionNextAt = make(map[int64]time.Time)
	s.cameraRecognitionMu.Unlock()

	s.cameraAgentMu.Lock()
	s.cameraAgentFrames = make(map[string]cameraAgentFrame)
	s.cameraAgentMu.Unlock()

	s.networkCameraMu.Lock()
	s.networkCameraFrames = make(map[int64]*networkCameraFrameCache)
	s.networkCameraMu.Unlock()

	s.networkCameraStreamMu.Lock()
	s.networkCameraPreviewClients = make(map[int64]int)
	s.networkCameraStreamMu.Unlock()

	s.photoImportMu.Lock()
	s.photoImports = make(map[string]*photoImportSession)
	s.photoImportMu.Unlock()

	s.metricsMu.Lock()
	s.recognitionMetrics = newRecognitionMetrics()
	s.metricsMu.Unlock()

	s.debugMu.Lock()
	defaults := s.debugDefaults
	if defaults.MatchThreshold == 0 {
		defaults = baselineRecognitionThresholds(s.matchThreshold, s.detectionThreshold)
		s.debugDefaults = defaults
	}
	s.debugCurrent = defaults
	s.debugMu.Unlock()
	if s.tracker != nil {
		s.tracker.SetThresholds(defaults.LivenessFrameThreshold, defaults.LivenessPassThreshold, defaults.LivenessSpoofThreshold)
	}
}
