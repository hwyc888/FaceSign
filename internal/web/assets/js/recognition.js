let recognitionLastDurationMS = 0;
function renderRecognitionStats(stats = {}) {
  const verified = Math.max(0, Number(stats.verified ?? 0) || 0);
  const unregistered = Math.max(0, Number(stats.unregistered ?? 0) || 0);
  ['#recognitionVerifiedCount', '#recognitionStatsVerifiedSetting'].forEach(selector => {
    const el = $(selector);
    if (el) el.textContent = String(verified);
  });
  ['#recognitionUnregisteredCount', '#recognitionStatsUnregisteredSetting'].forEach(selector => {
    const el = $(selector);
    if (el) el.textContent = String(unregistered);
  });
}

function updateRecognitionCounts(r = {}) {
  if (r.verified_total == null && r.unregistered_total == null) return;
  renderRecognitionStats({
    verified: r.verified_total ?? 0,
    unregistered: r.unregistered_total ?? 0
  });
}

async function loadRecognitionStats() {
  const stats = await api('/api/recognition-stats');
  renderRecognitionStats(stats);
  return stats;
}

function recognitionResultRow(tone, initial, title, meta, similarity, status) {
  const score = similarity == null || !Number.isFinite(Number(similarity))
    ? ''
    : `<div class="face-result-match"><strong>${(Number(similarity) * 100).toFixed(1)}%</strong><small>匹配度</small></div>`;
  return `<div class="face-result ${tone} face-result-row" data-initial="${esc(initial || '人')}">
    <div class="face-result-copy">
      <div class="face-title">${title}</div>
      <div class="face-meta">${meta}</div>
    </div>
    ${score}
    <span class="face-result-state">${status}</span>
  </div>`;
}

