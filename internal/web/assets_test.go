package web

import (
	"strings"
	"testing"
)

func TestFrontendModulesAreEmbedded(t *testing.T) {
	modules := []string{
		"assets/js/core.js",
		"assets/js/navigation.js",
		"assets/js/camera.js",
		"assets/js/cameras.js",
		"assets/js/seating.js",
		"assets/js/recognition.js",
		"assets/js/settings.js",
		"assets/js/factory_reset.js",
		"assets/js/debug.js",
		"assets/js/enrollment.js",
		"assets/js/classes.js",
		"assets/js/seat_editor.js",
		"assets/js/students.js",
		"assets/js/photo_import.js",
		"assets/js/attendance.js",
		"assets/js/face_compare.js",
		"assets/js/users.js",
		"assets/js/auth.js",
		"assets/js/boot.js",
	}
	for _, path := range modules {
		data, err := assets.ReadFile(path)
		if err != nil { t.Fatalf("read %s: %v", path, err) }
		if len(data) == 0 { t.Fatalf("%s is empty", path) }
	}
}

func TestClassActionSelectorsUseQuerySelectorAll(t *testing.T) {
	data, err := assets.ReadFile("assets/js/classes.js")
	if err != nil { t.Fatal(err) }
	script := string(data)
	for _, selector := range []string{"up", "down", "edit", "delete"} {
		want := "$$('[data-class-" + selector + "]').forEach"
		if !strings.Contains(script, want) {
			t.Fatalf("class action selector %q must use querySelectorAll before forEach", selector)
		}
	}
}


func TestEnrollmentWorkbenchKeepsCameraVisible(t *testing.T) {
	data, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	if !strings.Contains(html, `id="samplePanel"`) {
		t.Fatal("student enrollment must include the side sample panel")
	}
	if !strings.Contains(html, `class="capture-workbench"`) {
		t.Fatal("student enrollment must use the camera-first capture workbench")
	}
	if strings.Contains(html, `id="samplesModal"`) {
		t.Fatal("face samples must not use a modal that covers the camera")
	}
}


func TestPhotoImportUI(t *testing.T) {
	data, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, want := range []string{
		`id="photoImportFile"`,
		`id="photoImportPreview"`,
		`id="photoImportDefaultClass"`,
		`id="photoImportDefaultAngle"`,
		`id="photoImportBulkAngle"`,
		`id="applyPhotoImportAngle"`,
		`multiple accept=".jpg`,
			`/js/photo_import.js`,
			"可直接多选",
			"支持六种人脸角度",
			"左右方向、抬头/低头方向请在预览中人工确认",
		} {
		if !strings.Contains(html, want) {
			t.Fatalf("photo import UI missing %s", want)
		}
	}

	jsData, err := assets.ReadFile("assets/js/photo_import.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(jsData)
	for _, want := range []string{"fd.append('files'", "fd.append('file'", "fd.append('angle', defaultAngle)", "data-import-angle", "photoImportAngleChoices", "files.length > 500", "256 * 1024 * 1024"} {
		if !strings.Contains(script, want) {
			t.Fatalf("multi-image upload flow missing %q", want)
		}
	}
}


func TestSeatBoardUI(t *testing.T) {
	data, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, want := range []string{`id="checkinSeatBoard"`, `id="checkinSeatClass"`, `/js/seating.js`, `/js/seat_editor.js`, `id="classSeatRows"`, `id="classSeatsPerRow"`, `id="classLateAfter"`, `id="classDeadline"`, `id="classSeatEditor"`, `id="seatEditorBoard"`} {
		if !strings.Contains(html, want) {
			t.Fatalf("seat board UI missing %s", want)
		}
	}
}


func TestSeatBoardStatusFilters(t *testing.T) {
	data, err := assets.ReadFile("assets/js/seating.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{"data-seat-filter", "signed", "late", "waiting", "absent", "empty", "filtered-out"} {
		if !strings.Contains(script, want) {
			t.Fatalf("seat status filter missing %q", want)
		}
	}
}

func TestSeatEditorSupportsMoveAndSwap(t *testing.T) {
	data, err := assets.ReadFile("assets/js/seat_editor.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{"openClassSeatEditor", "target_seat_no", "交换座位", "未编座位"} {
		if !strings.Contains(script, want) {
			t.Fatalf("seat editor missing %q", want)
		}
	}
}


func TestStudentListSelectorsUseQuerySelectorAll(t *testing.T) {
	data, err := assets.ReadFile("assets/js/students.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, selector := range []string{"data-student-seat", "data-faces"} {
		good := "$$('[" + selector + "]').forEach"
		if !strings.Contains(script, good) {
			t.Fatalf("%s querySelectorAll binding is missing", selector)
		}
	}
	for _, line := range strings.Split(script, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "$(") && strings.Contains(line, ").forEach") {
			t.Fatalf("single-element selector cannot be iterated with forEach: %s", line)
		}
	}
}

func TestSeatEditorCollectionSelectorsUseQuerySelectorAll(t *testing.T) {
	data, err := assets.ReadFile("assets/js/seat_editor.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"$$('[data-editor-seat]').forEach",
		"$$('[data-editor-student]').forEach",
		"$$('[data-editor-student-id]').forEach",
		"$$('.seat-editor-cell').forEach",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("seat editor collection selector must use querySelectorAll: %s", want)
		}
	}
	for _, line := range strings.Split(script, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "$(") && strings.Contains(line, ").forEach") {
			t.Fatalf("single-element selector cannot be iterated with forEach: %s", line)
		}
	}
}

func TestSeatEditorSupportsNativeDragDrop(t *testing.T) {
	data, err := assets.ReadFile("assets/js/seat_editor.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		`draggable="true"`,
		"ondragstart",
		"ondragover",
		"ondrop",
		"dataTransfer.setData",
		"confirmSwap: false",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("seat editor drag/drop missing %q", want)
		}
	}
}


func TestCameraSettingsUI(t *testing.T) {
	data, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, want := range []string{
		`id="cameraForm"`,
		`id="cameraDevice"`,
		`id="cameraProtocol"`,
		`id="cameraSnapshotURL"`,
		`id="cameraStreamURL"`,
		`id="camerasBody"`,
		`id="cameraAgentID"`,
		`id="cameraAgentSecret"`,
		`id="generateCameraAgentSecret"`,
		`/js/cameras.js`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("camera settings UI missing %s", want)
		}
	}
}

func TestCameraFrontendSupportsLocalAndNetworkSources(t *testing.T) {
	data, err := assets.ReadFile("assets/js/cameras.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"/api/host-camera-devices",
		"device.id",
		"http_snapshot",
		"mjpeg",
		"rtsp",
		"agent_id",
		"Camera Agent",
		"/api/cameras/",
		"Digest",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("camera frontend missing %q", want)
		}
	}
}


func TestNetworkCameraPreviewAutoReconnects(t *testing.T) {
	data, err := assets.ReadFile("assets/js/camera.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"networkPreviewRetryTimer",
		"networkPreviewGeneration",
		"image.onerror",
		"setTimeout(() =>",
		"/stream?t=",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("network camera preview reconnect logic missing %q", want)
		}
	}
}

func TestEnrollmentFaceGuideCanBeMoved(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{
		`id="enrollFaceGuide"`,
		`tabindex="0"`,
		`Home键恢复居中`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("movable enrollment guide UI missing %s", want)
		}
	}

	jsData, err := assets.ReadFile("assets/js/enrollment.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(jsData)
	for _, want := range []string{
		"pointerdown",
		"pointermove",
		"setPointerCapture",
		"pointerup",
		"dblclick",
		"ArrowLeft",
		"ArrowRight",
		"ArrowUp",
		"ArrowDown",
		"resetEnrollmentFaceGuide",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("movable enrollment guide logic missing %q", want)
		}
	}

	cssData, err := assets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(cssData)
	for _, want := range []string{
		".face-guide.dragging",
		"pointer-events:auto",
		"touch-action:none",
		"cursor:grab",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("movable enrollment guide style missing %q", want)
		}
	}
}


