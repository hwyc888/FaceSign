window.classSeatEditorID = 0;
let classSeatEditorStudents = [];
let classSeatEditorSelectedStudentID = 0;
let classSeatEditorDraggingStudentID = 0;
let classSeatEditorAdjustedSeats = new Set();
let classSeatEditorStudentFilter = 'all';
let classSeatEditorSelectedStudentIDs = new Set();

function classSeatEditorClass() {
  return classesCache.find(item => Number(item.id) === Number(window.classSeatEditorID)) || null;
}

async function openClassSeatEditor(classID, options = {}) {
  if (!$('#page-seating').classList.contains('active')) {
    await showPage('seating', {skipSeatEditorReload: true});
  }
  const item = classesCache.find(row => Number(row.id) === Number(classID));
  if (!item) {
    toast('班级不存在，请刷新后重试');
    return;
  }
  if (Number(window.classSeatEditorID || 0) !== Number(classID)) {
    classSeatEditorSelectedStudentIDs.clear();
    classSeatEditorStudentFilter = 'all';
    $('#seatSearch').value = '';
  }
  window.classSeatEditorID = Number(classID);
  classSeatEditorSelectedStudentID = 0;
  if (!options.preserveAdjustments) {
    classSeatEditorAdjustedSeats = new Set();
  }
  const classSelect = $('#seatArrangementClass');
  if (classSelect) classSelect.value = String(classID);
  $('#classSeatEditor').classList.remove('hidden');
  $('#seatEditorTitle').textContent = item.name + ' · 座位编排';
  $('#seatEditorName').value = item.name;
  $('#seatEditorRows').value = item.seat_rows || 6;
  $('#seatEditorPerRow').value = item.seats_per_row || 8;
  $('#seatEditorLateAfter').value = item.late_after || '';
  $('#seatEditorDeadline').value = item.deadline || '';
  await reloadClassSeatEditor();
  if (options.scroll !== false) $('#page-seating').scrollIntoView({behavior: 'smooth', block: 'nearest'});
}

function closeClassSeatEditor() {
  window.classSeatEditorID = 0;
  classSeatEditorStudents = [];
  classSeatEditorSelectedStudentID = 0;
  classSeatEditorSelectedStudentIDs.clear();
  classSeatEditorStudentFilter = 'all';
  classSeatEditorAdjustedSeats = new Set();
  const classSelect = $('#seatArrangementClass');
  if (classSelect) classSelect.value = '';
  $('#classSeatEditor').classList.add('hidden');
}

async function reloadClassSeatEditor() {
  const item = classSeatEditorClass();
  if (!item) return;
  try {
    const students = await api('/api/students');
    classSeatEditorStudents = students.filter(student => student.class_name === item.name);
    const currentStudentIDs = new Set(classSeatEditorStudents.map(student => Number(student.id)));
    classSeatEditorSelectedStudentIDs.forEach(studentID => {
      if (!currentStudentIDs.has(Number(studentID))) classSeatEditorSelectedStudentIDs.delete(studentID);
    });
    renderClassSeatEditor();
  } catch (e) {
    toast(e.message);
  }
}

function selectedSeatEditorStudent() {
  return classSeatEditorStudents.find(student =>
    Number(student.id) === Number(classSeatEditorSelectedStudentID)
  ) || null;
}

function setSeatEditorSelection(studentID) {
  classSeatEditorSelectedStudentID = Number(studentID || 0);
  renderClassSeatEditor();
}


$('#seatSearch').addEventListener('input', renderSeatEditorBulkControls);
function filteredSeatEditorStudents() {
  const query = $('#seatSearch').value.trim().toLowerCase();
  return classSeatEditorStudents.filter(student => {
    if (query && !`${student.name} ${student.student_no}`.toLowerCase().includes(query)) return false;
    const assigned = Number(student.seat_no || 0) > 0;
    if (classSeatEditorStudentFilter === 'assigned') return assigned;
    if (classSeatEditorStudentFilter === 'unassigned') return !assigned;
    return true;
  }).sort((a, b) =>
    String(a.student_no || '').localeCompare(String(b.student_no || ''), undefined, {numeric: true}) ||
    Number(a.id) - Number(b.id)
  );
}

