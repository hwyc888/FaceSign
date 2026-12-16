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

let importFilter = 'all';
const dropZone = $('#photoDrop');
const filePicker = $('#photoImportFile');
const importDialog = $('#importDialog');
function showImportDialog(url) {
  $('#importRules').hidden = Boolean(url);
  $('#importZoom').hidden = !url;
  if (url) $('#importZoom').src = url;
  importDialog.showModal();
}
$('#importHelp').onclick = () => showImportDialog();
filePicker.onchange = () => {
  const files = filePicker.files;
  $('#importFilesLabel').textContent = files.length > 1 ? `已选 ${files.length} 个文件` : files[0]?.name || '拖放照片或 ZIP 到这里';
};
dropZone.ondragover = e => { e.preventDefault(); dropZone.classList.add('over'); };
dropZone.ondragleave = () => dropZone.classList.remove('over');
dropZone.ondrop = e => {
  e.preventDefault(); dropZone.classList.remove('over');
  if (e.dataTransfer.files.length && !filePicker.disabled) {
    filePicker.files = e.dataTransfer.files;
    filePicker.onchange();
  }
};
$('#photoImportBody').onclick = e => {
  const zoom = e.target.closest('.zoom-shot');
  if (zoom) showImportDialog(zoom.querySelector('img').src);
  if (e.target.closest('.retry-file')) filePicker.click();
};
$('#importClear').onclick = async () => {
  if (!await showConfirmDialog('清空本批照片和未提交的编辑？已入库的学生不受影响。',{title:'清空列表',confirmText:'清空'})) return;
  photoImportItems = [];
  photoImportSessionID = '';
  filePicker.value = '';
  filePicker.onchange();
  $('#photoImportBody').replaceChildren();
  $('#photoImportPreview').classList.add('hidden');
};
$('#photoImportSummary').onclick = e => {
  if (!e.target.dataset.filter) return;
  importFilter = e.target.dataset.filter;
  refreshCards();
};
function refreshCards() {
  $$('[data-import-row]').forEach(card => card.hidden = importFilter !== 'all' && card.dataset.state !== importFilter);
  $$('#photoImportSummary button').forEach(el => el.setAttribute('aria-pressed',el.dataset.filter === importFilter));
  const checked = Array.from($$('[data-pick]:checked:not(:disabled)'));
  const added = checked.filter(el => el.closest('article').dataset.state === 'ready').length;
  $('#importSelected').textContent = `已选择 ${checked.length} 张 · 新建 ${added} 张，补充 ${checked.length-added} 张`;
  $('#commitPhotoImport').textContent = `确认导入 ${checked.length} 张`;
  $('#commitPhotoImport').disabled = !checked.length;
  renderPhotoImportEmptyState();
}

function renderPhotoImportSummary() {
  const readyCount = photoImportItems.filter(function(item) {
    return item.status === 'ready' && !item.committed;
  }).length;
  const existingCount = photoImportItems.filter(function(item) {
    return item.status === 'existing' && !item.committed;
  }).length;
  const counts = [['all','全部',photoImportAnalyzedCount],['ready','待新建',readyCount],['existing','可补充',existingCount],['excluded','已排除/跳过',photoImportSkippedCount]];
  $('#photoImportSummary').innerHTML = counts.map(([key,label,count]) => `<button type="button" data-filter="${key}" aria-pressed="${key === importFilter}">${label} ${count}</button>`).join('') + (photoImportIgnoredFiles ? `<small>忽略非图片 ${photoImportIgnoredFiles}</small>` : '');
  refreshCards();
}

