let faceCompareBlob = null;
let faceComparePreviewURL = '';
let faceCompareStream = null;
let faceCompareCameraConfig = null;
let faceCompareCameraGeneration = 0;
let faceCompareCameraImageWaitCancel = null;

function setFaceComparePhoto(blob) {
  faceCompareBlob = blob || null;
  const preview = $('#faceComparePreview');
  const wrap = $('#faceComparePreviewWrap');
  if (faceComparePreviewURL) {
    URL.revokeObjectURL(faceComparePreviewURL);
    faceComparePreviewURL = '';
  }
  if (faceCompareBlob) {
    faceComparePreviewURL = URL.createObjectURL(faceCompareBlob);
    preview.src = faceComparePreviewURL;
    wrap.classList.remove('hidden');
  } else {
    preview.removeAttribute('src');
    wrap.classList.add('hidden');
  }
  $('#faceCompareRun').disabled = !faceCompareBlob;
  $('#faceCompareFile').value = '';
  $('#faceCompareResult').classList.add('hidden');
  $('#faceCompareEmpty').classList.remove('hidden');
}

function resetFaceComparePage() {
  stopFaceCompareCamera();
  $('#faceCompareCapture').disabled = true;
  $('#faceCompareCloseCamera').disabled = false;
  $('#faceCompareOpenCamera').disabled = false;
}

$('#faceCompareFile').addEventListener('change', event => {
  const file = event.target.files && event.target.files[0];
  if (!file) return;
  if (!['image/jpeg', 'image/png'].includes(file.type)) {
    toast('请选择 JPG 或 PNG 图片');
    event.target.value = '';
    return;
  }
  if (file.size > 8 * 1024 * 1024) {
    toast('图片不能超过 8 MB');
    event.target.value = '';
    return;
  }
  setFaceComparePhoto(file);
});

$('#faceCompareRemove').addEventListener('click', () => setFaceComparePhoto(null));

function waitForFaceCompareCameraImage(image, url) {
  return new Promise((resolve, reject) => {
    let settled = false;
    let cancel = null;
    const finish = error => {
      if (settled) return;
      settled = true;
      clearTimeout(timer);
      image.onload = null;
      image.onerror = null;
      if (faceCompareCameraImageWaitCancel === cancel) faceCompareCameraImageWaitCancel = null;
      if (error) reject(error);
      else resolve();
    };
    cancel = () => {
      const error = new Error('摄像头连接已取消');
      error.name = 'AbortError';
      finish(error);
    };
    faceCompareCameraImageWaitCancel = cancel;
    const timer = setTimeout(() => finish(new Error('等待设置中的摄像头画面超时，请检查摄像头连接状态')), 15000);
    image.onload = () => finish();
    image.onerror = () => finish(new Error('设置中的摄像头没有返回可用画面'));
    image.src = url;
  });
}
async function openFaceCompareCamera() {
  const generation = ++faceCompareCameraGeneration;
  const openButton = $('#faceCompareOpenCamera');
  openButton.disabled = true;
  $('#faceCompareCapture').disabled = true;
  $('#faceCompareCameraModal').classList.remove('hidden');

  try {
    // Use exactly the same saved default camera as check-in and enrollment.
    const camera = await preferredCamera();
    if (generation !== faceCompareCameraGeneration) return;
    faceCompareCameraConfig = camera;
    const source = $('#faceCompareCameraSource');
    const video = $('#faceCompareCamera');
    const image = $('#faceCompareCameraImage');
    source.textContent = '正在连接设置中的默认摄像头：' + (camera.name || '当前访问设备摄像头');

    if (camera.kind === 'browser') {
      if (!window.isSecureContext) {
        throw new Error('当前访问设备摄像头需要 HTTPS 安全连接，请使用 FaceSign 的 HTTPS 地址');
      }
      if (!navigator.mediaDevices?.getUserMedia) {
        throw new Error('当前浏览器不支持摄像头访问');
      }

      // Reuse the shared camera constraints so a saved USB deviceId or
      // front/rear facing preference is identical to the main camera page.
      const constraints = localVideoConstraints(camera);
      const opened = await navigator.mediaDevices.getUserMedia(constraints);
      if (generation !== faceCompareCameraGeneration) {
        opened.getTracks().forEach(track => track.stop());
        return;
      }
      faceCompareStream = opened;
      const track = faceCompareStream.getVideoTracks()[0];
      if (!track) throw new Error('设置中的摄像头没有提供视频画面');

      const requestedDevice = String(camera.device_id || '').trim();
      if (requestedDevice && requestedDevice !== 'user' && requestedDevice !== 'environment') {
        const actualDevice = track.getSettings?.().deviceId || '';
        if (actualDevice && actualDevice !== requestedDevice) {
          throw new Error('浏览器打开的设备与设置中选择的 USB 摄像头不一致，已停止拍摄，请重新检测并保存设备');
        }
      }

      image.onload = null;
      image.onerror = null;
      image.removeAttribute('src');
      image.classList.add('hidden');
      video.classList.remove('hidden');
      video.srcObject = faceCompareStream;
      await video.play();
      if (generation !== faceCompareCameraGeneration) return;
      source.textContent = '当前使用：' + (camera.name || '当前访问设备摄像头') +
        (track.label ? ' · ' + track.label : '');
    } else {
      const cameraID = Number(camera.id || 0);
      if (!cameraID) throw new Error('设置中的默认摄像头没有有效设备编号，请到设置中重新保存');

      // Server USB, network and Camera Agent sources are streamed by FaceSign.
      // The preview and captured still both use the same saved camera ID.
      video.pause();
      video.srcObject = null;
      video.classList.add('hidden');
      image.classList.remove('hidden');
      await waitForFaceCompareCameraImage(
        image,
        '/api/cameras/' + cameraID + '/stream?t=' + Date.now()
      );
      if (generation !== faceCompareCameraGeneration) return;
      source.textContent = '当前使用：' + (camera.name || '设置中的默认摄像头') + ' · FaceSign 服务端画面';
    }

    $('#faceCompareCameraWrap').classList.remove('hidden');
    $('#faceCompareCapture').disabled = false;
    $('#faceCompareCloseCamera').disabled = false;
  } catch (error) {
    if (error?.name === 'AbortError' || generation !== faceCompareCameraGeneration) return;
    stopFaceCompareCamera();
    toast('无法打开设置中的默认摄像头：' + (error.message || error));
  }
}

