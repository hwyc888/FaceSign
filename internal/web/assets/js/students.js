function classOptionsHTML(selected = '', includeBlank = true) {
  const blank = includeBlank ? '<option value="">请选择班级</option>' : '';
  return blank + classesCache.map(item =>
    '<option value="' + esc(item.name) + '" ' + (item.name === selected ? 'selected' : '') + '>' + esc(item.name) + '</option>'
  ).join('');
}

async function loadStudents() {
  try {
    if (!classesCache.length) await loadClasses();
    const items = await api('/api/students');
    studentsCache = items;
    if (samplesStudent) updateCaptureHeader(items.find(item => Number(item.id) === Number(samplesStudent.id)));
    const expanded = $('#studentsBody .student-toggle[aria-expanded="true"]')?.dataset.student;
    $('#studentsBody').innerHTML = items.map(s => `
      <tr class="student-row">
        <td colspan="6"><button type="button" class="student-toggle" data-student="${s.id}" aria-expanded="${expanded === String(s.id)}">
          <span><strong>${esc(s.name)}</strong><small>${esc(s.student_no)}</small></span>
          <span class="seat-summary">${s.seat_no ? Number(s.seat_no) + ' 号座位' : '未编排'}</span>
          <span>${s.face_count ? Number(s.face_count) + ' 个样本' : '未录入'}</span>
        </button>${currentUser?.is_admin ? `<button type="button" class="view-original" data-original="${s.id}" aria-label="查看${esc(s.name)}的录入原照">原照</button>` : ''}</td>
        <td><select class="table-class-select" data-student-class="${s.id}" ${hasPermission('can_edit_students') ? '' : 'disabled'}>${classOptionsHTML(s.class_name, false)}</select></td>
        <td><input class="seat-number-input" data-student-seat="${s.id}" type="number" min="0" value="${s.seat_no || ''}" placeholder="未编排" ${hasPermission('can_arrange_seats') ? '' : 'disabled'}></td>
        <td>
          <div class="student-actions">
            ${hasPermission('can_edit_students') ? '<button data-edit-student="' + s.id + '">编辑资料</button>' : ''}
            <button data-faces="${s.id}">人脸样本</button>
            ${currentUser && currentUser.is_admin ? '<button class="danger" data-del="' + s.id + '">删除</button>' : ''}
          </div>
        </td>
      </tr>
    `).join('') || '<tr><td colspan="6">暂无学生</td></tr>';

    $$('#studentsBody [data-original]').forEach(button => {
      button.onclick = () => showOriginalPhotos(Number(button.dataset.original));
    });
    $$('#studentsBody .student-toggle').forEach(toggle => {
      toggle.onclick = () => {
        const open = toggle.getAttribute('aria-expanded') !== 'true';
        $$('#studentsBody .student-toggle').forEach(item => item.setAttribute('aria-expanded', String(item === toggle && open)));
      };
    });
    $$('[data-student-class]').forEach(select => {
      select.onchange = async () => {
        const studentID = Number(select.dataset.studentClass);
        const previous = studentsCache.find(s => Number(s.id) === studentID)?.class_name || '';
        try {
          await api('/api/students/' + studentID, {
            method: 'PUT',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({class_name: select.value})
          });
          const student = studentsCache.find(s => Number(s.id) === studentID);
          if (student) student.class_name = select.value;
          if (samplesStudent && Number(samplesStudent.id) === studentID) {
            samplesStudent.class_name = select.value;
            $('#sampleStudentClass').textContent = select.value;
          }
          toast('班级已更新；跨班时原座位号会自动清空');
          await loadStudents();
          if (typeof loadCheckinSeatBoard === 'function') await loadCheckinSeatBoard();
        } catch (e) {
          select.value = previous;
          toast(e.message);
        }
      };
    });

    $$('[data-student-seat]').forEach(input => {
      input.onchange = async () => {
        const studentID = Number(input.dataset.studentSeat);
        const student = studentsCache.find(s => Number(s.id) === studentID);
        const previous = student ? Number(student.seat_no || 0) : 0;
        const seatNo = input.value.trim() === '' ? 0 : Number(input.value);
        try {
          await api('/api/students/' + studentID, {
            method: 'PUT',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({seat_no: seatNo})
          });
          if (student) student.seat_no = seatNo;
          if (student && Number(samplesStudent?.id) === studentID) updateCaptureHeader(student);
          input.value = seatNo > 0 ? String(seatNo) : '';
          input.closest('tr').querySelector('.seat-summary').textContent = seatNo ? seatNo + ' 号座位' : '未编排';
          toast(seatNo > 0 ? ('座位号已设为 ' + seatNo) : '座位号已清空');
          if (typeof loadCheckinSeatBoard === 'function') await loadCheckinSeatBoard();
        } catch (e) {
          input.value = previous > 0 ? String(previous) : '';
          toast(e.message);
        }
      };
    });

    $$('[data-edit-student]').forEach(button => {
      button.onclick = () => openStudentEdit(Number(button.dataset.editStudent));
    });
    $$('[data-faces]').forEach(button => {
      button.onclick = () => openSamplesPanel(Number(button.dataset.faces));
    });
    $$('[data-del]').forEach(button => {
      button.onclick = async () => {
        if (!(await showConfirmDialog('确定删除该学生及其全部人脸样本、考勤数据？', {title: '删除学生', confirmText: '删除学生', confirmClass: 'danger'}))) return;
        try {
          const deletedID = Number(button.dataset.del);
          await api(`/api/students/${deletedID}`, {method: 'DELETE'});
          window.faceSignUI?.clearPreviews(deletedID);
          if (samplesStudent && Number(samplesStudent.id) === deletedID) clearSampleSelection();
          await loadStudents();
          await loadHealth();
        } catch (e) {
          toast(e.message);
        }
      };
    });
  } catch (e) {
    toast(e.message);
  }
}

