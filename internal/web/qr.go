package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"image/jpeg"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/hwyc888/FaceSign/internal/face"
	"github.com/hwyc888/FaceSign/internal/store"
	"github.com/skip2/go-qrcode"
)

type qrRegistry struct {
	sync.Mutex
	sessions map[int64]*qrSession
	busy     int
}
type qrConfig struct {
	Class    string `json:"class"`
	Day      string `json:"day"`
	Start    string `json:"start"`
	Late     string `json:"late"`
	End      string `json:"end"`
	Interval int    `json:"interval"`
	Live     bool   `json:"live"`
}
type qrEntry struct {
	Name string `json:"name"`
	Seat int    `json:"seat"`
	Time string `json:"time"`
	Late bool   `json:"late"`
}
type qrSession struct {
	qrConfig
	owner                     int64
	login                     string
	start, late, end, expires time.Time
	code, png, origin         string
	tickets                   map[string]time.Time
	done                      map[int64]bool
	records                   []qrEntry
	verifying                 int
}

func (q *qrSession) configure(now time.Time) bool {
	parse := func(clock string) time.Time {
		v, _ := time.ParseInLocation("2006-01-02 15:04", q.Day+" "+clock, now.Location())
		return v
	}
	q.start, q.late, q.end = parse(q.Start), parse(q.Late), parse(q.End)
	return q.Class != "" && !q.start.IsZero() && q.start.Before(q.late) && !q.late.After(q.end) && now.Before(q.end) && q.Interval > 0
}
func (q *qrSession) active(now time.Time) bool { return !now.Before(q.start) && now.Before(q.end) }
func (q *qrSession) rotate(now time.Time) error {
	token, _, err := newSessionToken()
	if err != nil {
		return err
	}
	png, err := qrcode.Encode(q.origin+"/qr.html#"+token, qrcode.Medium, 480)
	if err != nil {
		return err
	}
	q.png = base64.StdEncoding.EncodeToString(png)
	q.code = token
	// Compare seconds before converting to nanoseconds to avoid duration overflow.
	q.expires = q.end
	if int64(q.Interval) <= int64(q.end.Sub(now)/time.Second) {
		q.expires = now.Add(time.Duration(q.Interval) * time.Second)
	}
	return nil
}
func (q *qrSession) prune(now time.Time) {
	for k, v := range q.tickets {
		if !now.Before(v) {
			delete(q.tickets, k)
		}
	}
}
func (s *Server) qrControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Action string   `json:"action"`
		Config qrConfig `json:"config"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, 400, err)
		return
	}
	user := authUser(r)
	now := time.Now()
	var created *qrSession
	if req.Action == "start" {
		u, err := url.Parse(r.Header.Get("Origin"))
		if err != nil || u.Scheme != "https" || u.Host != r.Host || u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1" {
			writeError(w, 400, errors.New("请通过手机可访问的 HTTPS 域名打开签到页"))
			return
		}
		q := &qrSession{qrConfig: req.Config, owner: user.ID, origin: u.String(), login: sessionTokenHash(requestSessionToken(r)), tickets: map[string]time.Time{}, done: map[int64]bool{}}
		if !q.configure(now) {
			writeError(w, 400, errors.New("检查班级、日期和时间顺序，换码间隔须为正整数秒"))
			return
		}
		if !q.Live {
			disabled, err := s.store.DisableLivenessDetection(r.Context())
			if err != nil || !disabled || !user.IsAdmin {
				writeError(w, 403, errors.New("当前策略要求活体检测"))
				return
			}
		}
		created = q
	}
	s.qr.Lock()
	defer s.qr.Unlock()
	if s.qr.sessions == nil {
		s.qr.sessions = map[int64]*qrSession{}
	}
	for id, session := range s.qr.sessions {
		if !now.Before(session.end) {
			delete(s.qr.sessions, id)
		}
	}
	q := s.qr.sessions[user.ID]
	switch req.Action {
	case "start":
		if q != nil {
			writeError(w, 409, errors.New("请先结束当前签到"))
			return
		}
		q = created
	case "end":
		delete(s.qr.sessions, user.ID)
		q = nil
	case "rotate", "status":
	default:
		writeError(w, 400, errors.New("无效操作"))
		return
	}
	if q == nil {
		writeJSON(w, 200, map[string]bool{"open": false})
		return
	}
	if _, err := s.store.UserBySession(r.Context(), q.login, now); err != nil {
		delete(s.qr.sessions, user.ID)
		writeJSON(w, 200, map[string]bool{"open": false})
		return
	}
	classes, err := s.store.ListClasses(r.Context())
	if err != nil {
		writeError(w, 500, errors.New("班级读取失败"))
		return
	}
	total := -1
	for _, c := range classes {
		if c.Name == q.Class {
			total = c.StudentCount
		}
	}
	if total < 0 {
		delete(s.qr.sessions, user.ID)
		writeError(w, 400, errors.New("班级不存在"))
		return
	}
	if q.active(now) && (!now.Before(q.expires) || req.Action == "rotate") {
		if err := q.rotate(now); err != nil {
			writeError(w, 500, errors.New("换码失败"))
			return
		}
	}
	s.qr.sessions[user.ID] = q
	q.prune(now)
	writeJSON(w, 200, map[string]any{"open": true, "config": q.qrConfig, "running": q.active(now), "png": q.png, "seconds": max(0, int(q.expires.Sub(now).Seconds()+0.999)), "remaining_ms": max(0, q.expires.Sub(time.Now()).Milliseconds()), "total": total, "pending": len(q.tickets) + q.verifying, "records": q.records})
}

// The rotating code only grants a short, single-use camera upload ticket.
// Neither credential grants access to the teacher's account or face library.
func (s *Server) qrScan(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "POST" || r.TLS == nil || r.Header.Get("Origin") != "https://"+r.Host {
		http.Error(w, "请使用 HTTPS 扫码", 403)
		return
	}
	token := r.Header.Get("X-FaceSign-Code")
	ticket := r.Header.Get("X-FaceSign-Ticket")
	now := time.Now()
	s.qr.Lock()
	var q *qrSession
	for _, item := range s.qr.sessions {
		if !item.active(now) || item.origin != r.Header.Get("Origin") {
			continue
		}
		item.prune(now)
		if token != "" && item.code == token && now.Before(item.expires) {
			if len(item.tickets) >= 256 {
				s.qr.Unlock()
				http.Error(w, "请稍后再试", 429)
				return
			}
			key, _, err := newSessionToken()
			if err != nil {
				s.qr.Unlock()
				http.Error(w, "请重新扫码", 500)
				return
			}
			item.tickets[key] = now.Add(60 * time.Second)
			s.qr.Unlock()
			writeJSON(w, 200, map[string]any{"ticket": key, "class": item.Class, "live": item.Live})
			return
		}
		if _, ok := item.tickets[ticket]; ticket != "" && ok {
			q = item
			break
		}
	}
	if q == nil {
		s.qr.Unlock()
		http.Error(w, "二维码已失效，请重新扫码", 410)
		return
	}
	if s.qr.busy >= 4 {
		s.qr.Unlock()
		http.Error(w, "核验繁忙，请稍后重试", 429)
		return
	}
	delete(q.tickets, ticket)
	q.verifying++
	s.qr.busy++
	s.qr.Unlock()
	defer func() { s.qr.Lock(); s.qr.busy--; q.verifying--; s.qr.Unlock() }()
	if err := s.verifyQR(w, r, q); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
func (s *Server) verifyQR(w http.ResponseWriter, r *http.Request, q *qrSession) error {
	invalid := errors.New("未通过核验，请本人正对镜头重新扫码")
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		return invalid
	}
	defer r.MultipartForm.RemoveAll()
	frames := r.MultipartForm.File["frame"]
	if len(frames) != 3 || s.engine == nil || s.liveness == nil {
		return invalid
	}
	samples, err := s.cachedFaceSamples(r.Context())
	if err != nil {
		return invalid
	}
	th := s.currentRecognitionThresholds()
	tracker := newRecognitionTracker()
	tracker.SetThresholds(th.LivenessFrameThreshold, th.LivenessPassThreshold, th.LivenessSpoofThreshold)
	var student store.Student
	var similarity float64
	var live bool
	var seen = map[[32]byte]bool{}
	for _, part := range frames {
		file, err := part.Open()
		if err != nil {
			return invalid
		}
		data, err := io.ReadAll(file)
		file.Close()
		key := sha256.Sum256(data)
		if err != nil || seen[key] {
			return invalid
		}
		seen[key] = true
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width > 1280 || cfg.Height > 1280 {
			return invalid
		}
		img, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			return invalid
		}
		faces, err := s.engine.DetectAll(img, th.DetectionThreshold)
		if err != nil || len(faces) != 1 {
			return invalid
		}
		d := faces[0]
		quality := scoreFaceQualityWithThreshold(img, d, minRecognitionFaceQuality)
		if quality.Score < minRecognitionFaceQuality {
			return invalid
		}
		feat, err := s.engine.Feature(img, d)
		if err != nil {
			return invalid
		}
		var best store.Student
		score := 0.0
		for _, sample := range samples {
			if v := face.Similarity(feat, sample.Feature); v > score {
				score = v
				best = sample.Student
			}
		}
		if best.ID == 0 || best.ClassName != q.Class || score < th.MatchThreshold || (student.ID != 0 && student.ID != best.ID) {
			return invalid
		}
		student = best
		similarity += score / 3
		if q.Live {
			v, err := s.liveness.Score(img, d.Rectangle)
			if err != nil {
				return invalid
			}
			decision := tracker.Observe("qr", []recognitionObservation{{Student: student, Similarity: score, LiveScore: v, FaceQuality: quality.Score}}, time.Now())
			live = len(decision) == 1 && decision[0].Verified
		}
	}
	if q.Live && !live {
		return invalid
	}
	s.qr.Lock()
	defer s.qr.Unlock()
	now := time.Now()
	if s.qr.sessions[q.owner] != q || !q.active(now) {
		return errors.New("本场签到已结束")
	}
	user, err := s.store.UserBySession(r.Context(), q.login, now)
	if err != nil || user.ID != q.owner {
		return invalid
	}
	if !q.Live {
		disabled, err := s.store.DisableLivenessDetection(r.Context())
		if err != nil || !disabled || !user.IsAdmin {
			return invalid
		}
	}
	current, err := s.store.StudentByID(r.Context(), student.ID)
	if err != nil || current.ClassName != q.Class {
		return invalid
	}
	if q.done[student.ID] {
		return nil
	}
	if _, _, err := s.store.MarkQRAttendanceForUser(r.Context(), q.owner, current, similarity, now); err != nil {
		return errors.New("记录失败，请联系老师")
	}
	q.done[student.ID] = true
	q.records = append(q.records, qrEntry{current.Name, current.SeatNo, now.Format("15:04:05"), !now.Before(q.late)})
	return nil
}