func TestDuplicateEnrollmentSupportsProfileUpdateReview(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{
		`id="duplicateUpdateProfile"`,
		`id="duplicateUpdateModal"`,
		`id="duplicateUpdateForm"`,
		`id="duplicateDiffModal"`,
		`id="duplicateDiffList"`,
		`id="duplicateConfirmUpdate"`,
		`id="duplicateKeepOriginal"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("duplicate profile update UI missing %s", want)
		}
	}

	jsData, err := assets.ReadFile("assets/js/enrollment.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(jsData)
	for _, want := range []string{
		"duplicateProfileChanges",
		"资料与原记录一致，无需更新",
		"跨班自动清空",
		"pendingDuplicateProfileUpdate",
		"method: 'PUT'",
		"确认并保存",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("duplicate profile update flow missing %q", want)
		}
	}
}


func TestSeatEditorVisualStatesAreSessionOnly(t *testing.T) {
	jsData, err := assets.ReadFile("assets/js/seat_editor.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(jsData)
	for _, want := range []string{
		"classSeatEditorAdjustedSeats = new Set()",
		"classSeatEditorAdjustedSeats.has(seatNo)",
		"classSeatEditorAdjustedSeats.add(sourceSeatNo)",
		"classSeatEditorAdjustedSeats.add(Number(targetSeatNo))",
		"preserveAdjustments: true",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("seat editor transient adjustment tracking missing %q", want)
		}
	}

	cssData, err := assets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(cssData)
	for _, want := range []string{
		".seat-editor-cell.occupied{background:#e6f0ff",
		".seat-editor-cell.empty{background:#fff",
		".seat-editor-cell.adjusted{background:#fff0f0",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("seat editor visual state missing %q", want)
		}
	}
}


func TestRecognitionClientShowsPersonTracksAndBestFaceQuality(t *testing.T) {
	data, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"tracked_person_count",
		"waiting_face_count",
		"quality_score",
		"best_quality",
		"等待露脸",
		"等待更清晰人脸",
		"person.face_visible",
		"qualityThreshold",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("person-track/best-face UI missing %q", want)
		}
	}
}

func TestRecognitionClientUsesFastLivenessCadence(t *testing.T) {
	data, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"performance.now() - startedAt < maxDurationMs",
		"result.liveness_max_frames",
		"face.liveness_timed_out",
		"function recognitionFrameIntervalMS()",
		"const minGapMS = Math.max(80",
		"recoverableMS",
		"return 120;",
		"setTimeout(resolve, recognitionFrameIntervalMS())",
		"runAutoRecognitionLoop",
		"setTimeout(runAutoRecognitionLoop, recognitionFrameIntervalMS())",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("fast liveness client flow missing %q", want)
		}
	}
	if strings.Contains(script, "setInterval(() => recognizeFrame") {
		t.Fatal("auto recognition must use a sequential timeout loop instead of overlapping interval scans")
	}
}


func TestAttendanceShowsFirstLatestAndRecognitionCount(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{"首次签到", "签到类型", "最近识别", "识别次数"} {
		if !strings.Contains(html, want) {
			t.Fatalf("attendance table missing %q", want)
		}
	}

	attendanceData, err := assets.ReadFile("assets/js/attendance.js")
	if err != nil {
		t.Fatal(err)
	}
	attendanceScript := string(attendanceData)
	for _, want := range []string{"a.last_seen_at || a.checked_at", "a.recognition_count || 1", "a.checkin_type", "扫码签到", "colspan=\"9\""} {
		if !strings.Contains(attendanceScript, want) {
			t.Fatalf("attendance list missing %q", want)
		}
	}

	seatingData, err := assets.ReadFile("assets/js/seating.js")
	if err != nil {
		t.Fatal(err)
	}
	seatingScript := string(seatingData)
	for _, want := range []string{"最近识别", "student.last_seen_at", "student.recognition_count"} {
		if !strings.Contains(seatingScript, want) {
			t.Fatalf("seat board latest recognition display missing %q", want)
		}
	}
}


func TestAutoStartCheckinSettingUIAndFlow(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{
		`id="autoStartCheckin"`,
		`id="autoStartCheckinState"`,
		`id="realtimeStatusEnabled"`,
		`id="realtimeStatusEnabledState"`,
		`id="realtimeStatusMode"`,
		`id="realtimeStatusVideo"`,
		`id="realtimeStatusDrop"`,
		`id="realtimeStatusNetwork"`,
		`id="realtimeStatusRecognition"`,
		`id="realtimeStatusReason"`,
		`data-camera-fullscreen`,
		`/js/settings.js`,
		"进入“人脸签到”时自动打开摄像头并开启自动识别",
		"摄像头画面支持鼠标双击全屏，再双击恢复",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("auto check-in setting UI missing %q", want)
		}
	}

	settingsData, err := assets.ReadFile("assets/js/settings.js")
	if err != nil {
		t.Fatal(err)
	}
	settingsScript := string(settingsData)
	for _, want := range []string{
		"/api/settings",
		"auto_start_checkin",
		"realtime_status_enabled",
		"realtime_status_mode",
		"realtime_status_video",
		"realtime_status_drop",
		"realtime_status_network",
		"realtime_status_recognition",
		"realtime_status_reason",
		"setCameraRealtimeStatusEnabled(realtimeEnabled)",
		"setCameraRealtimeStatusFields(realtimeFields)",
		"enterCheckinPageAutoStart",
		"setAutoRecognitionEnabled(true)",
		"checkinAutoStartPromise",
		"await loadAppSettings(true)",
		"classList.contains('active')",
		"automatic check-in startup failed",
	} {
		if !strings.Contains(settingsScript, want) {
			t.Fatalf("auto check-in setting logic missing %q", want)
		}
	}

	navigationData, err := assets.ReadFile("assets/js/navigation.js")
	if err != nil {
		t.Fatal(err)
	}
	navigationScript := string(navigationData)
	for _, want := range []string{
		"name !== 'checkin'",
		"stopAutoRecognition()",
		"enterCheckinPageAutoStart()",
	} {
		if !strings.Contains(navigationScript, want) {
			t.Fatalf("check-in page lifecycle missing %q", want)
		}
	}
	if strings.Index(navigationScript, "enterCheckinPageAutoStart()") > strings.Index(navigationScript, "await loadClasses()") {
		t.Fatal("check-in auto-start must not wait for class and seat-board loading")
	}

	bootData, err := assets.ReadFile("assets/js/boot.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bootData), "enterCheckinPageAutoStart();") {
		t.Fatal("app startup must use the shared check-in auto-start flow")
	}

	recognitionData, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	recognitionScript := string(recognitionData)
	for _, want := range []string{
		"function stopAutoRecognition()",
		"async function setAutoRecognitionEnabled(enabled)",
		"classList.contains('active')",
	} {
		if !strings.Contains(recognitionScript, want) {
			t.Fatalf("auto recognition lifecycle missing %q", want)
		}
	}
}


func TestCameraSettingsSupportsPreSaveConnectionDiagnostics(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{
		`id="testCameraConfig"`,
		`id="cameraTestHeadline"`,
		`id="cameraTestChecks"`,
		"优先检查 RTSP/MJPEG 连续流",
		"HTTP Snapshot 回退",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("camera connection test UI missing %q", want)
		}
	}

	jsData, err := assets.ReadFile("assets/js/cameras.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(jsData)
	for _, want := range []string{
		"cameraFormPayload",
		"testCurrentCameraConfig",
		"/api/cameras/test",
		"renderCameraConnectionTest",
		"cameraTestFetchErrorMessage",
		"FaceSign 服务仍在线，但摄像头测试请求被异常中断",
		"无法连接 FaceSign 服务",
		"preview_base64",
		"camera_id: editingCameraID || 0",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("camera connection diagnostics missing %q", want)
		}
	}
}


func TestCameraAuthenticationAutoDetectUI(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{
		`<option value="auto">自动检测（推荐）</option>`,
		"自动选择 Digest / Basic / 无认证",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("camera auto authentication UI missing %q", want)
		}
	}

	jsData, err := assets.ReadFile("assets/js/cameras.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(jsData)
	for _, want := range []string{
		"$('#cameraAuthMode').value = 'auto'",
		"camera.auth_mode === 'auto' ? '自动检测'",
		"result.detected_auth",
		"自动检测认证",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("camera auto authentication flow missing %q", want)
		}
	}
}


func TestNetworkCameraUsesWebRTCH264H265WithMJPEGFallbackAndDirectRecognition(t *testing.T) {
	cameraData, err := assets.ReadFile("assets/js/camera.js")
	if err != nil {
		t.Fatal(err)
	}
	cameraScript := string(cameraData)
	for _, want := range []string{
		"function activeNetworkCameraImage()",
		"function activeNetworkCameraVideo()",
		"function startWebRTCPreview(",
		"function startMJPEGPreviewFallback(",
		"function stopNetworkPreview()",
		"new RTCPeerConnection()",
		"addTransceiver('video', {direction: 'recvonly'})",
		"/api/cameras/${activeCamera.id}/webrtc",
		"/api/cameras/${activeCamera.id}/stream",
		"peer.setRemoteDescription(answer)",
		"WebRTC preview unavailable; using MJPEG fallback",
		"function updateCameraRealtimeStatus()",
		"getVideoPlaybackQuality",
		"peer.getStats()",
		"packetsReceived",
		"packetsLost",
		"framesPerSecond",
		"recordRecognitionRealtimeSample",
		"cameraRecognitionLoadProfile",
		"updateCameraRecognitionLoadLevel",
		"AI保护",
		"AI降载",
		"minGapMS: 500",
		"minGapMS: 250",
		"minGapMS: 100",
		"friendlyCameraRealtimeReason",
		"未找到 ffmpeg.exe；请使用 facesign-windows-amd64-full / lite 完整解压运行",
		"摄像头 RTSP Digest 使用 SHA256",
		"RTSP 认证失败（401）",
		"检测到 H.265/HEVC；浏览器支持时优先 H.265 原码直通，不支持或直通失败时自动转为 H.264",
		"negotiatedMode = String(answer.mode || negotiatedMode)",
		"WebRTC 自动协商",
		"force_h264: forceH264",
		"H.265原码直连",
		"WebRTC ICE 协商失败或超时",
		"WebRTC 已连接，但没有收到可播放的视频帧",
	} {
		if !strings.Contains(cameraScript, want) {
			t.Fatalf("network WebRTC preview missing %q", want)
		}
	}
	if (strings.Contains(cameraScript, "if (lower.includes('ffmpeg'))")) {
		t.Fatal("generic FFmpeg substring must not hide the real RTSP failure reason")
	}
	for _, obsolete := range []string{
		"runNetworkPreviewLoop",
		"networkPreviewTimer",
		"networkPreviewObjectURL",
		"networkPreviewBusy",
	} {
		if strings.Contains(cameraScript, obsolete) {
			t.Fatalf("obsolete network preview polling remains: %q", obsolete)
		}
	}

	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{
		`id="cameraNetworkWebRTC"`,
		`id="enrollCameraNetworkWebRTC"`,
		`data-camera-realtime-status`,
		`data-camera-stat="mode"`,
		`data-camera-stat="video"`,
		`data-camera-stat="drop"`,
		`data-camera-stat="network"`,
		`data-camera-stat="recognition"`,
		`data-camera-stat="reason"`,
		"WebRTC/H.264/H.265 原码实时预览",
		"浏览器硬件解码",
		"H.265 浏览器不支持或原码直通失败时自动转为 H.264",
		"再回退 MJPEG",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("network WebRTC preview UI missing %q", want)
		}
	}

	recognitionData, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	recognitionScript := string(recognitionData)
	for _, want := range []string{
		"/api/cameras/${activeCamera.id}/recognize",
		"api('/api/recognize'",
		"function recognitionFrameIntervalMS()",
		"Math.min(Number(activeCamera.fps || 5), 5)",
		"loadProfile.maxFPS",
		"X-FaceSign-AI-Load",
		"r?.skipped && r?.busy",
		"setTimeout(runAutoRecognitionLoop, recognitionFrameIntervalMS())",
		"recordRecognitionRealtimeSample(durationMS)",
	} {
		if !strings.Contains(recognitionScript, want) {
			t.Fatalf("network direct recognition flow missing %q", want)
		}
	}
}

func TestBrowserCameraOpenRecoversWithoutEnablingAudio(t *testing.T) {
	cameraData, err := assets.ReadFile("assets/js/camera.js")
	if err != nil { t.Fatal(err) }
	script := string(cameraData)
	for _, want := range []string{
		"function browserCameraOpenErrorIsRetryable(",
		"function openBrowserCameraStream(",
		"stopCameraAudio(true)",
		"attempts.push({video: true, audio: false})",
		"'NotReadableError'",
		"'AbortError'",
		"message.includes('requested device not found')",
		"await new Promise(resolve => setTimeout(resolve, 120))",
		"const opened = await openBrowserCameraStream(activeCamera)",
		"return {video, audio: false}",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("browser camera recovery missing %q", want)
		}
	}
}

func TestCameraAudioIsOptInAndDoesNotReplaceVideoPreview(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil { t.Fatal(err) }
	html := string(htmlData)
	for _, want := range []string{"data-camera-audio-toggle", "data-camera-volume", "value=\"60\"", "id=\"cameraAudioPlayer\"", "<video id=\"camera\" autoplay playsinline muted>", "<video id=\"cameraNetworkWebRTC\" class=\"network-camera-view hidden\" autoplay playsinline muted>"} {
		if !strings.Contains(html, want) { t.Fatalf("camera audio opt-in UI missing %q", want) }
	}

	cameraData, err := assets.ReadFile("assets/js/camera.js")
	if err != nil { t.Fatal(err) }
	script := string(cameraData)
	for _, want := range []string{"let cameraAudioEnabled = false", "let cameraAudioVolume = 0.6", "function cameraAudioSupported()", "addTransceiver('audio', {direction: 'recvonly'})", "/api/cameras/${activeCamera.id}/audio-webrtc", "function stopCameraAudio(resetEnabled = true)", "stopCameraAudio(true)", "function startWebRTCPreview(", "function startMJPEGPreviewFallback(",
		"function findCurrentCameraMicrophone()",
		"device.groupId === refreshed.groupId",
		"activeCamera?.kind === 'browser'",
		"浏览器仍无法可靠关联这只摄像头自己的麦克风",
		"cameraMicrophoneLabelScore",
		"function cameraAudioDeviceErrorIsRetryable(",
		"function openEnumeratedCameraMicrophone(",
		"audio: {deviceId: {ideal: requestedID}}",
		"message.includes('requested device not found')",
		"audio: true",
		"function unlockMicrophoneDeviceMetadata()"} {
		if !strings.Contains(script, want) { t.Fatalf("camera audio opt-in logic missing %q", want) }
	}

	cssData, err := assets.ReadFile("assets/style.css")
	if err != nil { t.Fatal(err) }
	styles := string(cssData)
	for _, want := range []string{".camera-audio-controls", ".camera-volume-control"} {
		if !strings.Contains(styles, want) { t.Fatalf("camera audio control style missing %q", want) }
	}
}
func TestRecognitionResultShowsVerifiedAndUnregisteredCounts(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{
		`id="recognitionVerifiedCount"`,
		`id="recognitionUnregisteredCount"`,
		`id="recognitionStatsVerifiedSetting"`,
		`id="recognitionStatsUnregisteredSetting"`,
		`id="clearRecognitionStats"`,
		"已验证",
		"未录入",
		"识别累计统计",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("recognition count UI missing %q", want)
		}
	}

	jsData, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(jsData)
	for _, want := range []string{
		"function renderRecognitionStats(stats = {})",
		"function updateRecognitionCounts(r = {})",
		"function loadRecognitionStats()",
		"/api/recognition-stats",
		"r.verified_total ?? 0",
		"r.unregistered_total ?? 0",
		"updateRecognitionCounts(r)",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("recognition count logic missing %q", want)
		}
	}

	settingsData, err := assets.ReadFile("assets/js/settings.js")
	if err != nil {
		t.Fatal(err)
	}
	settingsScript := string(settingsData)
	for _, want := range []string{
		"clearRecognitionStats",
		"method: 'DELETE'",
		"renderRecognitionStats(stats)",
		"识别累计统计已清零",
	} {
		if !strings.Contains(settingsScript, want) {
			t.Fatalf("recognition stats reset UI missing %q", want)
		}
	}

	bootData, err := assets.ReadFile("assets/js/boot.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bootData), "loadRecognitionStats().catch(() => {})") {
		t.Fatal("boot must load persistent recognition stats")
	}

	cssData, err := assets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(cssData)
	for _, want := range []string{
		".recognition-counts",
		".recognition-count.verified",
		".recognition-count.unregistered",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("recognition count style missing %q", want)
		}
	}
}

func TestCameraFullscreenAndRealtimeStatusSwitch(t *testing.T) {
	cameraData, err := assets.ReadFile("assets/js/camera.js")
	if err != nil {
		t.Fatal(err)
	}
	cameraScript := string(cameraData)
	for _, want := range []string{
		"function setCameraRealtimeStatusEnabled(enabled)",
		"cameraRealtimeStatusEnabled = Boolean(enabled)",
		"function setCameraRealtimeStatusFields(fields = {})",
		"cameraRealtimeStatusFields[name] === false",
		"function toggleCameraFullscreen(event)",
		"container.requestFullscreen()",
		"document.exitFullscreen()",
		"media.addEventListener('dblclick', toggleCameraFullscreen)",
		"#cameraNetworkWebRTC",
		"#enrollCameraNetworkWebRTC",
	} {
		if !strings.Contains(cameraScript, want) {
			t.Fatalf("camera fullscreen/status switch logic missing %q", want)
		}
	}

	cssData, err := assets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(cssData)
	for _, want := range []string{
		"[data-camera-fullscreen]:fullscreen",
		".realtime-status-options",
		"cursor:zoom-in",
		"cursor:zoom-out",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("camera fullscreen style missing %q", want)
		}
	}
}

func TestCameraRealtimeStatusOverlayStyles(t *testing.T) {
	cssData, err := assets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(cssData)
	for _, want := range []string{
		".camera-realtime-status",
		".camera-stat",
		".camera-stat.good",
		".camera-stat.warn",
		".camera-stat.bad",
		".camera-stat.reason",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("camera realtime status style missing %q", want)
		}
	}
}

func TestCameraFrameDimensionsHandlesClosedCamera(t *testing.T) {
	cameraData, err := assets.ReadFile("assets/js/camera.js")
	if err != nil {
		t.Fatal(err)
	}
	cameraScript := string(cameraData)
	start := strings.Index(cameraScript, "function cameraFrameDimensions")
	end := strings.Index(cameraScript, "async function capture")
	if start < 0 || end <= start {
		t.Fatal("cameraFrameDimensions function not found")
	}
	frameDimensions := cameraScript[start:end]
	if !strings.Contains(frameDimensions, "if (activeCamera && activeCamera.kind !== 'browser')") {
		t.Fatal("cameraFrameDimensions must guard activeCamera before reading server-camera dimensions")
	}
	if strings.Contains(frameDimensions, "activeCamera?.kind !== 'browser'") {
		t.Fatal("null camera still enters the server-camera dimension branch")
	}
}

func TestNetworkCameraPresetSimpleConfiguration(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{
		`id="cameraPreset"`,
		`id="cameraIP"`,
		"只填写 IP 地址",
		"海康 Hikvision",
		"大华 Dahua",
		"宇视 Uniview",
		"VIVOTEK / 晶睿",
		"AXIS",
		"其他品牌 / 自定义（高级）",
		`id="cameraAdvancedToggle"`,
		"data-camera-advanced",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("simple network camera setup UI missing %q", want)
		}
	}

	jsData, err := assets.ReadFile("assets/js/cameras.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(jsData)
	for _, want := range []string{
		"const CAMERA_PRESETS",
		"normalizeCameraIP",
		"cameraPresetFromCamera",
		"cameraIPFromCamera",
		"cameraNetworkDisplay",
		"$$('[data-camera-local]').forEach",
		"$$('[data-camera-network]').forEach",
		"$$('[data-camera-agent]').forEach",
		"$$('[data-camera-advanced]').forEach",
		"/Streaming/channels/101",
		"/ISAPI/Streaming/channels/1/picture",
		"/cam/realmonitor?channel=1&subtype=0",
		"/cgi-bin/snapshot.cgi?channel=1",
		"/media/video1",
		"/LAPI/V1.0/Channels/1/Media/Video/Streams/0/Snapshot",
		"/live.sdp",
		"/cgi-bin/viewer/video.jpg?streamid=0",
		"/axis-media/media.amp",
		"/axis-cgi/jpg/image.cgi?camera=1",
		"applyCameraPreset({requireIP: true})",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("network camera preset logic missing %q", want)
		}
	}
	if !strings.Contains(script, "不要带 http://、端口或路径") {
		t.Fatal("IP-only validation guidance missing")
	}
}


func TestNetworkCameraUIExplainsContinuousStreamPrimaryAndSnapshotFallback(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{
		"RTSP 连续流 + HTTP 抓图回退（推荐）",
		"MJPEG 连续流（主通道）",
		"HTTP/HTTPS 单帧抓图（兼容模式）",
		"WebRTC/H.264/H.265 原码实时预览",
		"浏览器硬件解码",
		"H.265 浏览器不支持或原码直通失败时自动转为 H.264",
		"人脸识别仍建议 3–5 FPS",
		"HTTP Snapshot 仅作最终兼容回退",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("continuous camera UI missing %q", want)
		}
	}

	jsData, err := assets.ReadFile("assets/js/cameras.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(jsData)
	for _, want := range []string{
		"result.fallback_used",
		"result.primary_mode === 'rtsp'",
		"连续流连接成功",
		"连接成功（抓图回退）",
		"当前通道：",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("continuous camera diagnostics UI missing %q", want)
		}
	}
}


func TestRecognitionOverlayScalesAIBoxesToPreviewResolution(t *testing.T) {
	data, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"r.frame_width",
		"r.frame_height",
		"const scaleX = overlay.width / sourceW",
		"const scaleY = overlay.height / sourceH",
		"const b = scaledBox(p.box)",
		"const b = scaledBox(f.box)",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("101/102 overlay scaling missing %q", want)
		}
	}
}

func TestRecognitionOverlayHiddenWhenAutoRecognitionDisabled(t *testing.T) {
	data, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)

	drawStart := strings.Index(script, "function drawFaceOverlay(")
	if drawStart < 0 {
		t.Fatal("drawFaceOverlay function not found")
	}
	drawRemainder := script[drawStart:]
	drawEnd := strings.Index(drawRemainder, "\nasync function recognizeFrame")
	if drawEnd <= 0 {
		t.Fatal("drawFaceOverlay function end not found")
	}
	draw := drawRemainder[:drawEnd]
	clearIndex := strings.Index(draw, "ctx.clearRect(0, 0, overlay.width, overlay.height);")
	disabledIndex := strings.Index(draw, "if (!$('#autoScan')?.checked) return;")
	if clearIndex < 0 || disabledIndex <= clearIndex {
		t.Fatal("face overlay must be cleared before checking whether automatic recognition is enabled")
	}

	stopStart := strings.Index(script, "function stopAutoRecognition()")
	if stopStart < 0 {
		t.Fatal("stopAutoRecognition function not found")
	}
	stopRemainder := script[stopStart:]
	stopEnd := strings.Index(stopRemainder, "\nasync function setAutoRecognitionEnabled")
	if stopEnd <= 0 {
		t.Fatal("stopAutoRecognition function end not found")
	}
	stop := stopRemainder[:stopEnd]
	uncheckIndex := strings.Index(stop, "if (checkbox) checkbox.checked = false;")
	clearOverlayIndex := strings.Index(stop, "drawFaceOverlay([], []);")
	if uncheckIndex < 0 || clearOverlayIndex <= uncheckIndex {
		t.Fatal("stopping automatic recognition must immediately clear the face overlay")
	}
}


func TestAdaptiveRecognitionKeepsMonitoringWhenRealtimeOverlayHidden(t *testing.T) {
	data, err := assets.ReadFile("assets/js/camera.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	if strings.Contains(script, "if (!cameraRealtimeStatusEnabled || cameraRealtimeStatusBusy || !cameraOpen) return;") {
		t.Fatal("adaptive AI monitoring must not stop when realtime status display is hidden")
	}
	if !strings.Contains(script, "if (!cameraOpen || cameraRealtimeStatusTimer) return;") {
		t.Fatal("camera performance monitor must stay tied to camera activity, not overlay visibility")
	}
}

func TestHikvisionPresetDoesNotMutateCameraEncoding(t *testing.T) {
	data, err := assets.ReadFile("assets/js/cameras.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, forbidden := range []string{
		"data-camera-optimize-h264",
		"optimizeHikvisionCamera",
		"/optimize-h264",
	} {
		if strings.Contains(script, forbidden) {
			t.Fatalf("camera settings must not mutate Hikvision encoding parameters: found %q", forbidden)
		}
	}
}


func TestRecognitionCadenceProtectsPreviewWithoutAddingInferenceDelay(t *testing.T) {
	recognitionData, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil { t.Fatal(err) }
	recognitionScript := string(recognitionData)
	for _, want := range []string{
		"recognitionLastDurationMS",
		"targetIntervalMS - Math.min(recognitionLastDurationMS",
		"const minGapMS = Math.max(80",
		"recoverableMS",
	} {
		if !strings.Contains(recognitionScript, want) {
			t.Fatalf("recognition cadence optimization missing %q", want)
		}
	}

	cameraData, err := assets.ReadFile("assets/js/camera.js")
	if err != nil { t.Fatal(err) }
	cameraScript := string(cameraData)
	for _, want := range []string{
		"fps >= 22",
		"dropPct <= 1",
		"healthyVideo ? 2 : 4",
	} {
		if !strings.Contains(cameraScript, want) {
			t.Fatalf("healthy preview recovery missing %q", want)
		}
	}
}


func TestBrowserAndHostUSBCamerasCanBothBeConfigured(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil { t.Fatal(err) }
	html := string(htmlData)
	for _, want := range []string{
		`<option value="browser">当前访问设备摄像头（含本机 USB）</option>`,
		`id="cameraBrowserFacing"`,
		`id="refreshBrowserCameras"`,
		"前置摄像头优先",
		"后置摄像头优先",
		"检测当前电脑摄像头 / USB",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("browser camera option missing %q", want)
		}
	}

	cameraData, err := assets.ReadFile("assets/js/camera.js")
	if err != nil { t.Fatal(err) }
	cameraScript := string(cameraData)
	for _, want := range []string{"camera.kind === 'browser'", "video.facingMode = {ideal: device}", "video.deviceId = {exact: device}", "navigator.mediaDevices.getUserMedia"} {
		if !strings.Contains(cameraScript, want) {
			t.Fatalf("browser camera runtime missing %q", want)
		}
	}

	settingsData, err := assets.ReadFile("assets/js/cameras.js")
	if err != nil { t.Fatal(err) }
	settingsScript := string(settingsData)
	for _, want := range []string{
		"kind === 'browser'",
		"cameraBrowserFacing",
		"当前访问设备摄像头测试成功",
		"navigator.mediaDevices.enumerateDevices()",
		"device.kind === 'videoinput'",
		"refreshBrowserCameraDevices",
		"openBrowserCameraTestStream",
	} {
		if !strings.Contains(settingsScript, want) {
			t.Fatalf("browser camera settings missing %q", want)
		}
	}
}

func TestHostUSBCameraAndMobileCardLayoutAreEmbedded(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil { t.Fatal(err) }
	html := string(htmlData)
	for _, want := range []string{
		"FaceSign主机 / USB摄像头（服务端电脑）",
		"运行 FaceSign 服务那台电脑的摄像头",
		"检测FaceSign主机USB",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("host USB camera UI missing %q", want)
		}
	}

	cameraData, err := assets.ReadFile("assets/js/camera.js")
	if err != nil { t.Fatal(err) }
	cameraScript := string(cameraData)
	if !strings.Contains(cameraScript, "kind: 'browser'") {
		t.Fatal("browser camera must remain only as the explicit no-config fallback")
	}
	if !strings.Contains(cameraScript, "主机USB") {
		t.Fatal("host USB preview mode is missing")
	}

	cameraSettingsData, err := assets.ReadFile("assets/js/cameras.js")
	if err != nil { t.Fatal(err) }
	cameraSettings := string(cameraSettingsData)
	for _, want := range []string{
		"/api/host-camera-devices",
		"protocol: kind === 'local' ? 'usb'",
		"async function refreshLocalCameraDevices",
		"async function refreshBrowserCameraDevices",
	} {
		if !strings.Contains(cameraSettings, want) {
			t.Fatalf("camera settings missing %q", want)
		}
	}

	cssData, err := assets.ReadFile("assets/style.css")
	if err != nil { t.Fatal(err) }
	css := string(cssData)
	for _, want := range []string{
		"grid-template-columns:repeat(7,minmax(0,1fr))",
		"content:attr(data-label)",
		"position:fixed",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("mobile responsive CSS missing %q", want)
		}
	}
}

func TestResponsiveLayoutCoversDesktopTabletAndPhone(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(htmlData), `name="viewport" content="width=device-width,initial-scale=1"`) {
		t.Fatal("responsive viewport metadata is missing")
	}

	cssData, err := assets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(cssData)
	for _, want := range []string{
		"width:min(1920px,calc(100% - 230px))",
		"padding:clamp(18px,2vw,32px)",
		"@media(max-width:1024px)",
		"table,tbody,tr,td{display:block;width:100%}",
		"content:attr(data-label)",
		"@media(max-width:640px)",
		".nav[data-page=\"checkin\"]:after{content:\"签到\"}",
		"grid-template-columns:repeat(7,minmax(0,1fr))",
		"bottom:0;",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("responsive layout CSS missing %q", want)
		}
	}

	coreData, err := assets.ReadFile("assets/js/core.js")
	if err != nil {
		t.Fatal(err)
	}
	core := string(coreData)
	for _, want := range []string{
		"function decorateResponsiveTables",
		"new MutationObserver",
		"cell.dataset.label = labels[index] || ''",
	} {
		if !strings.Contains(core, want) {
			t.Fatalf("responsive table card labels missing %q", want)
		}
	}
}


func TestClosingCameraReleasesServerCapture(t *testing.T) {
	cameraData, err := assets.ReadFile("assets/js/camera.js")
	if err != nil { t.Fatal(err) }
	cameraScript := string(cameraData)
	for _, want := range []string{
		"async function releaseServerCameraCapture(camera)",
		"/api/cameras/",
		"/release",
		"async function stopCamera()",
		"if (cameraOpen) await stopCamera()",
		"摄像头已关闭并释放设备",
		"releaseResult?.shared",
		"当前窗口已关闭，摄像头仍供其他浏览器使用",
	} {
		if !strings.Contains(cameraScript, want) {
			t.Fatalf("camera hard-release flow missing %q", want)
		}
	}

	settingsData, err := assets.ReadFile("assets/js/cameras.js")
	if err != nil { t.Fatal(err) }
	settingsScript := string(settingsData)
	for _, want := range []string{
		"if (cameraOpen) await stopCamera()",
		"if (activeCamera?.id === id && cameraOpen) await stopCamera()",
		"/release",
		"release tested host USB camera failed",
	} {
		if !strings.Contains(settingsScript, want) {
			t.Fatalf("camera settings release flow missing %q", want)
		}
	}
}


func TestAuthenticationAndUserManagementUI(t *testing.T) {
	index, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`id="authScreen"`,
		`class="auth-brand"`,
		`class="auth-brand-mark"`,
		`id="authLoginTitle"`,
		`id="authLoginForm"`,
		`id="authSetupTitle"`,
		`id="authSetupForm"`,
		`class="auth-security-note"`,
		`class="primary auth-submit"`,
		`role="alert"`,
		`data-page="users"`,
		`id="userCreateForm"`,
		`id="studentEditForm"`,
		`id="changePasswordForm"`,
	} {
		if !strings.Contains(string(index), want) {
			t.Fatalf("authentication and user management UI missing %q", want)
		}
	}
	if strings.Contains(string(index), "请使用管理员或已创建的用户账号登录。远程访问必须使用 HTTPS 地址；在 FaceSign 主机本机可使用本地地址。") {
		t.Fatal("login screen should not display the long network-access notice")
	}
	if !strings.Contains(string(index), "可在本机或其他设备完成首次初始化；远程设备必须使用 HTTPS。首个管理员仅能创建一次") {
		t.Fatal("administrator setup must explain remote HTTPS initialization and one-time creation")
	}
	authScript, err := assets.ReadFile("assets/js/auth.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"initializeAuth()", "applyUserPermissions()", "handleAuthExpired()"} {
		if !strings.Contains(string(authScript), want) {
			t.Fatalf("auth frontend missing %q", want)
		}
	}
}

func TestStudentProfileEditorIncludesAllBasicFields(t *testing.T) {
	index, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`id="editStudentNo"`,
		`id="editStudentName"`,
		`id="editStudentClass"`,
	} {
		if !strings.Contains(string(index), want) {
			t.Fatalf("student profile editor missing %q", want)
		}
	}
}


func TestUserCloneUIProvidesSingleAndBatchGeneration(t *testing.T) {
	index, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`id="openUserCloneBatch"`,
		`id="userCloneModal"`,
		`id="userCloneSource"`,
		`id="userCloneMode"`,
		`id="userCloneUsername"`,
		`id="userClonePrefix"`,
		`id="userCloneCount"`,
		`id="userClonePassword"`,
		`id="userClonePasswordConfirm"`,
	} {
		if !strings.Contains(string(index), want) {
			t.Fatalf("user clone UI missing %q", want)
		}
	}

	scriptData, err := assets.ReadFile("assets/js/users.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(scriptData)
	for _, want := range []string{
		"data-user-clone",
		"openUserCloneModal",
		"buildUserCloneNames",
		"findUserCloneCollision",
		"/clone",
		"renderUserClonePermissionPreview",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("user clone frontend missing %q", want)
		}
	}
	for _, selector := range []string{"$$('[data-user-clone]').forEach", "$$('[data-user-save]').forEach"} {
		if !strings.Contains(script, selector) {
			t.Fatalf("user row actions must use querySelectorAll: %q", selector)
		}
	}
	for _, line := range strings.Split(script, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "$('[data-user-clone]').forEach") || strings.HasPrefix(line, "$('[data-user-save]').forEach") {
			t.Fatal("user row action handlers must not call forEach on a single querySelector result")
		}
	}

	cssData, err := assets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{".user-clone-modal", ".user-clone-batch-fields", ".user-clone-permission"} {
		if !strings.Contains(string(cssData), want) {
			t.Fatalf("user clone styles missing %q", want)
		}
	}
}


func TestRecognitionUIRetriesBusySharedCameraFrames(t *testing.T) {
	data, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"if (r?.skipped && r?.busy) return r;",
		"if (result.skipped && result.busy)",
		"const retryDelay = Math.max(100, recognitionFrameIntervalMS())",
		"continue;",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("shared camera busy retry missing %q", want)
		}
	}
}


func TestLowLightRecognitionFeatureRemovedFromSettingsUI(t *testing.T) {
	index, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{"lowLightRecognitionMode", "lowLightRecognitionModeState", "夜间低光识别模式", "启用夜间低光识别模式"} {
		if strings.Contains(string(index), removed) {
			t.Fatalf("removed low-light UI remains: %q", removed)
		}
	}
	script, err := assets.ReadFile("assets/js/settings.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{"lowLightRecognitionMode", "low_light_recognition_mode"} {
		if strings.Contains(string(script), removed) {
			t.Fatalf("removed low-light setting handler remains: %q", removed)
		}
	}
	recognition, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(recognition), "仅供诊断") || strings.Contains(string(recognition), "低光自动识别通过") {
		t.Fatal("recognition UI must show diagnostic-only image metrics, not low-light auto-pass")
	}
}

func TestRecognitionUIUsesServerLivenessTimeout(t *testing.T) {
	data, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"let maxDurationMs = 2100;",
		"Number(result.liveness_timeout_ms || 0) + 100",
		"performance.now() - startedAt < maxDurationMs",
		"performance.now() - startedAt + retryDelay >= maxDurationMs",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("recognition burst does not honor configured liveness timeout: %q", want)
		}
	}
}

func TestRecognitionUIHasNoManualAttendanceAction(t *testing.T) {
	data, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, missing := range []string{
		"manual_review_required",
		"data-manual-attendance",
		"/api/attendance/manual",
		"待人工核验",
		"现场核验并签到",
	} {
		if strings.Contains(script, missing) {
			t.Fatalf("manual operator action unexpectedly remains: %q", missing)
		}
	}
	for _, want := range []string{
		"疑似照片/屏幕，拒绝签到",
		"Number(r.face_quality_threshold || 0.45)",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("automatic recognition frontend missing %q", want)
		}
	}
	css, err := assets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(css), ".manual-review-button") {
		t.Fatal("unused manual review button styling remains")
	}
}

func TestDisableLivenessDetectionSettingUI(t *testing.T) {
	index, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`id="disableLivenessDetection"`,
		`id="disableLivenessDetectionState"`,
		"关闭活体检测",
		"照片 / 屏幕视频回放防伪",
		"基本画面质量要求",
		"明亮和暗光环境均由活体模型独立判定",
	} {
		if !strings.Contains(string(index), want) {
			t.Fatalf("disable-liveness setting UI missing %q", want)
		}
	}

	settingsData, err := assets.ReadFile("assets/js/settings.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"disable_liveness_detection",
		"disableLivenessDetection",
		"活体检测已关闭：匹配成功后直接签到",
		"重新完成连续帧活体验证",
	} {
		if !strings.Contains(string(settingsData), want) {
			t.Fatalf("disable-liveness setting handler missing %q", want)
		}
	}

	recognitionData, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(recognitionData), "f.liveness_status === '活体检测已关闭'") {
		t.Fatal("recognition UI does not show that liveness detection is disabled")
	}
}


func TestAdminControlsUseQuerySelectorAll(t *testing.T) {
	data, err := assets.ReadFile("assets/js/auth.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	if !strings.Contains(script, "$$('[data-admin-only]').forEach") {
		t.Fatal("administrator-only controls must use querySelectorAll before iterating")
	}
	for _, line := range strings.Split(script, "\n") {
		if strings.TrimSpace(line) == "$('[data-admin-only]').forEach(element => {" {
			t.Fatal("querySelector cannot be iterated with forEach")
		}
	}
}
func TestSystemMetricsAndAttendanceSnapshotUI(t *testing.T) {
	data, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, want := range []string{
		`id="systemCpuValue"`,
		`id="systemMemoryValue"`,
		`id="recognitionRateValue"`,
		`id="recognitionRateChart"`,
		`id="attendanceSnapshotCacheCount"`,
		`id="clearAttendanceSnapshotCache"`,
		`id="attendanceSnapshotModal"`,
		`<th>识别截图</th>`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("system metrics / attendance snapshot UI missing %s", want)
		}
	}
}

func TestAttendanceSnapshotUIOffersViewingToTheOwningAccount(t *testing.T) {
	data, err := assets.ReadFile("assets/js/attendance.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	if !strings.Contains(script, "data-view-attendance-snapshots") ||
		strings.Contains(script, "currentUser.is_admin") {
		t.Fatal("attendance snapshot action must be available to the owning account, not only administrators")
	}
}

func TestDailySnapshotTimelineAndFaceCompareUI(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil { t.Fatal(err) }
	html := string(htmlData)
	for _, want := range []string{
		`data-page="face-compare"`,
		`id="page-face-compare"`,
		`id="faceCompareFile"`,
		`id="faceCompareCamera"`,
		`id="faceCompareRun"`,
		`id="faceCompareThreshold"`,
		`id="attendanceSnapshotTimeline"`,
		`id="healthServiceStatus"`,
		`id="healthServiceDetails"`,
		`id="faceCompareMeta"`,
		`/js/face_compare.js`,
	} {
		if !strings.Contains(html, want) { t.Fatalf("daily snapshot / face comparison UI missing %s", want) }
	}
	jsData, err := assets.ReadFile("assets/js/face_compare.js")
	if err != nil { t.Fatal(err) }
	script := string(jsData)
	for _, want := range []string{
		"getUserMedia",
		"/api/face-compare",
		"renderFaceCompareResult",
		"faceCompareThreshold",
		"URL.createObjectURL",
	} {
		if !strings.Contains(script, want) { t.Fatalf("face comparison interaction missing %q", want) }
	}
}


func TestFaceCompareShowsOnlyBestMatchAndUsesFloatingCameraModal(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil { t.Fatal(err) }
	html := string(htmlData)
	for _, want := range []string{
		`id="faceCompareCameraModal"`,
		`class="face-compare-camera-modal hidden"`,
		`id="faceCompareCamera"`,
		`id="faceCompareCapture"`,
	} {
		if !strings.Contains(html, want) { t.Fatalf("floating camera modal missing %s", want) }
	}
	if strings.Contains(html, `id="faceCompareCandidates"`) {
		t.Fatal("face comparison page should not render a multi-person ranking list")
	}
	jsData, err := assets.ReadFile("assets/js/face_compare.js")
	if err != nil { t.Fatal(err) }
	script := string(jsData)
	if strings.Contains(script, "faceCompareCandidates") {
		t.Fatal("face comparison script should display only the highest-scoring person")
	}
	if !strings.Contains(script, "faceCompareCameraModal').classList.remove('hidden')") ||
		!strings.Contains(script, "faceCompareCameraModal').classList.add('hidden')") {
		t.Fatal("camera capture must open and close in a floating overlay")
	}
	cssData, err := assets.ReadFile("assets/style.css")
	if err != nil { t.Fatal(err) }
	css := string(cssData)
	for _, want := range []string{".face-compare-camera-modal{position:fixed", "z-index:1200"} {
		if !strings.Contains(css, want) { t.Fatalf("floating camera overlay style missing %q", want) }
	}
}

func TestBrowserCameraCanSelectClientUSBDevice(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{"id=\"cameraBrowserFacing\"", "id=\"refreshBrowserCameras\"", "当前访问设备摄像头", "USB 摄像头"} {
		if !strings.Contains(html, want) {
			t.Fatalf("browser USB camera UI missing %q", want)
		}
	}

	cameraData, err := assets.ReadFile("assets/js/cameras.js")
	if err != nil {
		t.Fatal(err)
	}
	cameraScript := string(cameraData)
	for _, want := range []string{"navigator.mediaDevices.enumerateDevices()", "device.kind === 'videoinput'", "refreshBrowserCameraDevices", "openBrowserCameraTestStream", "cameraBrowserFacing"} {
		if !strings.Contains(cameraScript, want) {
			t.Fatalf("browser USB camera selection flow missing %q", want)
		}
	}

	captureData, err := assets.ReadFile("assets/js/camera.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(captureData), "video.deviceId = {exact: device}") {
		t.Fatal("browser capture must open the explicitly selected USB camera device")
	}
}

func TestFaceSamplesUseDirectAngleButtonsAndAppendOnlyCapture(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	if !strings.Contains(html, "id=\"sampleAngle\" type=\"hidden\"") {
		t.Fatal("selected angle must be passed as a hidden capture label")
	}
	if strings.Contains(html, "<select id=\"sampleAngle\"") {
		t.Fatal("multi-angle capture must not use a mutable angle dropdown")
	}

	studentsData, err := assets.ReadFile("assets/js/students.js")
	if err != nil {
		t.Fatal(err)
	}
	studentsScript := string(studentsData)
	for _, want := range []string{"data-sample-angle", "startSupplementAngle", "追加样本", "不会覆盖已有样本"} {
		if !strings.Contains(studentsScript, want) {
			t.Fatalf("direct angle capture flow missing %q", want)
		}
	}

	enrollmentData, err := assets.ReadFile("assets/js/enrollment.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(enrollmentData), "fd.append('label', $('#sampleAngle').value)") || !strings.Contains(string(enrollmentData), "/faces") {
		t.Fatal("selected angle must be submitted as a new face sample record")
	}
}


func TestAppConfirmationDialogReplacesNativeBrowserDialogs(t *testing.T) {
	indexData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(indexData)
	for _, want := range []string{
		`id="appConfirmModal"`,
		`id="appConfirmTitle"`,
		`id="appConfirmMessage"`,
		`id="appConfirmCancel"`,
		`id="appConfirmAccept"`,
		`id="appConfirmClose"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("custom confirmation dialog missing %s", want)
		}
	}
	coreData, err := assets.ReadFile("assets/js/core.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(coreData), "function showConfirmDialog(message, options = {})") {
		t.Fatal("shared custom confirmation helper is missing")
	}
	modules := []string{
		"assets/js/cameras.js",
		"assets/js/classes.js",
		"assets/js/debug.js",
		"assets/js/seat_editor.js",
		"assets/js/settings.js",
		"assets/js/students.js",
		"assets/js/users.js",
	}
	for _, path := range modules {
		data, err := assets.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		script := string(data)
		for _, nativeDialog := range []string{"confirm(", "alert(", "prompt("} {
			if strings.Contains(script, nativeDialog) {
				t.Fatalf("%s still uses native browser dialog %q", path, nativeDialog)
			}
		}
	}
}

