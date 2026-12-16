let photoImportSessionID = '';
let photoImportItems = [];
let photoImportAnalyzedCount = 0;
let photoImportSkippedCount = 0;
let photoImportIgnoredFiles = 0;

const photoImportAngleChoices = ['正面', '左侧', '右侧', '轻微抬头', '轻微低头', '其他'];

function photoImportAngleOptionsHTML(selected) {
  return photoImportAngleChoices.map(function(angle) {
    return '<option value="' + esc(angle) + '" ' + (angle === selected ? 'selected' : '') + '>' + esc(angle) + '</option>';
  }).join('');
}

function filterPhotoImportPreviewItems(items, canAddStudents, canResampleFaces) {
  return (Array.isArray(items) ? items : []).filter(function(item) {
    if (!item) return false;
    if (item.status === 'ready') return Boolean(canAddStudents);
    if (item.status === 'existing') return Boolean(canResampleFaces);
    return false;
  });
}

function removePhotoImportItemFromList(items, id) {
  return (Array.isArray(items) ? items : []).filter(function(item) {
    return Number(item.id) !== Number(id);
  });
}

function photoImportStatusMeta(item) {
  switch (item.status) {
    case 'ready': return {label: '可导入', tone: 'good'};
    case 'existing': return {label: '已匹配现有学生', tone: 'warn'};
    case 'review': return {label: '需要人工复核', tone: 'warn'};
    case 'package_duplicate': return {label: '压缩包内疑似重复', tone: 'warn'};
    default: return {label: '不合格', tone: 'bad'};
  }
}

function photoImportActionOptions(item) {
  if (item.status === 'ready') {
    return hasPermission('can_add_students')
      ? '<option value="new" selected>新建学生 + 所选角度样本</option><option value="skip">跳过</option>'
      : '<option value="skip" selected>跳过（无新增权限）</option>';
  }
  if (item.status === 'existing') {
    return hasPermission('can_resample_faces')
      ? '<option value="skip" selected>跳过（已有）</option><option value="supplement">补充现有学生所选角度样本</option>'
      : '<option value="skip" selected>跳过（无采样权限）</option>';
  }
  return '<option value="skip" selected>跳过</option>';
}

function renderPhotoImportClassOptions() {
  const bulk = $('#photoImportBulkClass');
  if (bulk) {
    const selected = bulk.value;
    bulk.innerHTML = classOptionsHTML(selected, true);
    bulk.value = selected;
  }
  const defaultClass = $('#photoImportDefaultClass');
  if (defaultClass) {
    const selected = defaultClass.value;
    defaultClass.innerHTML = '<option value="">不指定（按 ZIP 目录识别）</option>' + classOptionsHTML(selected, false);
    defaultClass.value = selected;
  }
  const defaultAngle = $('#photoImportDefaultAngle');
  if (defaultAngle) {
    const selected = defaultAngle.value || '正面';
    defaultAngle.innerHTML = photoImportAngleOptionsHTML(selected);
    defaultAngle.value = selected;
  }
  const bulkAngle = $('#photoImportBulkAngle');
  if (bulkAngle) {
    const selected = bulkAngle.value || '正面';
    bulkAngle.innerHTML = photoImportAngleOptionsHTML(selected);
    bulkAngle.value = selected;
  }
}

function photoImportClassSelect(item) {
  return '<select data-import-class="' + item.id + '">' + classOptionsHTML(item.class_name || '', true) + '</select>';
}

function photoImportAngleSelect(item) {
  return '<select data-import-angle="' + item.id + '">' +
    photoImportAngleOptionsHTML(item.angle || '正面') + '</select>';
}

function importSelector(name, id) {
  return '[' + name + '="' + id + '"]';
}