async function openStudentEdit(studentID) {
  const student = studentsCache.find(item => Number(item.id) === Number(studentID));
  if (!student || !hasPermission('can_edit_students')) return;
  try {
    await loadClasses();
    $('#editStudentID').value = String(student.id);
    $('#editStudentNo').value = student.student_no || '';
    $('#editStudentName').value = student.name || '';
    $('#editStudentClass').innerHTML = classOptionsHTML(student.class_name, false);
    openModal('studentEditModal');
  } catch (error) {
    toast(error.message);
  }
}

$('#studentEditForm').addEventListener('submit', async event => {
  event.preventDefault();
  const studentID = Number($('#editStudentID').value);
  const button = $('#studentEditForm').querySelector('button[type="submit"]');
  button.disabled = true;
  try {
    const result = await api('/api/students/' + studentID, {
      method: 'PUT',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({
        student_no: $('#editStudentNo').value.trim(),
        name: $('#editStudentName').value.trim(),
        class_name: $('#editStudentClass').value
      })
    });
    closeModal('studentEditModal');
    toast('学生资料已更新');
    await loadStudents();
    if (samplesStudent && Number(samplesStudent.id) === studentID) {
      samplesStudent = result.student || studentsCache.find(item => Number(item.id) === studentID);
      if (samplesStudent) {
        $('#sampleStudentName').textContent = samplesStudent.name;
        $('#sampleStudentNo').textContent = samplesStudent.student_no;
        $('#sampleStudentClass').textContent = samplesStudent.class_name || '-';
      }
    }
    if (typeof loadCheckinSeatBoard === 'function') await loadCheckinSeatBoard();
  } catch (error) {
    toast(error.message);
  } finally {
    button.disabled = false;
  }
});

function originalURL(studentID, sampleID) {
  return `/api/students/${Number(studentID)}/faces/${Number(sampleID)}/original`;
}

async function showOriginalPhotos(studentID) {
  const student = studentsCache.find(s => Number(s.id) === studentID);
  if (!student || !currentUser?.is_admin) return;
  const dialog = $('#originalDialog');
  const photos = $('#originalPhotos');
  const loading = document.createElement('p');
  loading.textContent = '正在读取样本…';
  photos.replaceChildren(loading);
  $('#originalTitle').textContent = `${student.name} · 录入原照`;
  dialog.onclose = () => photos.replaceChildren();
  dialog.showModal();
  try {
    const samples = await api(`/api/students/${studentID}/faces`);
    if (!loading.isConnected || !dialog.open) return;
    if (!samples.length) { loading.textContent = '该学生尚未录入样本。'; return; }
    photos.innerHTML = samples.map(s => `<figure><figcaption>${esc(s.label || '补充')} · ${esc(s.created_at)}</figcaption>${s.has_original ? `<img loading="lazy" alt="录入原照" src="${originalURL(studentID,s.id)}">` : '<p>该样本仅保存了特征值，暂无原照。</p>'}</figure>`).join('');
  } catch (error) { loading.textContent = error.message; }
}