function updateSeatEditorBulkState() {
  const visible = filteredSeatEditorStudents();
  const selectedVisible = visible.filter(student =>
    classSeatEditorSelectedStudentIDs.has(Number(student.id))
  ).length;
  const count = $('#seatEditorBulkSelectionCount');
  if (count) {
    count.textContent = '已选择 ' + classSeatEditorSelectedStudentIDs.size +
      ' 人（当前筛选 ' + selectedVisible + '/' + visible.length + ' 人）';
  }
  const selectVisible = $('#seatEditorSelectVisible');
  if (selectVisible) {
    selectVisible.checked = visible.length > 0 && selectedVisible === visible.length;
    selectVisible.indeterminate = selectedVisible > 0 && selectedVisible < visible.length;
    selectVisible.disabled = visible.length === 0;
  }
  $$('#seatEditorBoard [data-editor-student-id]').forEach(cell => {
    cell.classList.toggle('bulk-chosen', classSeatEditorSelectedStudentIDs.has(Number(cell.dataset.editorStudentId)));
  });
  const arrangeButton = $('#seatEditorArrangeSelected');
  if (arrangeButton) arrangeButton.disabled = classSeatEditorSelectedStudentIDs.size === 0;
  const clearButton = $('#seatEditorClearSelection');
  if (clearButton) clearButton.disabled = classSeatEditorSelectedStudentIDs.size === 0;
}

function renderSeatEditorBulkControls() {
  const all = classSeatEditorStudents.length;
  const assigned = classSeatEditorStudents.filter(student => Number(student.seat_no || 0) > 0).length;
  const unassigned = all - assigned;
  const counts = {all, assigned, unassigned};
  $$('[data-seat-student-count]').forEach(element => {
    element.textContent = String(counts[element.dataset.seatStudentCount] || 0);
  });
  $$('[data-seat-student-filter]').forEach(button => {
    button.classList.toggle('active', button.dataset.seatStudentFilter === classSeatEditorStudentFilter);
    button.onclick = () => {
      classSeatEditorStudentFilter = button.dataset.seatStudentFilter || 'all';
      renderSeatEditorBulkControls();
    };
  });

  const list = $('#seatEditorStudentList');
  const visible = filteredSeatEditorStudents();
  if (list) {
    list.innerHTML = visible.length ? visible.map(student => {
      const studentID = Number(student.id);
      const checked = classSeatEditorSelectedStudentIDs.has(studentID) ? ' checked' : '';
      const seatLabel = Number(student.seat_no || 0) > 0
        ? Number(student.seat_no) + '号'
        : '未编座位';
      return '<label class="seat-editor-student-option">' +
        '<input type="checkbox" data-seat-select-student="' + studentID + '"' + checked + '>' +
        '<span class="seat-editor-student-details"><strong>' + esc(student.name) + '</strong>' +
        '<small>' + esc(student.student_no) + '</small></span>' +
        '<em>' + seatLabel + '</em></label>';
    }).join('') : '<div class="seat-editor-list-empty">当前筛选下没有学生。</div>';
  }

  $$('[data-seat-select-student]').forEach(input => {
    input.onchange = () => {
      const studentID = Number(input.dataset.seatSelectStudent);
      if (input.checked) classSeatEditorSelectedStudentIDs.add(studentID);
      else classSeatEditorSelectedStudentIDs.delete(studentID);
      updateSeatEditorBulkState();
    };
  });

  const selectVisible = $('#seatEditorSelectVisible');
  if (selectVisible) {
    selectVisible.onchange = () => {
      filteredSeatEditorStudents().forEach(student => {
        const studentID = Number(student.id);
        if (selectVisible.checked) classSeatEditorSelectedStudentIDs.add(studentID);
        else classSeatEditorSelectedStudentIDs.delete(studentID);
      });
      $$('[data-seat-select-student]').forEach(input => {
        input.checked = classSeatEditorSelectedStudentIDs.has(Number(input.dataset.seatSelectStudent));
      });
      updateSeatEditorBulkState();
    };
  }
  updateSeatEditorBulkState();
}