function renderPhotoImportSummary() {
  const readyCount = photoImportItems.filter(function(item) {
    return item.status === 'ready' && !item.committed;
  }).length;
  const existingCount = photoImportItems.filter(function(item) {
    return item.status === 'existing' && !item.committed;
  }).length;
  $('#photoImportSummary').innerHTML = [
    '<span class="import-summary-chip">共分析 ' + photoImportAnalyzedCount + ' 张</span>',
    '<span class="import-summary-chip good">待新建 ' + readyCount + '</span>',
    '<span class="import-summary-chip warn">可补充已有 ' + existingCount + '</span>',
    '<span class="import-summary-chip bad">已排除/跳过 ' + photoImportSkippedCount + '</span>',
    photoImportIgnoredFiles ? '<span class="import-summary-chip">忽略非图片 ' + photoImportIgnoredFiles + '</span>' : ''
  ].join('');
}

function renderPhotoImportEmptyState() {
  const body = $('#photoImportBody');
  if (!body || photoImportItems.length) return;
  body.innerHTML = '<tr class="photo-import-empty"><td colspan="8" class="muted">没有可处理的照片。不合格、重复或已跳过的照片已自动排除。</td></tr>';
}

function renderPhotoImportPreview(data) {
  photoImportSessionID = data.session_id;
  const allItems = Array.isArray(data.items) ? data.items : [];
  photoImportAnalyzedCount = allItems.length;
  photoImportItems = filterPhotoImportPreviewItems(
    allItems,
    hasPermission('can_add_students'),
    hasPermission('can_resample_faces')
  );
  photoImportSkippedCount = allItems.length - photoImportItems.length;
  photoImportIgnoredFiles = Number(data.ignored_files || 0);
  renderPhotoImportClassOptions();
  renderPhotoImportSummary();

  const body = $('#photoImportBody');
  if (photoImportItems.length) {
    body.innerHTML = photoImportItems.map(function(item) {
      const meta = photoImportStatusMeta(item);
      const matched = item.existing
        ? '<span>匹配：' + esc(item.existing.name) + ' · ' + (Number(item.similarity || 0) * 100).toFixed(1) + '%</span>'
        : '';
      const duplicate = item.duplicate_file ? '<span>疑似同人：' + esc(item.duplicate_file) + '</span>' : '';
      const reason = item.reason
        ? '<span>' + esc(item.reason) + '</span>'
        : '<span>' + esc(item.quality_note || '') + '</span>';
      const editable = item.status === 'ready';
      const thumb = item.thumbnail_url
        ? '<img class="photo-thumb" src="' + esc(item.thumbnail_url) + '" alt="">'
        : '<div class="photo-thumb"></div>';
      return '<tr data-import-row="' + item.id + '">' +
        '<td>' + thumb + '</td>' +
        '<td><div class="photo-import-file-name">' + esc(item.file_name) + '</div><span class="badge ' + (item.quality === '优' ? 'yes' : 'no') + '">' + esc(item.quality || '-') + '</span></td>' +
        '<td><input data-import-no="' + item.id + '" value="' + esc(item.student_no || '') + '" ' + (editable ? '' : 'disabled') + ' placeholder="学号"></td>' +
        '<td><input data-import-name="' + item.id + '" value="' + esc(item.name || '') + '" ' + (editable ? '' : 'disabled') + ' placeholder="姓名"></td>' +
        '<td>' + photoImportClassSelect(item) + '</td>' +
        '<td>' + photoImportAngleSelect(item) + '</td>' +
        '<td><div class="import-status ' + meta.tone + '"><strong>' + meta.label + '</strong>' + matched + duplicate + reason + '</div></td>' +
        '<td><select data-import-action="' + item.id + '">' + photoImportActionOptions(item) + '</select></td>' +
        '</tr>';
    }).join('');
  } else {
    renderPhotoImportEmptyState();
  }

  $$('[data-import-action]').forEach(function(select) {
    select.onchange = function() {
      updatePhotoImportRowState(Number(select.dataset.importAction), true);
    };
  });
  photoImportItems.forEach(function(item) {
    updatePhotoImportRowState(item.id);
  });
  $('#photoImportPreview').classList.remove('hidden');
}

