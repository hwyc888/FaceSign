package web

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"github.com/hwyc888/FaceSign/internal/face"
	"github.com/hwyc888/FaceSign/internal/liveness"
	"github.com/hwyc888/FaceSign/internal/licensing"
	"github.com/hwyc888/FaceSign/internal/person"
	"github.com/hwyc888/FaceSign/internal/store"
)

type Server struct {
	logger             *slog.Logger
	store              *store.Store
	engine             *face.Engine
	liveness           *liveness.Engine
	personEngine        *person.Engine
	license             *licensing.Manager
	tracker             *recognitionTracker
	personTracker       *personTracker
	faceCacheMu         sync.RWMutex
	faceCacheLoaded     bool
	faceCache           []decodedFaceSample
	personDetectionMu    sync.Mutex
	personDetectionCache map[string]personDetectionCacheEntry
	cameraRecognitionMu     sync.Mutex
	cameraRecognitionBusy   map[int64]bool
	cameraRecognitionNextAt map[int64]time.Time
	matchThreshold     float64
	detectionThreshold float64
	debugMu            sync.RWMutex
	debugDefaults      store.RecognitionThresholds
	debugCurrent       store.RecognitionThresholds
	metricsMu          sync.Mutex
	recognitionMetrics *recognitionMetrics
	version            string
	home               []byte
	static             http.Handler
	photoImportMu      sync.Mutex
	photoImports       map[string]*photoImportSession
	cameraAgentMu          sync.RWMutex
	cameraAgentFrames      map[string]cameraAgentFrame
	networkCameraMu        sync.Mutex
	networkCameraFrames    map[int64]*networkCameraFrameCache
	networkCameraStreamMu        sync.Mutex
	networkCameraStreams         map[int64]*networkCameraStream
	networkCameraPreviewStreams  map[int64]*networkCameraStream
	networkCameraPreviewClients  map[int64]int
}