function renderClassSeatEditor() {
  const item = classSeatEditorClass();
  if (!item) return;

  const rows = Number(item.seat_rows || 0);
  const perRow = Number(item.seats_per_row || 0);
  const selected = selectedSeatEditorStudent();
  const bySeat = new Map();
  const unassigned = [];
  classSeatEditorStudents.forEach(student => {
    if (Number(student.seat_no) > 0) {
      bySeat.set(Number(student.seat_no), student);
    } else {
      unassigned.push(student);
    }
  });

  const rowHTML = [];
  for (let row = 0; row < rows; row++) {
    const seats = [];
    for (let col = 0; col < perRow; col++) {
      const seatNo = row * perRow + col + 1;
      const student = bySeat.get(seatNo);
      const selectedClass = student && selected && Number(student.id) === Number(selected.id) ? ' selected' : '';
      const adjustedClass = classSeatEditorAdjustedSeats.has(seatNo) ? ' adjusted' : '';
      if (student) {
        seats.push(`<button class="seat-editor-cell occupied${selectedClass}${adjustedClass}" type="button"
          draggable="true" data-editor-seat="${seatNo}" data-editor-student-id="${student.id}">
          <span class="seat-no">${seatNo}号</span>
          <strong>${esc(student.name)}</strong>
          <span>${esc(student.student_no)}</span>
          <span class="drag-hint">拖动调整位置</span>
        </button>`);
      } else {
        seats.push(`<button class="seat-editor-cell empty${adjustedClass}" type="button" data-editor-seat="${seatNo}">
          <span class="seat-no">${seatNo}号</span>
          <strong>空位</strong>
          <span>点击作为目标座位</span>
        </button>`);
      }
    }
    rowHTML.push(`<div class="seat-editor-row">
      <div class="seat-row-label">${row + 1}排</div>
      <div class="seat-editor-row-cells">${seats.join('')}</div>
      <div class="seat-row-end" aria-hidden="true">${row + 1}排</div>
    </div>`);
  }
  $('#seatEditorBoard').style.setProperty('--seat-columns', String(Math.max(1, perRow)));
  $('#seatEditorBoard').innerHTML = rowHTML.join('') ||
    '<div class="seat-board-empty">请先设置有效的排数和每排人数。</div>';

  $('#seatEditorUnassigned').innerHTML = unassigned.length
    ? '<strong>未编座位：</strong>' + unassigned.map(student => {
        const active = selected && Number(selected.id) === Number(student.id) ? ' selected' : '';
        return `<button class="unassigned-student${active}" type="button"
          draggable="true" data-editor-student="${student.id}" data-editor-student-id="${student.id}">
          ${esc(student.name)} · ${esc(student.student_no)}
        </button>`;
      }).join('')
    : '<span class="muted">全部学生都已编排座位。</span>';

  renderSeatEditorBulkControls();

  const selection = $('#seatEditorSelection');
  const clear = $('#seatEditorClearSeat');
  if (selected) {
    selection.textContent = selected.seat_no > 0
      ? `已选择：${selected.name}（当前 ${selected.seat_no}号）→ 再点一个目标座位即可移动/交换`
      : `已选择：${selected.name}（未编座位）→ 点击目标座位进行安排`;
    clear.disabled = Number(selected.seat_no || 0) === 0;
  } else {
    selection.textContent = '尚未选择学生；先点击一个已有学生座位或下方“未编座位”学生';
    clear.disabled = true;
  }

  $$('[data-editor-seat]').forEach(button => {
    button.onclick = async () => {
      if (classSeatEditorDraggingStudentID) return;
      const targetSeatNo = Number(button.dataset.editorSeat);
      const occupant = bySeat.get(targetSeatNo);
      const current = selectedSeatEditorStudent();

      if (!current) {
        if (occupant) {
          setSeatEditorSelection(occupant.id);
        } else {
          toast('这是空位，请先选择要移动的学生，或直接拖动学生到这里');
        }
        return;
      }
      if (occupant && Number(occupant.id) === Number(current.id)) {
        setSeatEditorSelection(0);
        return;
      }
      await moveSeatEditorStudent(current.id, targetSeatNo);
    };

    button.ondragover = event => {
      if (!classSeatEditorDraggingStudentID) return;
      event.preventDefault();
      event.dataTransfer.dropEffect = 'move';
      button.classList.add('drag-over');
      const occupant = bySeat.get(Number(button.dataset.editorSeat));
      button.classList.toggle(
        'swap-target',
        Boolean(occupant && Number(occupant.id) !== Number(classSeatEditorDraggingStudentID))
      );
    };
    button.ondragleave = () => {
      button.classList.remove('drag-over', 'swap-target');
    };
    button.ondrop = async event => {
      event.preventDefault();
      const studentID = Number(
        event.dataTransfer.getData('text/plain') || classSeatEditorDraggingStudentID
      );
      const targetSeatNo = Number(button.dataset.editorSeat);
      button.classList.remove('drag-over', 'swap-target');
      if (!studentID) return;

      const moving = classSeatEditorStudents.find(student => Number(student.id) === studentID);
      if (!moving || Number(moving.seat_no || 0) === targetSeatNo) {
        classSeatEditorDraggingStudentID = 0;
        return;
      }
      classSeatEditorDraggingStudentID = 0;
      await moveSeatEditorStudent(studentID, targetSeatNo, {confirmSwap: false});
    };
  });

  $$('[data-editor-student]').forEach(button => {
    button.onclick = () => {
      if (!classSeatEditorDraggingStudentID) {
        setSeatEditorSelection(Number(button.dataset.editorStudent));
      }
    };
  });

  $$('[data-editor-student-id]').forEach(button => {
    button.ondragstart = event => {
      const studentID = Number(button.dataset.editorStudentId);
      if (!studentID) {
        event.preventDefault();
        return;
      }
      classSeatEditorDraggingStudentID = studentID;
      classSeatEditorSelectedStudentID = studentID;
      event.dataTransfer.effectAllowed = 'move';
      event.dataTransfer.setData('text/plain', String(studentID));
      button.classList.add('dragging');
      const selectedStudent = classSeatEditorStudents.find(student => Number(student.id) === studentID);
      if (selectedStudent) {
        $('#seatEditorSelection').textContent = selectedStudent.seat_no > 0
          ? `正在拖动：${selectedStudent.name}（${selectedStudent.seat_no}号）`
          : `正在拖动：${selectedStudent.name}（未编座位）`;
      }
    };
    button.ondragend = () => {
      classSeatEditorDraggingStudentID = 0;
      button.classList.remove('dragging');
      $$('.seat-editor-cell').forEach(cell => cell.classList.remove('drag-over', 'swap-target'));
    };
  });
}