function stopFaceCompareCamera() {
  faceCompareCameraGeneration++;
  if (faceCompareCameraImageWaitCancel) faceCompareCameraImageWaitCancel();
  if (faceCompareStream) {
    faceCompareStream.getTracks().forEach(track => track.stop());
    faceCompareStream = null;
  }
  const video = $('#faceCompareCamera');
  if (video) {
    video.pause();
    video.srcObject = null;
    video.classList.remove('hidden');
  }
  const image = $('#faceCompareCameraImage');
  if (image) {
    image.onload = null;
    image.onerror = null;
    image.removeAttribute('src');
    image.classList.add('hidden');
  }
  const source = $('#faceCompareCameraSource');
  if (source) source.textContent = '摄像头将与设置中的默认设备保持一致。';
  faceCompareCameraConfig = null;
  $('#faceCompareCameraWrap').classList.add('hidden');
  $('#faceCompareCameraModal').classList.add('hidden');
  $('#faceCompareCapture').disabled = true;
  $('#faceCompareOpenCamera').disabled = false;
}

async function captureFaceComparePhoto() {
  const camera = faceCompareCameraConfig;
  if (!camera) {
    toast('尚未连接设置中的默认摄像头');
    return;
  }
  const button = $('#faceCompareCapture');
  button.disabled = true;
  try {
    let blob = null;
    if (camera.kind === 'browser') {
      const video = $('#faceCompareCamera');
      if (!video || !video.videoWidth || !video.videoHeight) {
        throw new Error('摄像头尚未准备好，请稍候');
      }
      const canvas = document.createElement('canvas');
      canvas.width = video.videoWidth;
      canvas.height = video.videoHeight;
      const context = canvas.getContext('2d');
      context.drawImage(video, 0, 0, canvas.width, canvas.height);
      blob = await new Promise(resolve => canvas.toBlob(resolve, 'image/jpeg', 0.92));
    } else {
      // Read one JPEG frame from the same server-side camera that supplies
      // the live preview; do not open a second, unrelated browser camera.
      blob = await fetchCameraFrameBlob(camera.id);
    }
    if (!blob) throw new Error('拍照失败，请重试');

    stopFaceCompareCamera();
    setFaceComparePhoto(blob);
    toast('照片已拍摄，可以开始比对');
  } catch (error) {
    button.disabled = false;
    toast('拍摄失败：' + (error.message || error));
  }
}