function renderSampleChecklist(samples) {
  const expected = ['正面', '左侧', '右侧', '轻微抬头', '轻微低头', '其他'];
  const counts = new Map();
  samples.forEach(sample => {
    const label = sample.label || '补充';
    counts.set(label, (counts.get(label) || 0) + 1);
  });
  const canCapture = Boolean(samplesStudent && hasPermission('can_resample_faces'));
  $('#sampleChecklist').innerHTML = expected.map(angle => {
    const count = counts.get(angle) || 0;
    const status = count > 0 ? '已录入 ' + count : (canCapture ? '点击采集' : '未录入');
    const title = count > 0 ? '已有样本不会被覆盖，点击可继续追加' : '点击后直接打开摄像头采集';
    return '<button type="button" class="angle-chip ' + (count > 0 ? 'done' : 'pending') +
      '" data-sample-angle="' + esc(angle) + '" ' + (canCapture ? '' : 'disabled') +
      ' title="' + esc(title) + '"><span>' + esc(angle) + '</span><small>' +
      esc(status) + '</small></button>';
  }).join('');
  $$('[data-sample-angle]').forEach(button => {
    const saved = samples.find(s => s.label === button.dataset.sampleAngle && s.has_original);
    const url = saved && currentUser?.is_admin ? originalURL(samplesStudent.id, saved.id) : window.faceSignUI?.preview(samplesStudent?.id, button.dataset.sampleAngle);
    if (url && button.classList.contains('done')) {
      const image = document.createElement('img');
      image.src = url;
      image.alt = button.dataset.sampleAngle + '样本';
      image.onerror = () => image.remove();
      button.prepend(image);
    }
    button.onclick = () => startSupplementAngle(button.dataset.sampleAngle);
  });
}

async function startSupplementAngle(angle) {
  if (!hasPermission('can_resample_faces')) {
    toast('没有补充或重新采样人脸的权限');
    return;
  }
  if (!samplesStudent) return;
  const allowedAngles = ['正面', '左侧', '右侧', '轻微抬头', '轻微低头', '其他'];
  if (!allowedAngles.includes(angle)) return;

  supplementStudent = samplesStudent;
  $('#sampleAngle').value = angle;
  $('#enrollMode').textContent = '追加样本：' + supplementStudent.name;
  $('#cancelSupplement').classList.remove('hidden');
  $('#captureEnrollment').textContent = '拍照保存“' + angle + '”样本';
  setEnrollmentAngle(angle);
  setEnrollmentStatus(
    '准备采集“' + angle + '”样本',
    '请将 ' + supplementStudent.name + ' 调整为“' + angle + '”角度。拍照后会新增一条独立样本，不会覆盖已有样本。',
    'working'
  );
  try {
    await startCamera();
  } catch (error) {
    cancelSupplementMode(false);
    setEnrollmentStatus('摄像头未能打开', error?.message || String(error), 'error');
    return;
  }
  $('#enrollmentWorkbench').scrollIntoView({behavior: 'smooth', block: 'start'});
}

function updateCaptureHeader(student) {
  $('#captureStudentTitle').textContent = student?.name || '人脸采集工作台';
  $('#captureStudentInfo').textContent = student ? `学号 ${student.student_no} · ${student.seat_no ? student.seat_no + ' 号座位' : '未编排'}` : '';
  const edit = $('#captureEditStudent');
  edit.hidden = !student || !hasPermission('can_edit_students');
  edit.onclick = student ? () => openStudentEdit(Number(student.id)) : null;
  $$('#studentsBody .student-toggle').forEach(toggle => toggle.closest('tr').classList.toggle('chosen', Number(toggle.dataset.student) === Number(student?.id)));
}

