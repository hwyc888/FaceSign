const REALTIME_STATUS_FIELDS = [
  ['realtimeStatusMode', 'realtime_status_mode', 'mode'],
  ['realtimeStatusVideo', 'realtime_status_video', 'video'],
  ['realtimeStatusDrop', 'realtime_status_drop', 'drop'],
  ['realtimeStatusNetwork', 'realtime_status_network', 'network'],
  ['realtimeStatusRecognition', 'realtime_status_recognition', 'recognition'],
  ['realtimeStatusReason', 'realtime_status_reason', 'reason']
];

let appSettingsCache = {
  auto_start_checkin: false,
  realtime_status_enabled: true,
  realtime_status_mode: true,
  realtime_status_video: true,
  realtime_status_drop: true,
  realtime_status_network: true,
  realtime_status_recognition: true,
  realtime_status_reason: true,
  disable_liveness_detection: false
};
let appSettingsLoaded = false;

function renderAppSettings() {
  const checkbox = $('#autoStartCheckin');
  const state = $('#autoStartCheckinState');
  const enabled = Boolean(appSettingsCache.auto_start_checkin);
  if (checkbox) checkbox.checked = enabled;
  if (state) state.textContent = enabled ? '已开启' : '已关闭';

  const realtimeCheckbox = $('#realtimeStatusEnabled');
  const realtimeState = $('#realtimeStatusEnabledState');
  const realtimeEnabled = appSettingsCache.realtime_status_enabled !== false;
  if (realtimeCheckbox) realtimeCheckbox.checked = realtimeEnabled;
  if (realtimeState) realtimeState.textContent = realtimeEnabled ? '已显示' : '已隐藏';

  const disableLivenessCheckbox = $('#disableLivenessDetection');
  const disableLivenessState = $('#disableLivenessDetectionState');
  const livenessDisabled = Boolean(appSettingsCache.disable_liveness_detection);
  if (disableLivenessCheckbox) disableLivenessCheckbox.checked = livenessDisabled;
  if (disableLivenessState) disableLivenessState.textContent = livenessDisabled ? '已关闭 · 全局生效' : '已启用';
  const checkinLivenessStatus = $('#checkinLivenessStatus');
  if (checkinLivenessStatus) {
    checkinLivenessStatus.textContent = livenessDisabled ? '活体检测已关闭' : '活体防伪保护开启';
    checkinLivenessStatus.classList.toggle('disabled', livenessDisabled);
    checkinLivenessStatus.setAttribute('aria-label', livenessDisabled ? '活体检测已关闭' : '活体防伪保护已开启');
  }

  const realtimeFields = {};
  REALTIME_STATUS_FIELDS.forEach(([id, key, field]) => {
    const visible = appSettingsCache[key] !== false;
    const fieldCheckbox = $('#' + id);
    if (fieldCheckbox) fieldCheckbox.checked = visible;
    realtimeFields[field] = visible;
  });

  if (typeof setCameraRealtimeStatusEnabled === 'function') {
    setCameraRealtimeStatusEnabled(realtimeEnabled);
  }
  if (typeof setCameraRealtimeStatusFields === 'function') {
    setCameraRealtimeStatusFields(realtimeFields);
  }
}

async function loadAppSettings(force = false) {
  if (appSettingsLoaded && !force) {
    renderAppSettings();
    return appSettingsCache;
  }
  appSettingsCache = await api('/api/settings');
  appSettingsLoaded = true;
  renderAppSettings();
  return appSettingsCache;
}

let checkinAutoStartPromise = null;

function enterCheckinPageAutoStart() {
  if (checkinAutoStartPromise) return checkinAutoStartPromise;

  const run = (async () => {
    try {
      // Refresh the saved value on every entry so another tab cannot leave this
      // page using a stale auto-start setting.
      await loadAppSettings(true);
      if (!$('#page-checkin')?.classList.contains('active') || $('#qrDesk')?.hidden === false || $('#appShell')?.classList.contains('hidden')) return;

      if (appSettingsCache.auto_start_checkin) {
        await setAutoRecognitionEnabled(true);
      }
    } catch (error) {
      console.warn('automatic check-in startup failed', error);
      if ($('#page-checkin')?.classList.contains('active')) {
        toast('自动启动签到失败：' + (error?.message || error));
      }
    }
  })();

  checkinAutoStartPromise = run.finally(() => {
    checkinAutoStartPromise = null;
  });
  return checkinAutoStartPromise;
}

$('#autoStartCheckin').addEventListener('change', async event => {
  const enabled = event.target.checked;
  event.target.disabled = true;
  try {
    appSettingsCache = await api('/api/settings', {
      method: 'PUT',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({auto_start_checkin: enabled})
    });
    appSettingsLoaded = true;
    renderAppSettings();
    toast(enabled ? '已开启：进入人脸签到时自动开始签到' : '已关闭：进入人脸签到时手动开始签到');
  } catch (e) {
    event.target.checked = !enabled;
    toast(e.message);
  } finally {
    event.target.disabled = false;
  }
});