func TestFirstEnrollmentOffersImmediateMultiAngleCapture(t *testing.T) {
	indexData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(indexData)
	for _, want := range []string{
		`id="enrollmentAngleModal"`,
		`data-enrollment-angle="左侧"`,
		`data-enrollment-angle="右侧"`,
		`data-enrollment-angle="轻微抬头"`,
		`data-enrollment-angle="轻微低头"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("enrollment angle chooser missing %s", want)
		}
	}
	data, err := assets.ReadFile("assets/js/enrollment.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"function chooseEnrollmentAngle(studentName)",
		"showConfirmDialog(",
		"await openSamplesPanel(studentID, {scroll: false})",
		"await startSupplementAngle(angle)",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("first enrollment angle prompt flow missing %q", want)
		}
	}
}


func TestFactoryResetUIIsAdminOnlyAndRequiresExplicitConfirmation(t *testing.T) {
	indexData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(indexData)
	for _, want := range []string{
		`data-admin-only`,
		`id="openFactoryReset"`,
		`id="factoryResetModal"`,
		`id="factoryResetPassword"`,
		`id="factoryResetPhrase"`,
		`id="confirmFactoryReset"`,
		"清空本系统保存的学校业务数据和全部账号",
		"所有已授权管理员均可执行",
		"模型文件",
		"HTTPS 证书",
		`/js/factory_reset.js`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("factory reset UI missing %q", want)
		}
	}

	authData, err := assets.ReadFile("assets/js/auth.js")
	if err != nil {
		t.Fatal(err)
	}
	authScript := string(authData)
	if !strings.Contains(authScript, `$('[data-admin-only]')`) {
		t.Fatal("factory reset controls must use the administrator-only UI permission")
	}
	if strings.Contains(html, `data-primary-admin-only`) {
		t.Fatal("factory reset must not be restricted to the primary administrator")
	}

	resetData, err := assets.ReadFile("assets/js/factory_reset.js")
	if err != nil {
		t.Fatal(err)
	}
	resetScript := string(resetData)
	for _, want := range []string{
		"currentUser.is_admin",
		"只有管理员可以恢复出厂设置",
		"恢复出厂设置",
		"api('/api/factory-reset'",
		"window.location.reload()",
	} {
		if !strings.Contains(resetScript, want) {
			t.Fatalf("factory reset confirmation flow missing %q", want)
		}
	}
	if strings.Contains(resetScript, "currentUser.is_primary_admin") {
		t.Fatal("factory reset client guard must allow every administrator")
	}
}


func TestFaceCompareUsesConfiguredDefaultCamera(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{
		`id="faceCompareCameraSource"`,
		`class="muted compact face-compare-camera-source"`,
		`id="faceCompareCameraImage"`,
		`摄像头将与设置中的默认设备保持一致`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("face comparison configured camera UI missing %q", want)
		}
	}

	cameraScriptData, err := assets.ReadFile("assets/js/camera.js")
	if err != nil {
		t.Fatal(err)
	}
	cameraScript := string(cameraScriptData)
	if !strings.Contains(cameraScript, "async function preferredCamera()") ||
		!strings.Contains(cameraScript, "function localVideoConstraints(camera)") {
		t.Fatal("face comparison must share the main camera preference and constraint helpers")
	}

	compareScriptData, err := assets.ReadFile("assets/js/face_compare.js")
	if err != nil {
		t.Fatal(err)
	}
	compareScript := string(compareScriptData)
	for _, want := range []string{
		"await preferredCamera()",
		"localVideoConstraints(camera)",
		"/api/cameras/' + cameraID + '/stream",
		"fetchCameraFrameBlob(camera.id)",
		"camera.device_id",
	} {
		if !strings.Contains(compareScript, want) {
			t.Fatalf("face comparison does not use the configured camera correctly: missing %q", want)
		}
	}
	if strings.Contains(compareScript, "facingMode: 'user'") {
		t.Fatal("face comparison must not hardcode the front camera independently of settings")
	}

	cameraScriptIndex := strings.Index(html, `<script src="/js/camera.js"></script>`)
	compareScriptIndex := strings.Index(html, `<script src="/js/face_compare.js"></script>`)
	if cameraScriptIndex < 0 || compareScriptIndex < 0 || cameraScriptIndex >= compareScriptIndex {
		t.Fatal("shared camera helpers must load before the face comparison module")
	}
}


func TestCheckinHomeUsesResponsiveDashboardLayout(t *testing.T) {
	htmlData, err := assets.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlData)
	for _, want := range []string{
		`id="checkinTopbarContext"`,
		`id="checkinSeatClass"`,
		`id="checkinClock"`,
		`class="checkin-dashboard"`,
		`class="checkin-main-column"`,
		`checkin-right-card`,
		`id="checkinFaceCount"`,
		`id="checkinLivenessStatus"`,
		`id="checkinProgressBar"`,
		`id="checkinProgressFill"`,
		`id="checkinSignedCountValue"`,
		`id="checkinEmptySeatCount"`,
		`id="checkinSeatRuleSummary"`,
		`id="checkinOpenAttendance"`,
		`id="camera"`,
		`id="faceOverlay"`,
		`id="startCamera"`,
		`id="recognize"`,
		`id="autoScan"`,
		`id="recognitionInterval"`,
		`id="result"`,
		`id="checkinSeatBoard"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("check-in dashboard is missing %s", want)
		}
	}

	cssData, err := assets.ReadFile("assets/style.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(cssData)
	for _, want := range []string{
		".checkin-dashboard",
		".checkin-right-card .seat-row-cells",
		"--seat-columns",
		"@media(max-width:1180px)",
		"@media(max-width:640px)",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("responsive check-in dashboard style is missing %q", want)
		}
	}

	seatingData, err := assets.ReadFile("assets/js/seating.js")
	if err != nil {
		t.Fatal(err)
	}
	seatingScript := string(seatingData)
	for _, want := range []string{
		"renderCheckinAttendanceOverview",
		"checkinProgressFill",
		"checkinSeatRuleSummary",
		"data-seat-filter",
		"--seat-columns",
	} {
		if !strings.Contains(seatingScript, want) {
			t.Fatalf("check-in attendance overview is missing %q", want)
		}
	}

	recognitionData, err := assets.ReadFile("assets/js/recognition.js")
	if err != nil {
		t.Fatal(err)
	}
	recognitionScript := string(recognitionData)
	for _, want := range []string{
		"recognitionResultRow",
		"checkinFaceCount",
		"face-result-match",
		"face-result-state",
	} {
		if !strings.Contains(recognitionScript, want) {
			t.Fatalf("recognition list presentation is missing %q", want)
		}
	}

	navigationData, err := assets.ReadFile("assets/js/navigation.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(navigationData), "checkinTopbarContext") ||
		!strings.Contains(string(navigationData), "checkinOpenAttendance") {
		t.Fatal("check-in top bar context or attendance shortcut is not wired")
	}

	bootData, err := assets.ReadFile("assets/js/boot.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bootData), "updateCheckinClock") {
		t.Fatal("check-in clock is not updated")
	}

	settingsData, err := assets.ReadFile("assets/js/settings.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(settingsData), "checkinLivenessStatus") {
		t.Fatal("home-page liveness status does not follow the saved setting")
	}
}