async function moveSeatEditorStudent(studentID, targetSeatNo, options = {}) {
  const item = classSeatEditorClass();
  if (!item) return;
  try {
    const movingStudent = classSeatEditorStudents.find(student => Number(student.id) === Number(studentID));
    const sourceSeatNo = Number(movingStudent?.seat_no || 0);
    const targetStudent = classSeatEditorStudents.find(student => Number(student.seat_no) === Number(targetSeatNo));
    if (targetStudent && Number(targetStudent.id) !== Number(studentID) && options.confirmSwap !== false) {
      const moving = classSeatEditorStudents.find(student => Number(student.id) === Number(studentID));
      if (!(await showConfirmDialog(`${moving ? moving.name : '所选学生'} 移到 ${targetSeatNo}号后，将与 ${targetStudent.name} 交换座位。继续吗？`, {title: '确认交换座位', confirmText: '交换座位'}))) {
        return;
      }
    }
    await api(`/api/classes/${item.id}/seats`, {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({student_id: Number(studentID), target_seat_no: Number(targetSeatNo)})
    });
    if (sourceSeatNo > 0) classSeatEditorAdjustedSeats.add(sourceSeatNo);
    if (Number(targetSeatNo) > 0) classSeatEditorAdjustedSeats.add(Number(targetSeatNo));
    classSeatEditorSelectedStudentID = 0;
    await reloadClassSeatEditor();
    if (typeof loadStudents === 'function') await loadStudents();
    if (typeof loadCheckinSeatBoard === 'function') await loadCheckinSeatBoard();
    toast(targetStudent ? '座位已交换' : '座位已移动');
  } catch (e) {
    toast(e.message);
  }
}