function renderRecognition(r) {
  updateRecognitionCounts(r);
  const faces = Array.isArray(r.faces) ? r.faces : [];
  const persons = Array.isArray(r.persons) ? r.persons : [];
  const faceCount = $('#checkinFaceCount');
  if (faceCount) faceCount.textContent = `检测到 ${Number(r.detected_count ?? faces.length)} 张人脸`;
  const el = $('#result');
  el.className = 'result multi';

  if (!faces.length && !persons.length) {
    el.className = 'result empty';
    el.textContent = '未检测到人员或人脸';
    drawFaceOverlay([], [], r.frame_width, r.frame_height);
    return;
  }

  const summary = `活体检测 · 人体跟踪 ${r.tracked_person_count || persons.length} 人，检测人脸 ${r.detected_count || faces.length} 张，等待靠近/露脸/清晰 ${r.waiting_face_count || 0} 人，签到通过 ${r.verified_count || 0} 人，验证中 ${r.pending_count || 0} 人，需重新对准 ${r.timeout_count || 0} 人，疑似照片/屏幕 ${r.spoof_count || 0} 人，未录入 ${r.unregistered_count || 0} 人`;

  const faceHTML = faces.map((f, i) => {
    const quality = Number(f.quality_score || 0);
    const qualityHint = f.quality_hint ? ` · ${esc(f.quality_hint)}` : '';
    const qualityText = `人脸质量 ${(quality * 100).toFixed(0)}% · ${esc(f.quality_status || '等待清晰')}${qualityHint}`;
    const livenessModeText = f.liveness_mode === '模型直判' ? '自动判定' : esc(f.liveness_mode || '待评估');
    const livenessExposure = Number(f.liveness_exposure || 0) * 100;
    const livenessSharpness = Number(f.liveness_sharpness || 0) * 100;
    const livenessBrightness = Number(f.liveness_brightness || 0) * 100;
    const livenessQualityStatus = esc(f.liveness_quality_status || '画面指标仅供诊断');
    const frameScores = Array.isArray(f.liveness_scores)
      ? f.liveness_scores.map(score => (Number(score || 0) * 100).toFixed(1) + '%')
      : [];
    const livenessFrameText = frameScores.length ? `逐帧活体 ${frameScores.join(' / ')}` : '逐帧活体等待中';
    const livenessQualityText = `活体检测方式 ${livenessModeText} · 人脸区域亮度 ${livenessBrightness.toFixed(0)}% · 曝光 ${livenessExposure.toFixed(0)}% · 清晰度 ${livenessSharpness.toFixed(0)}% · ${livenessQualityStatus}`;
    if (f.recognized && f.student) {
      const attendanceMeta = f.attendance
        ? ` | 首次 ${esc(String(f.attendance.checked_at || '').slice(-8))} | 最近 ${esc(String(f.attendance.last_seen_at || f.attendance.checked_at || '').slice(-8))} | 今日 ${Number(f.attendance.recognition_count || 1)}次`
        : '';
      const livenessText = f.liveness_status === '活体检测已关闭'
        ? '活体检测已关闭'
        : `活体 ${(Number(f.liveness_score || 0) * 100).toFixed(1)}%`;
      const studentName = String(f.student.name || '已识别学生');
      const seatText = Number(f.student.seat_no || 0) > 0 ? ` | 座位 ${Number(f.student.seat_no)}号` : '';
      const meta = `${esc(f.student.student_no)} | ${esc(f.student.class_name || '-')}${seatText} | ${livenessText} | ${livenessFrameText} | ${qualityText} | ${livenessQualityText}${attendanceMeta}`;
      const status = f.first_checkin_today ? '正常签到' : '今日已签到';
      return recognitionResultRow('known', [...studentName][0], esc(studentName), meta, f.similarity, status);
    }
    if (f.matched && f.student && f.status === '疑似照片/屏幕') {
      const studentName = String(f.student.name || '疑似人员');
      const meta = `身份 ${(f.similarity * 100).toFixed(1)}% | 活体 ${(Number(f.liveness_score || 0) * 100).toFixed(1)}% | ${livenessFrameText} | ${qualityText} | ${livenessQualityText} | 不写入签到记录`;
      return recognitionResultRow('danger', [...studentName][0], esc(studentName) + ' · 疑似照片/屏幕，拒绝签到', meta, f.similarity, '拒绝签到');
    }
    if (f.matched && f.student && quality < Number(r.face_quality_threshold || 0.45)) {
      const studentName = String(f.student.name || '待确认学生');
      const meta = `已由人体 Track 保持身份 | ${qualityText} | ${livenessQualityText} | 最佳 ${(Number(f.best_quality || 0) * 100).toFixed(0)}%`;
      return recognitionResultRow('pending warning', [...studentName][0], esc(studentName) + ' · 等待更清晰人脸', meta, f.similarity, '画面待确认');
    }
    if (f.matched && f.student) {
      const timeoutClass = f.liveness_timed_out ? ' warning' : '';
      const studentName = String(f.student.name || '待验证学生');
      const status = String(f.status || '活体验证中');
      const meta = `身份 ${(f.similarity * 100).toFixed(1)}% | 活体 ${(Number(f.liveness_score || 0) * 100).toFixed(1)}% | ${livenessFrameText} | ${qualityText} | ${livenessQualityText} | 连续帧 ${f.liveness_frames || 0}/${f.required_frames || r.liveness_fast_frames || 3}`;
      return recognitionResultRow('pending' + timeoutClass, [...studentName][0], esc(studentName) + ' · ' + esc(status), meta, f.similarity, esc(status));
    }
    if (quality < Number(r.face_quality_threshold || 0.45)) {
      return `<div class="face-result pending warning">
        <div class="face-title">等待清晰人脸</div>
        <div class="face-meta">Track ${esc(f.track_id || '-')} | ${qualityText} | ${livenessQualityText} | 系统会继续跟踪并选择后续最佳帧</div>
      </div>`;
    }
    const meta = `人脸 ${i + 1} 未匹配到已录入学生 | ${qualityText} | ${livenessQualityText}`;
    return recognitionResultRow('unknown', '?', '未录入人员', meta, null, '未录入');
  }).join('');

  const waitingPersons = persons.filter(p => !p.face_visible);
  const waitingHTML = waitingPersons.slice(0, 4).map(p => {
    const waitingStatus = esc(p.status || '等待露脸');
    const waitingHint = p.status === '等待靠近'
      ? '已检测到人员；继续靠近后自动切换主码流头肩区域做人脸识别'
      : '已持续跟踪该人员；出现清晰正脸后自动选择最佳帧识别';
    const studentName = String(p.student?.name || '人员');
    const title = `${p.student ? esc(studentName) + ' · ' : ''}人体 Track ${esc(p.track_id || '-')} · ${waitingStatus}`;
    const meta = `${waitingHint}${p.student ? ` | 已缓存身份 ${(Number(p.similarity || 0) * 100).toFixed(1)}%` : ''}`;
    return recognitionResultRow('pending', [...studentName][0], title, meta, p.student ? p.similarity : null, waitingStatus);
  }).join('');

  el.innerHTML = `<div class="result-summary">${summary}</div>` + faceHTML + waitingHTML;
  drawFaceOverlay(faces, persons, r.frame_width, r.frame_height, Number(r.face_quality_threshold || 0.45));
}