function renderPhotoImportEmptyState() {
  const body = $('#photoImportBody');
  if (!body) return;
  body.classList.toggle('empty-filter', !body.querySelector('article:not([hidden])'));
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
  importFilter = 'all';
  const allowed = new Set(photoImportItems);
  const body = $('#photoImportBody');
  body.innerHTML = allItems.map(function(item) {
      const meta = photoImportStatusMeta(item);
      const matched = item.existing
        ? '<span>匹配：' + esc(item.existing.name) + ' · ' + (Number(item.similarity || 0) * 100).toFixed(1) + '%</span>'
        : '';
      const duplicate = item.duplicate_file ? '<span>疑似同人：' + esc(item.duplicate_file) + '</span>' : '';
      const reason = item.reason
        ? '<span>' + esc(item.reason) + '</span>'
        : '<span>' + esc(item.quality_note || '') + '</span>';
      const editable = item.status === 'ready';
      const enabled = allowed.has(item);
      const id = Number(item.id);
      return `<article data-import-row="${id}" data-state="${enabled ? item.status : 'excluded'}">
        <div class="import-shot">${item.thumbnail_url ? `<button class="zoom-shot" type="button" aria-label="放大预览"><img loading="lazy" src="${esc(item.thumbnail_url)}" alt="照片预览"></button>` : '<span>暂无缩略图</span>'}
          <small>${esc(item.file_name)}</small>
          ${enabled ? `<input type="checkbox" aria-label="选择此照片" data-pick="${id}" ${editable?'checked':''}>` : ''}</div>
        <div class="import-info"><strong>${enabled ? (editable?'质检通过 · 可新建':meta.label) : '已排除'}</strong>${matched}${duplicate}${reason}</div>
        ${enabled ? `<div class="import-fields"><input aria-label="姓名" data-import-name="${id}" value="${esc(item.name || '')}" placeholder="姓名"><input aria-label="学号" data-import-no="${id}" value="${esc(item.student_no || '')}" placeholder="学号"></div>
        <div class="import-fields">${photoImportClassSelect(item)}${photoImportAngleSelect(item)}</div>
        <label class="import-action">处理方式<select data-import-action="${id}">${photoImportActionOptions(item)}</select></label>` : '<button type="button" class="retry-file">重新选择文件</button>'}
      </article>`;
    }).join('');
  body.querySelectorAll('[data-pick]').forEach(box => box.onchange = () => {
    const row = box.closest('article');
    row.querySelector('select[data-import-action]').value = box.checked ? (row.dataset.state === 'ready' ? 'new' : 'supplement') : 'skip';
    updatePhotoImportRowState(Number(box.dataset.pick));
    refreshCards();
  });

  $$('[data-import-action]').forEach(function(select) {
    select.onchange = function() {
      select.closest('article').querySelector('[data-pick]').checked = select.value !== 'skip';
      updatePhotoImportRowState(Number(select.dataset.importAction), true);
      refreshCards();
    };
  });
  photoImportItems.forEach(function(item) {
    updatePhotoImportRowState(item.id);
  });
  renderPhotoImportSummary();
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
  if (row) {
    row.dataset.state = 'excluded';
    row.querySelectorAll('input,select').forEach(el => el.disabled = true);
    row.querySelector('.import-info').textContent = '已跳过';
  }
  return true;
}

function updatePhotoImportRowState(id, userInitiated = false) {
  const actionElement = $(importSelector('data-import-action', id));
  const action = actionElement ? actionElement.value : 'skip';
  const item = photoImportItems.find(function(row) { return Number(row.id) === Number(id); });
  if (!item) return;
  if (userInitiated && action === 'skip') {
    if (removePhotoImportItem(id)) renderPhotoImportSummary();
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
  if ($('#photoImportBody [data-pick]:enabled') && !await showConfirmDialog('重新分析会替换当前列表及未提交的填写内容。',{title:'重新分析',confirmText:'继续'})) return;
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
    if (photoImportSessionID) $('#photoImportPreview').classList.remove('hidden');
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
    renderPhotoImportSummary();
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
      importFilter = 'all';
      renderPhotoImportSummary();
      field?.focus();
      toast({no: '请填写学号', name: '请填写姓名', class: '请选择班级'}[missing]);
      return;
    }
  }

  const button = $('#commitPhotoImport');
  button.disabled = true;
  $('#photoImportCard').inert = true;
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
      const card = $(importSelector('data-import-row', row.id));
      if (card && row.status === 'failed') card.querySelector('.import-info').textContent = row.message || '导入失败';
      if (row.status === 'imported') {
        if (card) {
          card.dataset.state = 'done';
          card.querySelector('.import-info').textContent = '已导入';
          card.querySelector('[data-pick]').checked = false;
          card.querySelectorAll('input,select').forEach(el => el.disabled = true);
        }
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
    $('#photoImportCard').inert = false;
    refreshCards();
  }
});