function removePhotoImportItem(id) {
  const item = photoImportItems.find(function(row) {
    return Number(row.id) === Number(id);
  });
  if (!item) return false;

  photoImportItems = removePhotoImportItemFromList(photoImportItems, id);
  photoImportSkippedCount++;
  const row = $(importSelector('data-import-row', id));
  if (row && typeof row.remove === 'function') row.remove();
  renderPhotoImportSummary();
  renderPhotoImportEmptyState();
  return true;
}

function updatePhotoImportRowState(id, userInitiated = false) {
  const actionElement = $(importSelector('data-import-action', id));
  const action = actionElement ? actionElement.value : 'skip';
  const item = photoImportItems.find(function(row) { return Number(row.id) === Number(id); });
  if (!item) return;
  if (userInitiated && action === 'skip') {
    if (removePhotoImportItem(id)) toast('已跳过，照片已从当前导入列表移除');
    return;
  }

  const isNew = action === 'new';
  const no = $(importSelector('data-import-no', id));
  const name = $(importSelector('data-import-name', id));
  const classSelect = $(importSelector('data-import-class', id));
  const angleSelect = $(importSelector('data-import-angle', id));
  if (no) no.disabled = !isNew;
  if (name) name.disabled = !isNew;
  if (classSelect) classSelect.disabled = action === 'skip' || item.committed;
  if (angleSelect) angleSelect.disabled = action === 'skip' || item.committed;
}

$('#analyzePhotoImport').addEventListener('click', async function() {
  const input = $('#photoImportFile');
  const files = Array.from(input.files || []);
  if (!files.length) {
    toast('请选择一张或多张图片，或选择一个 ZIP 照片包');
    return;
  }
  const zipFiles = files.filter(file =>
    /\.zip$/i.test(file.name) || file.type === 'application/zip' || file.type === 'application/x-zip-compressed'
  );
  if (zipFiles.length && (files.length !== 1 || zipFiles.length !== 1)) {
    toast('ZIP 照片包请单独上传；直接批量上传时请只选择图片文件');
    return;
  }
  if (files.length > 500) {
    toast('一次最多选择 500 张图片');
    return;
  }
  const totalBytes = files.reduce((sum, file) => sum + Number(file.size || 0), 0);
  if (totalBytes > 256 * 1024 * 1024) {
    toast('所选文件总大小不能超过 256MB');
    return;
  }
  const button = $('#analyzePhotoImport');
  button.disabled = true;
  $('#photoImportProgress').classList.remove('hidden');
  $('#photoImportPreview').classList.add('hidden');
  try {
    await loadClasses();
    const fd = new FormData();
    if (!$('#usePhotoNames').checked) fd.append('identity_mode', 'manual');
    if ($('#keepImport').checked) fd.append('keep_original', '1');
    if (zipFiles.length === 1) {
      fd.append('file', zipFiles[0], zipFiles[0].name);
    } else {
      files.forEach(file => fd.append('files', file, file.name));
    }
    const defaultClassName = $('#photoImportDefaultClass')?.value.trim() || '';
    if (defaultClassName) fd.append('class_name', defaultClassName);
    const defaultAngle = $('#photoImportDefaultAngle')?.value || '正面';
    fd.append('angle', defaultAngle);
    const data = await api('/api/photo-import/analyze', {method: 'POST', body: fd});
    renderPhotoImportPreview(data);
    const firstBlank = $('#photoImportBody [data-import-no]:enabled');
    if (firstBlank && !firstBlank.value) firstBlank.focus();
    toast('照片分析完成，请核对学号、姓名和班级后确认导入');
  } catch (e) {
    toast(e.message);
  } finally {
    button.disabled = false;
    $('#photoImportProgress').classList.add('hidden');
  }
});