function drawFaceOverlay(faces, persons = [], sourceWidth = 0, sourceHeight = 0, qualityThreshold = 0.45) {
  const overlay = $('#faceOverlay');
  if (!overlay) return;
  const dimensions = typeof cameraFrameDimensions === 'function'
    ? cameraFrameDimensions('#camera')
    : {width: 1280, height: 720};
  overlay.width = dimensions.width || 1280;
  overlay.height = dimensions.height || 720;
  const sourceW = Math.max(1, Number(sourceWidth || overlay.width));
  const sourceH = Math.max(1, Number(sourceHeight || overlay.height));
  const scaleX = overlay.width / sourceW;
  const scaleY = overlay.height / sourceH;
  const scaledBox = box => ({
    x: Number(box?.x || 0) * scaleX,
    y: Number(box?.y || 0) * scaleY,
    width: Number(box?.width || 0) * scaleX,
    height: Number(box?.height || 0) * scaleY
  });
  const ctx = overlay.getContext('2d');
  ctx.clearRect(0, 0, overlay.width, overlay.height);
  if (!$('#autoScan')?.checked) return;
  ctx.lineWidth = Math.max(2, overlay.width / 400);
  ctx.font = `${Math.max(18, Math.round(overlay.width / 55))}px Segoe UI, Arial`;

  persons.forEach(p => {
    const b = scaledBox(p.box);
    if (p.face_visible) return;
    ctx.save();
    ctx.strokeStyle = '#8b5cf6';
    ctx.fillStyle = '#8b5cf6';
    ctx.setLineDash([10, 8]);
    ctx.strokeRect(b.x || 0, b.y || 0, b.width || 0, b.height || 0);
    const waitStatus = p.status || '等待露脸';
    const label = p.student ? p.student.name + ' · ' + waitStatus : '人员 · ' + waitStatus;
    ctx.fillText(label, Math.max(0, b.x || 0), Math.max(24, b.y || 0) - 5);
    ctx.restore();
  });

  faces.forEach(f => {
    const b = scaledBox(f.box);
    let color = '#f59e0b';
    let label = '未录入';
    const quality = Math.round(Number(f.quality_score || 0) * 100);
    if (f.recognized && f.student) {
      color = '#22c55e';
      label = f.student.name + ' · 已签到';
    } else if (f.matched && f.status === '疑似照片/屏幕') {
      color = '#ef4444';
      label = (f.student ? f.student.name + ' · ' : '') + '疑似攻击';
    } else if (Number(f.quality_score || 0) < qualityThreshold) {
      color = '#f59e0b';
      label = (f.student ? f.student.name + ' · ' : '') + `等待清晰 ${quality}%`;
    } else if (f.matched && f.liveness_timed_out) {
      color = '#f59e0b';
      label = (f.student ? f.student.name + ' · ' : '') + '请重新对准';
    } else if (f.matched && f.student) {
      color = '#3b82f6';
      label = f.student.name + ' · 活体验证中';
    }
    ctx.strokeStyle = color;
    ctx.fillStyle = color;
    ctx.setLineDash([]);
    ctx.strokeRect(b.x || 0, b.y || 0, b.width || 0, b.height || 0);
    const x = Math.max(0, b.x || 0);
    const y = Math.max(24, b.y || 0);
    ctx.fillText(label, x, y - 5);
  });
}