$('#seatArrangementClass').addEventListener('change', () => {
  const classID = Number($('#seatArrangementClass').value || 0);
  if (classID > 0) openClassSeatEditor(classID);
  else closeClassSeatEditor();
});

$('#closeSeatEditor').addEventListener('click', closeClassSeatEditor);

$('#seatEditorClearSeat').addEventListener('click', async () => {
  const selected = selectedSeatEditorStudent();
  if (!selected) return;
  if (!(await showConfirmDialog(`清空 ${selected.name} 的座位号，让该位置变成空位？`, {title: '清空座位', confirmText: '清空', confirmClass: 'danger'}))) return;
  await moveSeatEditorStudent(selected.id, 0);
});

$('#seatEditorClearSelection').addEventListener('click', () => {
  classSeatEditorSelectedStudentIDs.clear();
  $$('[data-seat-select-student]').forEach(input => {
    input.checked = false;
  });
  updateSeatEditorBulkState();
});

$('#seatEditorArrangeSelected').addEventListener('click', async () => {
  const item = classSeatEditorClass();
  const studentIDs = Array.from(classSeatEditorSelectedStudentIDs);
  if (!item || !studentIDs.length) return;
  if (!(await showConfirmDialog('只重新编排选中的 ' + studentIDs.length + ' 名学生，未选中学生的座位保持不变。继续吗？', {title: '批量编排座位', confirmText: '开始编排'}))) return;
  try {
    const beforeSeats = new Map(classSeatEditorStudents.map(student => [
      Number(student.id),
      Number(student.seat_no || 0)
    ]));
    const result = await api('/api/classes/' + item.id + '/arrange-selected', {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({student_ids: studentIDs})
    });
    classSeatEditorSelectedStudentID = 0;
    classSeatEditorSelectedStudentIDs.clear();
    await reloadClassSeatEditor();
    classSeatEditorStudents.forEach(student => {
      const oldSeat = Number(beforeSeats.get(Number(student.id)) || 0);
      const newSeat = Number(student.seat_no || 0);
      if (oldSeat === newSeat) return;
      if (oldSeat > 0) classSeatEditorAdjustedSeats.add(oldSeat);
      if (newSeat > 0) classSeatEditorAdjustedSeats.add(newSeat);
    });
    renderClassSeatEditor();
    if (typeof loadStudents === 'function') await loadStudents();
    if (typeof loadCheckinSeatBoard === 'function') await loadCheckinSeatBoard();
    toast('已编排 ' + result.arranged + ' 名学生，未选中学生座位保持不变');
  } catch (e) {
    toast(e.message);
  }
});

$('#seatEditorSettingsForm').addEventListener('submit', async e => {
  e.preventDefault();
  const item = classSeatEditorClass();
  if (!item) return;

  try {
    const updated = await api(`/api/classes/${item.id}/settings`, {
      method: 'PUT',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify({
        name: $('#seatEditorName').value.trim(),
        seat_rows: Number($('#seatEditorRows').value),
        seats_per_row: Number($('#seatEditorPerRow').value),
        late_after: $('#seatEditorLateAfter').value,
        deadline: $('#seatEditorDeadline').value
      })
    });
    toast('班级与考勤时间设置已保存');
    await loadClasses();
    await openClassSeatEditor(updated.id, {preserveAdjustments: true});
    if (typeof loadStudents === 'function') await loadStudents();
    if (typeof loadCheckinSeatBoard === 'function') await loadCheckinSeatBoard();
  } catch (e) {
    toast(e.message);
  }
});