func New(logger *slog.Logger, st *store.Store, engine *face.Engine, live *liveness.Engine, personEngine *person.Engine, matchThreshold, detectionThreshold float64, version string) (*Server, error) {
	sub, err := fs.Sub(assets, "assets")
	if err != nil {
		return nil, err
	}
	home, err := assets.ReadFile("assets/index.html")
	if err != nil {
		return nil, err
	}
	server := &Server{
		logger:             logger,
		store:              st,
		engine:             engine,
		liveness:           live,
		personEngine:        personEngine,
		tracker:            newRecognitionTracker(),
		personTracker:      newPersonTracker(),
		recognitionMetrics: newRecognitionMetrics(),
		personDetectionCache:  make(map[string]personDetectionCacheEntry),
		cameraRecognitionBusy:   make(map[int64]bool),
		cameraRecognitionNextAt: make(map[int64]time.Time),
		matchThreshold:     matchThreshold,
		detectionThreshold: detectionThreshold,
		version:            version,
		home:               home,
		static:             http.FileServer(http.FS(sub)),
		photoImports:       make(map[string]*photoImportSession),
		cameraAgentFrames:    make(map[string]cameraAgentFrame),
		networkCameraFrames:         make(map[int64]*networkCameraFrameCache),
		networkCameraStreams:        make(map[int64]*networkCameraStream),
		networkCameraPreviewStreams: make(map[int64]*networkCameraStream),
		networkCameraPreviewClients: make(map[int64]int),
	}
	defaults := baselineRecognitionThresholds(matchThreshold, detectionThreshold)
	current, err := st.LoadRecognitionThresholds(context.Background(), defaults)
	if err != nil {
		return nil, fmt.Errorf("读取识别调试阈值失败: %w", err)
	}
	if err := validateRecognitionThresholds(current); err != nil {
		return nil, fmt.Errorf("已保存的识别调试参数无效: %w", err)
	}
	server.debugDefaults = defaults
	server.debugCurrent = current
	server.tracker.SetThresholds(current.LivenessFrameThreshold, current.LivenessPassThreshold, current.LivenessSpoofThreshold)
	if err := server.reloadFaceCache(context.Background()); err != nil {
		return nil, fmt.Errorf("预加载人脸特征缓存失败: %w", err)
	}
	return server, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/license/status", s.licenseStatus)
	mux.HandleFunc("/api/license/activate", s.licenseActivate)
	mux.HandleFunc("/api/license/check", s.licenseCheck)
	mux.HandleFunc("/api/license/forget", s.licenseForget)
	mux.HandleFunc("/api/auth/status", s.authStatus)
	mux.HandleFunc("/api/auth/setup", s.authSetup)
	mux.HandleFunc("/api/auth/login", s.authLogin)
	mux.HandleFunc("/api/auth/logout", s.authLogout)
	mux.HandleFunc("/api/auth/password", s.authPassword)
	mux.HandleFunc("/api/users", s.users)
	mux.HandleFunc("/api/users/", s.userAction)
	mux.HandleFunc("/api/health", s.health)
	mux.HandleFunc("/api/version", s.versionInfo)
	mux.HandleFunc("/api/settings", s.settings)
	mux.HandleFunc("/api/factory-reset", s.factoryReset)
	mux.HandleFunc("/api/debug/thresholds", s.recognitionDebugThresholds)
	mux.HandleFunc("/api/debug/thresholds/reset", s.resetRecognitionDebugThresholds)
	mux.HandleFunc("/api/students", s.students)
	mux.HandleFunc("/api/students/", s.studentAction)
	mux.HandleFunc("/api/classes", s.classes)
	mux.HandleFunc("/api/classes/", s.classAction)
	mux.HandleFunc("/api/enrollment/check", s.enrollmentCheck)
	mux.HandleFunc("/api/enrollment/create", s.createEnrollment)
	mux.HandleFunc("/api/recognize", s.recognize)
	mux.HandleFunc("/api/face-compare", s.faceCompare)
	mux.HandleFunc("/api/recognition-stats", s.recognitionStats)
	mux.HandleFunc("/api/attendance/seats", s.attendanceSeats)
	mux.HandleFunc("/api/attendance", s.attendance)
	mux.HandleFunc("/api/attendance/", s.attendanceSnapshot)
	mux.HandleFunc("/api/cache/attendance-snapshots", s.attendanceSnapshotCache)
	mux.HandleFunc("/api/cameras", s.cameras)
	mux.HandleFunc("/api/cameras/test", s.cameraTest)
	mux.HandleFunc("/api/host-camera-devices", s.hostCameraDevices)
	mux.HandleFunc("/api/cameras/", s.cameraAction)
	mux.HandleFunc("/api/camera-agents/frame", s.cameraAgentFrameUpload)
	mux.HandleFunc("/api/photo-import/analyze", s.photoImportAnalyze)
	mux.HandleFunc("/api/photo-import/", s.photoImportAction)
	mux.HandleFunc("/", s.root)
	return s.logging(s.licenseMiddleware(s.authMiddleware(mux)))
}

func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		defer func() {
			if recovered := recover(); recovered != nil {
				logger := s.logger
				if logger == nil {
					logger = slog.Default()
				}
				logger.Error("http handler panic",
					"method", r.Method,
					"path", r.URL.Path,
					"panic", fmt.Sprint(recovered),
					"stack", string(debug.Stack()),
				)
				writeError(w, http.StatusInternalServerError, fmt.Errorf("FaceSign 处理请求时发生内部异常，请重试；详细原因已写入服务日志"))
			}
			logger := s.logger
			if logger == nil {
				logger = slog.Default()
			}
			logger.Debug("http request", "method", r.Method, "path", r.URL.Path, "elapsed", time.Since(started))
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) root(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-FaceSign-Version", s.version)
		s.static.ServeHTTP(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-FaceSign-Version", s.version)
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(s.home)
	}
}