async function recognizeFrame(options = {}) {
  if (recognizing) return null;
  recognizing = true;
  const performanceStartedAt = performance.now();
  let completedRecognition = false;
  try {
    let r;
    const loadProfile = typeof cameraRecognitionLoadProfile === 'function'
      ? cameraRecognitionLoadProfile()
      : {level: 'normal', maxFPS: 5, minGapMS: 100};
    if (activeCamera && activeCamera.kind !== 'browser') {
      r = await api(`/api/cameras/${activeCamera.id}/recognize`, {
        method: 'POST',
        headers: {
          'X-FaceSign-Session': recognitionSessionID,
          'X-FaceSign-AI-Load': loadProfile.level
        }
      });
    } else {
      const blob = await capture();
      const fd = new FormData();
      fd.append('file', blob, 'camera.jpg');
      r = await api('/api/recognize', {
        method: 'POST',
        headers: {
          'X-FaceSign-Session': recognitionSessionID,
          'X-FaceSign-AI-Load': loadProfile.level
        },
        body: fd
      });
    }
    if (r?.skipped && r?.busy) return r;
    completedRecognition = true;
    renderRecognition(r);
    const classChanged = typeof selectCheckinSeatClassFromRecognition === 'function'
      ? await selectCheckinSeatClassFromRecognition(r)
      : false;
    if ((r.verified_count || r.recognized_count || 0) > 0) {
      loadToday();
      if (!classChanged && typeof loadCheckinSeatBoard === 'function') loadCheckinSeatBoard();
    }
    return r;
  } catch (e) {
    drawFaceOverlay([], []);
    if (!autoTimer && !options.silent) toast(e.message);
    return null;
  } finally {
    const durationMS = performance.now() - performanceStartedAt;
    if (completedRecognition) {
      recognitionLastDurationMS = durationMS;
      if (typeof recordRecognitionRealtimeSample === 'function') {
        recordRecognitionRealtimeSample(durationMS);
      }
    }
    recognizing = false;
  }
}

function recognitionFrameIntervalMS() {
  const selection = $('#recognitionInterval')?.value || 'auto';
  const manualIntervalMS = ['100', '200', '300', '500', '1000'].includes(selection)
    ? Number(selection) : 0;
  if (manualIntervalMS) {
    const loadProfile = typeof cameraRecognitionLoadProfile === 'function'
      ? cameraRecognitionLoadProfile()
      : {level: 'normal', maxFPS: 5, minGapMS: 100};
    // Do not count repeated cached camera frames as independent PAD evidence.
    const captureFPS = activeCamera && activeCamera.kind !== 'browser'
      ? Math.max(1, Number(activeCamera.fps || 5)) : 0;
    const maxCaptureFPS = activeCamera?.kind === 'network' ? 12 : 30;
    const captureIntervalMS = captureFPS > 0
      ? Math.ceil(1000 / Math.min(captureFPS, maxCaptureFPS)) : 0;
    const protectionIntervalMS = loadProfile.level === 'normal'
      ? 0 : Math.ceil(1000 / Math.max(1, Number(loadProfile.maxFPS || 1)));
    const targetIntervalMS = Math.max(manualIntervalMS, captureIntervalMS, protectionIntervalMS);
    const minGapMS = loadProfile.level === 'normal'
      ? (activeCamera?.kind !== 'browser' ? 120 : 0)
      : Number(loadProfile.minGapMS || 100);
    return Math.max(minGapMS, targetIntervalMS - recognitionLastDurationMS);
  }
  if (activeCamera && activeCamera.kind !== 'browser') {
    const loadProfile = typeof cameraRecognitionLoadProfile === 'function'
      ? cameraRecognitionLoadProfile()
      : {level: 'normal', maxFPS: 5, minGapMS: 100};
    const configuredFPS = Math.max(1, Math.min(Number(activeCamera.fps || 5), 5));
    const fps = Math.max(1, Math.min(configuredFPS, Number(loadProfile.maxFPS || 5)));
    const targetIntervalMS = Math.max(200, Math.round(1000 / fps));
    const minGapMS = Math.max(80, Number(loadProfile.minGapMS || 100));
    const recoverableMS = Math.max(0, targetIntervalMS - minGapMS);
    return Math.max(
      minGapMS,
      Math.round(targetIntervalMS - Math.min(recognitionLastDurationMS, recoverableMS))
    );
  }
  return 120;
}