function renderSamplePanelEmpty() {
  updateCaptureHeader(null);
  samplesStudent = null;
  $('#samplePanelTitle').textContent = '人脸样本';
  $('#samplePanelMeta').textContent = '从学生列表选择学生，查看或补充样本。';
  $('#sampleStudentCard').classList.add('hidden');
  $('#clearSampleSelection').classList.add('hidden');
  $('#sampleControls').classList.add('hidden');
  $('#sampleCount').textContent = '0';
  renderSampleChecklist([]);
  $('#samplesList').innerHTML = '<div class="sample-empty">请先选择学生。</div>';
}

async function openSamplesPanel(studentID, options = {}) {
  const student = studentsCache.find(s => Number(s.id) === Number(studentID)) ||
    (duplicateStudent && Number(duplicateStudent.id) === Number(studentID) ? duplicateStudent : null);
  if (!student) {
    if (options.reloaded) { toast('未找到该学生，请刷新名单'); return; }
    await loadStudents();
    return openSamplesPanel(studentID, {...options, reloaded:true});
  }

  if (supplementStudent && Number(supplementStudent.id) !== Number(student.id)) cancelSupplementMode();
  samplesStudent = student;
  updateCaptureHeader(student);
  $('#samplesList').replaceChildren();
  $('#sampleCount').textContent = '…';
  $('#sampleChecklist').replaceChildren();
  $('#samplePanelTitle').textContent = '学生人脸样本';
  $('#samplePanelMeta').textContent = '可直接查看完成角度、删除单个样本或继续补充。';
  $('#sampleStudentName').textContent = student.name;
  $('#sampleStudentNo').textContent = student.student_no;
  $('#sampleStudentClass').textContent = student.class_name || '-';
  $('#sampleStudentCard').classList.remove('hidden');
  $('#clearSampleSelection').classList.remove('hidden');
  $('#sampleControls').classList.toggle('hidden', !hasPermission('can_resample_faces'));

  try {
    const samples = await api(`/api/students/${student.id}/faces`);
    if (samplesStudent !== student) return;
    $('#sampleCount').textContent = String(samples.length);
    renderSampleChecklist(samples);
    $('#samplesList').innerHTML = samples.map(sample => `
      <div class="sample-card">
        <div class="sample-card-main">
          <strong>${esc(sample.label || '补充')}</strong>
          <span>${esc(sample.created_at)}</span>
        </div>
        ${hasPermission('can_resample_faces') ? '<button class="danger sample-delete" data-delete-sample="' + sample.id + '">删除</button>' : ''}
      </div>
    `).join('') || '<div class="sample-empty">该学生还没有人脸样本，可以从下方选择角度开始补充。</div>';

    $$('[data-delete-sample]').forEach(button => {
      button.onclick = async () => {
        if (!(await showConfirmDialog('确定删除这个人脸样本？', {title: '删除人脸样本', confirmText: '删除样本', confirmClass: 'danger'}))) return;
        try {
          await api(`/api/students/${student.id}/faces/${button.dataset.deleteSample}`, {method: 'DELETE'});
          await loadStudents();
          window.faceSignUI?.clearPreviews(student.id);
          await openSamplesPanel(student.id, {scroll: false});
        } catch (e) {
          toast(e.message);
        }
      };
    });

    if (options.scroll !== false) {
      $('#enrollmentWorkbench').scrollIntoView({behavior: 'smooth', block: 'start'});
    }
  } catch (e) {
    toast(e.message);
  }
}



function cancelSupplementMode(resetStatus = true) {
  supplementStudent = null;
  $('#enrollMode').textContent = '首次录入';
  $('#cancelSupplement').classList.add('hidden');
  $('#captureEnrollment').textContent = '拍照并录入';
  if ($('#sampleAngle')) $('#sampleAngle').value = '正面';
  setEnrollmentAngle('正面');
  if (resetStatus) {
    setEnrollmentStatus('准备采集', '首次录入请正对摄像头；已有学生可从右侧选择角度继续补充。', 'neutral');
  }
}

function clearSampleSelection() {
  cancelSupplementMode();
  renderSamplePanelEmpty();
}

$('#clearSampleSelection').addEventListener('click', clearSampleSelection);
$('#cancelSupplement').addEventListener('click', () => cancelSupplementMode());
$('#refreshStudents').addEventListener('click', loadStudents);

renderSamplePanelEmpty();