$('#applyPhotoImportClass').addEventListener('click', function() {
  const className = $('#photoImportBulkClass').value;
  if (!className) {
    toast('请先选择班级');
    return;
  }
  photoImportItems.forEach(function(item) {
    const actionElement = $(importSelector('data-import-action', item.id));
    const classSelect = $(importSelector('data-import-class', item.id));
    const action = actionElement ? actionElement.value : 'skip';
    if (classSelect && action !== 'skip') classSelect.value = className;
  });
  toast('班级已批量应用');
});

$('#applyPhotoImportAngle').addEventListener('click', function() {
  const angle = $('#photoImportBulkAngle').value;
  if (!photoImportAngleChoices.includes(angle)) {
    toast('请先选择有效角度');
    return;
  }
  photoImportItems.forEach(function(item) {
    const actionElement = $(importSelector('data-import-action', item.id));
    const angleSelect = $(importSelector('data-import-angle', item.id));
    const action = actionElement ? actionElement.value : 'skip';
    if (angleSelect && action !== 'skip' && !item.committed) angleSelect.value = angle;
  });
  toast('角度已批量应用');
});

$('#commitPhotoImport').addEventListener('click', async function() {
  if (!photoImportSessionID) {
    toast('请先上传并分析照片');
    return;
  }
  const items = photoImportItems.filter(function(item) {
    return !item.committed;
  }).map(function(item) {
    const actionElement = $(importSelector('data-import-action', item.id));
    const noElement = $(importSelector('data-import-no', item.id));
    const nameElement = $(importSelector('data-import-name', item.id));
    const classElement = $(importSelector('data-import-class', item.id));
    const angleElement = $(importSelector('data-import-angle', item.id));
    return {
      id: item.id,
      action: actionElement ? actionElement.value : 'skip',
      student_no: noElement ? noElement.value : (item.student_no || ''),
      name: nameElement ? nameElement.value : (item.name || ''),
      class_name: classElement ? classElement.value : '',
      angle: angleElement ? angleElement.value : (item.angle || '正面')
    };
  });
  const selected = items.filter(function(item) { return item.action !== 'skip'; });
  if (!selected.length) {
    const skippedIDs = items.filter(function(item) {
      return item.action === 'skip';
    }).map(function(item) {
      return item.id;
    });
    skippedIDs.forEach(function(id) {
      removePhotoImportItem(id);
    });
    toast(skippedIDs.length
      ? '没有选择需要导入的照片，已跳过的照片已从列表移除'
      : '当前没有待导入的照片');
    return;
  }
  for (const item of selected) {
    const missing = item.action === 'new' && !item.student_no.trim() ? 'no'
      : item.action === 'new' && !item.name.trim() ? 'name'
      : !item.class_name ? 'class' : '';
    if (missing) {
      const field = $(importSelector('data-import-' + missing, item.id));
      field?.focus();
      toast({no: '请填写学号', name: '请填写姓名', class: '请选择班级'}[missing]);
      return;
    }
  }

  const button = $('#commitPhotoImport');
  button.disabled = true;
  try {
    const result = await api('/api/photo-import/' + photoImportSessionID + '/commit', {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({items: items})
    });
    await loadStudents();
    await loadHealth();
    (result.results || []).forEach(function(row) {
      if (row.status === 'skipped') {
        removePhotoImportItem(row.id);
        return;
      }
      if (row.status === 'imported') {
        const item = photoImportItems.find(function(current) {
          return Number(current.id) === Number(row.id);
        });
        if (item) item.committed = true;
        const action = $(importSelector('data-import-action', row.id));
        if (action) {
          action.innerHTML = '<option value="skip">已处理</option>';
          action.disabled = true;
        }
      }
    });
    renderPhotoImportSummary();
    renderPhotoImportEmptyState();
    toast('导入完成：成功 ' + result.imported + '，累计跳过 ' + photoImportSkippedCount + '，失败 ' + result.failed);
  } catch (e) {
    toast(e.message);
  } finally {
    button.disabled = false;
  }
});