async function recognizeBurst() {
  if (manualRecognitionBurst) return;
  manualRecognitionBurst = true;
  const startedAt = performance.now();
  let maxFrames = 6;
  let maxDurationMs = 2100;
  let processedFrames = 0;
  try {
    while (processedFrames < maxFrames && performance.now() - startedAt < maxDurationMs) {
      const result = await recognizeFrame({silent: true});
      if (!result) break;
      if (result.skipped && result.busy) {
        const retryDelay = Math.max(100, recognitionFrameIntervalMS());
        if (performance.now() - startedAt + retryDelay >= maxDurationMs) break;
        await new Promise(resolve => setTimeout(resolve, retryDelay));
        continue;
      }
      processedFrames++;
      maxFrames = Math.max(3, Number(result.liveness_max_frames || maxFrames));
      maxDurationMs = Math.max(maxDurationMs, Number(result.liveness_timeout_ms || 0) + 100);
      const faces = Array.isArray(result.faces) ? result.faces : [];
      const qualityThreshold = Number(result.face_quality_threshold || 0.45);
      const terminalFaces = faces.length && faces.every(face =>
        face.recognized ||
        face.status === '疑似照片/屏幕' ||
        face.liveness_timed_out ||
        (!face.matched && Number(face.quality_score || 0) >= qualityThreshold)
      );
      const waitingPerson = Array.isArray(result.persons) && result.persons.some(person =>
        !person.face_visible || Number(person.face_quality || 0) < qualityThreshold
      );
      if (terminalFaces && !waitingPerson) {
        break;
      }
      if (processedFrames < maxFrames && performance.now() - startedAt < maxDurationMs - 120) {
        await new Promise(resolve => setTimeout(resolve, recognitionFrameIntervalMS()));
      }
    }
  } finally {
    manualRecognitionBurst = false;
  }
}

async function runAutoRecognitionLoop() {
  const checkinActive = $('#page-checkin')?.classList.contains('active');
  if (!$('#autoScan')?.checked || !cameraOpen || !checkinActive) {
    autoTimer = null;
    return;
  }
  const result = await recognizeFrame({silent: true});
  if ($('#autoScan')?.checked && cameraOpen && $('#page-checkin')?.classList.contains('active')) {
    if (result && !result.skipped) {
      autoTimer = setTimeout(runAutoRecognitionLoop, recognitionFrameIntervalMS());
    } else {
      // The camera has a server-side idle gate; skipped/busy replies need
      // backoff instead of a zero-delay loop that keeps returning the same UI.
      const retryMS = result?.busy ? 150 : 500;
      autoTimer = setTimeout(runAutoRecognitionLoop, Math.max(retryMS, recognitionFrameIntervalMS()));
    }
  } else {
    autoTimer = null;
  }
}

function stopAutoRecognition() {
  clearTimeout(autoTimer);
  autoTimer = null;
  const checkbox = $('#autoScan');
  if (checkbox) checkbox.checked = false;
  drawFaceOverlay([], []);
}

async function setAutoRecognitionEnabled(enabled) {
  stopAutoRecognition();
  if (!enabled) return;
  const checkbox = $('#autoScan');
  if (!checkbox) return;
  checkbox.checked = true;
  try {
    await startCamera();
    if (checkbox.checked && $('#page-checkin')?.classList.contains('active')) {
      autoTimer = setTimeout(runAutoRecognitionLoop, 0);
    }
  } catch (e) {
    checkbox.checked = false;
    throw e;
  }
}

const recognitionIntervalSelect = $('#recognitionInterval');
if (recognitionIntervalSelect) {
  const allowedIntervals = ['auto', '100', '200', '300', '500', '1000'];
  try {
    const saved = localStorage.getItem('facesign.recognitionIntervalMS');
    if (allowedIntervals.includes(saved)) recognitionIntervalSelect.value = saved;
  } catch {}
  recognitionIntervalSelect.addEventListener('change', () => {
    if (!allowedIntervals.includes(recognitionIntervalSelect.value)) recognitionIntervalSelect.value = 'auto';
    try {
      localStorage.setItem('facesign.recognitionIntervalMS', recognitionIntervalSelect.value);
    } catch {}
  });
}

$('#startCamera').addEventListener('click', toggleCamera);
$('#recognize').addEventListener('click', recognizeBurst);
$('#autoScan').addEventListener('change', async e => {
  try {
    await setAutoRecognitionEnabled(e.target.checked);
  } catch {
    // startCamera already shows the camera/HTTPS error.
  }
});