$('#disableLivenessDetection').addEventListener('change', async event => {
  const disabled = event.target.checked;
  event.target.disabled = true;
  try {
    appSettingsCache = await api('/api/settings', {
      method: 'PUT',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({disable_liveness_detection: disabled})
    });
    appSettingsLoaded = true;
    renderAppSettings();
    toast(disabled
      ? '活体检测已关闭：匹配成功后直接签到，照片/屏幕防伪也会关闭'
      : '活体检测已恢复：照片/屏幕视频回放防伪重新启用，需重新完成连续帧活体验证');
  } catch (e) {
    event.target.checked = !disabled;
    toast(e.message);
  } finally {
    event.target.disabled = false;
  }
});

$('#realtimeStatusEnabled').addEventListener('change', async event => {
  const enabled = event.target.checked;
  event.target.disabled = true;
  try {
    appSettingsCache = await api('/api/settings', {
      method: 'PUT',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({realtime_status_enabled: enabled})
    });
    appSettingsLoaded = true;
    renderAppSettings();
    toast(enabled ? '已显示摄像头实时状态' : '已隐藏摄像头实时状态');
  } catch (e) {
    event.target.checked = !enabled;
    toast(e.message);
  } finally {
    event.target.disabled = false;
  }
});

REALTIME_STATUS_FIELDS.forEach(([id, key]) => {
  const checkbox = $('#' + id);
  if (!checkbox) return;
  checkbox.addEventListener('change', async event => {
    const enabled = event.target.checked;
    event.target.disabled = true;
    try {
      appSettingsCache = await api('/api/settings', {
        method: 'PUT',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({[key]: enabled})
      });
      appSettingsLoaded = true;
      renderAppSettings();
    } catch (e) {
      event.target.checked = !enabled;
      toast(e.message);
    } finally {
      event.target.disabled = false;
    }
  });
});

const clearRecognitionStatsButton = $('#clearRecognitionStats');
if (clearRecognitionStatsButton) {
  clearRecognitionStatsButton.addEventListener('click', async () => {
    if (!(await showConfirmDialog('确认清零“已验证”和“未录入”的累计统计吗？\n不会删除考勤记录、学生资料或人脸样本。', {title: '清零识别统计', confirmText: '清零', confirmClass: 'danger'}))) return;
    clearRecognitionStatsButton.disabled = true;
    try {
      const stats = await api('/api/recognition-stats', {method: 'DELETE'});
      if (typeof renderRecognitionStats === 'function') renderRecognitionStats(stats);
      toast('识别累计统计已清零');
    } catch (e) {
      toast(e.message);
    } finally {
      clearRecognitionStatsButton.disabled = false;
    }
  });
}


function formatSnapshotCacheBytes(value) {
  const bytes = Number(value) || 0;
  if (bytes >= 1024 ** 3) return (bytes / (1024 ** 3)).toFixed(2) + ' GB';
  if (bytes >= 1024 ** 2) return (bytes / (1024 ** 2)).toFixed(1) + ' MB';
  if (bytes >= 1024) return (bytes / 1024).toFixed(1) + ' KB';
  return bytes + ' B';
}

function renderAttendanceSnapshotCache(stats) {
  $('#attendanceSnapshotCacheCount').textContent = Number(stats.count || 0) + ' 张';
  $('#attendanceSnapshotCacheBytes').textContent = formatSnapshotCacheBytes(stats.bytes || 0);
  $('#attendanceSnapshotCacheState').textContent = Number(stats.count || 0) > 0 ? '已缓存' : '暂无截图';
}

async function loadAttendanceSnapshotCache() {
  if (typeof currentUser === 'undefined' || !currentUser || !currentUser.is_admin) return;
  try {
    renderAttendanceSnapshotCache(await api('/api/cache/attendance-snapshots'));
  } catch (error) {
    $('#attendanceSnapshotCacheState').textContent = '读取失败';
    toast(error.message);
  }
}

const clearAttendanceSnapshotCacheButton = $('#clearAttendanceSnapshotCache');
if (clearAttendanceSnapshotCacheButton) {
  clearAttendanceSnapshotCacheButton.addEventListener('click', async () => {
    const count = Number($('#attendanceSnapshotCacheCount').textContent.match(/\d+/)?.[0] || 0);
    if (!(await showConfirmDialog('确认清理全部识别现场截图吗？\n将删除 ' + count + ' 张照片，但不会删除考勤记录、学生资料或人脸样本。', {title: '清理识别截图', confirmText: '清理截图', confirmClass: 'danger'}))) return;
    clearAttendanceSnapshotCacheButton.disabled = true;
    try {
      const result = await api('/api/cache/attendance-snapshots', {method: 'DELETE'});
      renderAttendanceSnapshotCache({count: result.remaining_count || 0, bytes: 0});
      toast('已清理 ' + Number(result.deleted_count || 0) + ' 张识别截图');
    } catch (error) {
      toast(error.message);
      loadAttendanceSnapshotCache();
    } finally {
      clearAttendanceSnapshotCacheButton.disabled = false;
    }
  });
}