function renderFaceCompareResult(result) {
  const threshold = Number(result.threshold || 0);
  const best = result.best;
  const gauge = document.getElementById('scoreGauge');
  if (gauge) {
    gauge.hidden = !best;
    gauge.style.setProperty('--score', Math.max(0, Math.min(100, Number(best?.similarity || 0) * 100)) + '%');
    gauge.style.setProperty('--threshold', (threshold * 100) + '%');
  }
  $('#faceCompareEmpty').classList.add('hidden');
  $('#faceCompareResult').classList.remove('hidden');
  $('#faceCompareThreshold').textContent = (threshold * 100).toFixed(1) + '%';
  $('#faceCompareBestScore').textContent = best ? (Number(best.similarity) * 100).toFixed(1) + '%' : '--';
  const decision = $('#faceCompareDecision');
  decision.textContent = result.matched ? '达到当前阈值' : '未达到当前阈值';
  decision.classList.toggle('face-compare-positive', Boolean(result.matched));
  decision.classList.toggle('face-compare-negative', !result.matched);

  const reference = $('#referenceImage');
  const hint = $('#referenceHint');
  reference.hidden = true;
  reference.removeAttribute('src');
  hint.textContent = result.matched ? '正在读取命中样本…' : '未匹配到学生';
  if (result.matched && best?.sample_id) {
    const url = originalURL(best.student.id, best.sample_id);
    reference.onload = () => { if (reference.getAttribute('src') === url) reference.hidden = false; };
    reference.onerror = () => {
      if (reference.getAttribute('src') !== url) return;
      reference.hidden = true;
      hint.textContent = '命中样本未留存原照或照片无法读取。请在学生管理中查看原照记录。';
    };
    reference.src = url;
  } else if (result.matched) hint.textContent = '未提供样本编号，请检查服务端版本。';
  const bestMatch = $('#faceCompareBestMatch');
  if (!best) {
    bestMatch.innerHTML = '<p class="muted">当前人脸库暂无可用于比对的样本。</p>';
  } else {
    bestMatch.innerHTML = '<strong>' + esc(best.student.name) + '</strong>' +
      '<span>学号：' + esc(best.student.student_no) + '</span>' +
      '<span>班级：' + esc(best.student.class_name || '-') + '</span>' +
      '<span>该学生样本数：' + Number(best.sample_count || 0) + '</span>';
  }

  $('#faceCompareMeta').textContent = '人脸库学生：' + Number(result.library_students || 0) + ' 人';
}

$('#faceCompareOpenCamera').addEventListener('click', openFaceCompareCamera);
$('#faceCompareCapture').addEventListener('click', captureFaceComparePhoto);
$('#faceCompareCloseCamera').addEventListener('click', () => {
  stopFaceCompareCamera();
  $('#faceCompareCapture').disabled = true;
  $('#faceCompareOpenCamera').disabled = false;
});

$('#faceCompareRun').addEventListener('click', async () => {
  if (!faceCompareBlob) return;
  const button = $('#faceCompareRun');
  button.disabled = true;
  const submittedPhoto = faceCompareBlob;
  button.textContent = '正在提取特征并比对…';
  try {
    const form = new FormData();
    form.append('file', faceCompareBlob, 'face-compare.jpg');
    const result = await api('/api/face-compare', {method: 'POST', body: form});
    if (faceCompareBlob === submittedPhoto) renderFaceCompareResult(result);
  } catch (error) {
    toast(error.message || '人脸比对失败');
  } finally {
    button.disabled = !faceCompareBlob;
    button.textContent = '开始人脸库比对';
  }
});

window.addEventListener('beforeunload', () => {
  stopFaceCompareCamera();
  if (faceComparePreviewURL) URL.revokeObjectURL(faceComparePreviewURL);
});

$('#faceCompareCameraModal').addEventListener('click', event => {
  if (event.target === $('#faceCompareCameraModal')) {
    stopFaceCompareCamera();
    $('#faceCompareCapture').disabled = true;
    $('#faceCompareOpenCamera').disabled = false;
  }
});
document.addEventListener('keydown', event => {
  if (event.key === 'Escape' && !$('#faceCompareCameraModal').classList.contains('hidden')) {
    stopFaceCompareCamera();
    $('#faceCompareCapture').disabled = true;
    $('#faceCompareOpenCamera').disabled = false;
  }
});
