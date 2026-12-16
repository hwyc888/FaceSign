// Presentation only. Existing modules own the data, device lifecycle and mutations.
window.faceSignUI = (() => {
  const make = (tag, text = '', cls = '') => {
    const node = document.createElement(tag);
    node.textContent = text;
    node.className = cls;
    return node;
  };
  const button = (text, action) => {
    const el = make('button', text);
    el.type = 'button';
    el.addEventListener('click', action);
    return el;
  };
  const menu = $('.account-menu');
  document.addEventListener('click', event => {
    if (!menu.querySelector('summary').contains(event.target)) menu.open = false;
  });
  document.addEventListener('keydown', event => { if (event.key === 'Escape') menu.open = false; });
  const icons = {
    checkin:'M3 8V5Q3 3 5 3H8M16 3H19Q21 3 21 5V8M21 16V19Q21 21 19 21H16M8 21H5Q3 21 3 19V16M8 9V10M16 9V10M8 14Q12 18 16 14',
    students:'M2 9L12 4L22 9L12 14ZM6 11V17Q12 21 18 17V11M22 9V16',
    seating:'M3 3H10V10H3ZM14 3H21V10H14ZM3 14H10V21H3ZM14 14H21V21H14Z',
    attendance:'M8 5H4V21H20V5H16M8 3H16V7H8ZM8 12H16M8 16H14',
    'face-compare':'M3 8V3H8M16 3H21V8M3 16V21H8M15 15L21 21M16 11A5 5 0 1 1 6 11A5 5 0 1 1 16 11',
    settings:'M3 6H8M12 6H21M3 12H15M19 12H21M3 18H5M9 18H21M8 4H12V8H8ZM15 10H19V14H15ZM5 16H9V20H5Z',
    users:'M3 21V19Q3 14 9 14T15 19V21M13 7A4 4 0 1 1 5 7A4 4 0 1 1 13 7M17 4Q23 8 17 11M18 15Q22 16 22 21',
    status:'M2 12H7L10 4L14 20L17 12H22'
  };
  for (const item of $$('.sidebar .nav, .sidebar .brand')) {
    const path = icons[item.dataset.page || 'checkin'];
    if (path) item.insertAdjacentHTML('afterbegin', `<svg aria-hidden="true" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round"><path d="${path}"/></svg>`);
  }
  $('.sidebar nav').prepend(make('small','日常管理','nav-section'));
  $('.nav[data-page="settings"]').before(make('small','系统管理','nav-section'));

  const checkin = $('#page-checkin');
  let roster = [], rosterFilter = 'waiting', selected = '';
  function view(roll) {
    window.qrMode?.(false);
    checkin.classList.toggle('roll-mode', roll);
    $$('[data-view]').forEach(el => el.setAttribute('aria-pressed', el.dataset.view === (roll ? 'roll' : 'camera')));
    $('#seatView').textContent = roll ? '返回实时识别' : '进入座位点名';
    window.dispatchEvent(new Event('resize'));
  }
  $$('[data-view]').forEach(el => el.onclick = () => view(el.dataset.view === 'roll'));
  $('#seatView').onclick = () => view(!checkin.classList.contains('roll-mode'));
  const rows = $('#rollRows');
  function renderRoster() {
    const list = roster.filter(s => rosterFilter === 'all' || (s.status || (s.signed ? 'signed' : 'waiting')) === 'waiting');
    $$('[data-roster]').forEach(el => el.setAttribute('aria-pressed', el.dataset.roster === rosterFilter));
    const fragment = document.createDocumentFragment();
    for (const s of list) {
      const row = button('', () => {
        selected = String(s.seat_no);
        highlightSeat();
        $('#checkinSeatBoard .focused')?.scrollIntoView({block:'nearest'});
      });
      row.dataset.position = s.seat_no || '';
      row.append(make('strong', s.name), make('small', s.student_no), make('span', s.seat_no ? s.seat_no + ' 号' : '未编排'));
      fragment.append(row);
    }
    if (!list.length) fragment.append(make('p', roster.length ? '暂无待签到学生' : '暂无学生数据', 'muted'));
    rows.replaceChildren(fragment);
    highlightSeat();
  }
  function highlightSeat() {
    $$('[data-roll-seat], #rollRows button').forEach(el => el.classList.toggle('focused', !!selected && (el.dataset.rollSeat || el.dataset.position) === selected));
  }
  function setRoster(board) {
    roster = board.students || [];
    renderRoster();
  }
  $$('[data-roster]').forEach(el => el.onclick = () => { rosterFilter = el.dataset.roster; renderRoster(); });
  $('#checkinSeatBoard').addEventListener('click', event => {
    const seat = event.target.closest('[data-roll-seat]');
    if (!seat) return;
    selected = seat.dataset.rollSeat;
    rosterFilter = seat.dataset.seatStatus === 'waiting' ? 'waiting' : 'all';
    view(true);
    renderRoster();
    rows.querySelector('.focused')?.scrollIntoView({block:'nearest'});
  });
  new MutationObserver(() => {
    if ($('#checkinSeatBoard .seat-board-empty')) setRoster({});
    highlightSeat();
  }).observe($('#checkinSeatBoard'), {childList:true});
  $('#checkinSeatClass').addEventListener('change', () => {selected = ''; setRoster({});});

  function searchTable(id, placeholder, host) {
    const field = make('input', '', 'quick-find');
    field.type = 'search';
    field.placeholder = placeholder;
    field.setAttribute('aria-label', placeholder);
    $(host).prepend(field);
    const filter = () => {
      const query = field.value.trim().toLowerCase();
      for (const row of $(id).rows) {
        const text = row.querySelector('[data-label="账号"] strong, .student-toggle > span:first-child')?.textContent || row.textContent;
        row.classList.toggle('search-miss', !!query && !text.toLowerCase().includes(query));
      }
    };
    field.oninput = filter;
    new MutationObserver(filter).observe($(id), {childList:true});
  }
  searchTable('#usersBody', '搜索账号', '.user-list-actions');
  searchTable('#studentsBody', '搜索学生姓名或学号', '#page-students > .table-card:last-child .table-wrap');
  const studentCard = $('#studentsBody').closest('.card');
  studentCard.classList.add('student-directory');
  studentCard.querySelector('.card-head').append(button('批量导入', () => $('#photoImportCard').scrollIntoView({block:'start'})));
  studentCard.querySelector('.card-head button:last-child').className = 'import-link';
  studentCard.addEventListener('click', e => {
    if (!e.target.closest('[data-faces]')) return;
    $$('#studentsBody tr').forEach(row => row.classList.toggle('chosen', row === e.target.closest('tr')));
  });
  const settings = $('#page-settings');
  const tabs = make('div','','settings-index card');
  const panels = Array.from(settings.children);
  const links = panels.map(panel => {
    const link = button(panel.querySelector('h2').textContent, () => selectPanel(panel));
    tabs.append(link);
    return link;
  });
  settings.prepend(tabs);
  function selectPanel(active) {
    panels.forEach((panel,i) => {
      links[i].hidden = panel.classList.contains('hidden');
      links[i].setAttribute('aria-pressed', panel === active);
      panel.classList.toggle('inactive-panel', panel !== active);
    });
  }
  function refreshPanels() {
    const visible = panels.filter(p => !p.classList.contains('hidden'));
    selectPanel(visible.find(p => !p.classList.contains('inactive-panel')) || visible[0]);
  }
  const permissionObserver = new MutationObserver(refreshPanels);
  panels.forEach(panel => permissionObserver.observe(panel, {attributes:true,attributeFilter:['class']}));
  refreshPanels();
  const sliders = recognitionDebugFields.map(([id]) => {
    const input = document.getElementById(id);
    const range = make('input','','threshold-range');
    range.type = 'range';
    for (const k of ['min','max','step']) range[k] = input[k];
    range.setAttribute('aria-label', input.previousElementSibling.textContent);
    range.disabled = true;
    input.after(range);
    range.oninput = () => { input.value = Number(range.value).toFixed(2); input.dispatchEvent(new Event('input',{bubbles:true})); };
    input.addEventListener('input', () => { if (input.validity.valid) range.value = input.value; });
    return {input,range};
  });
  function syncThresholds() {
    sliders.forEach(({input,range}) => {range.value = input.value; range.disabled = input.disabled;});
  }
  const minuteGrid = make('div','','minute-grid');
  $('.system-chart-wrap').after(minuteGrid);
  function showMinutes(points) {
    minuteGrid.replaceChildren();
    if (!points.length) return;
    const rates = points.map(p => p.success_rate_percent).filter(v => v != null);
    for (const [name,key] of [['时间','time'],['检测人脸','detected_faces'],['签到通过','successful_faces']]) {
      const line = make('div');
      line.append(make('b',name));
      points.forEach(p => line.append(make('span',p[key] ?? '—', p.success_rate_percent === Math.min(...rates) ? 'lowest' : '')));
      minuteGrid.append(line);
    }
  }
  // Session-only previews, keyed by student and angle. Never persist biometric photos.
  const previews = new Map();
  function clearPreviews(studentID) {
    for (const [key, url] of previews) {
      if (studentID && !key.startsWith(`${studentID}:`)) continue;
      URL.revokeObjectURL(url);
      previews.delete(key);
    }
    $('#referenceImage').removeAttribute('src');
    $('#referenceImage').hidden = true;
    $$('#sampleChecklist img').forEach(img => img.remove());
  }
  function remember(id, angle, blob) {
    if (!id || !blob || $('#appShell').classList.contains('hidden')) return;
    const key = `${id}:${angle}`;
    if (previews.has(key)) URL.revokeObjectURL(previews.get(key));
    previews.set(key, URL.createObjectURL(blob));
  }
  function preview(id, angle) { return previews.get(`${id}:${angle}`); }
  window.addEventListener('pagehide', () => clearPreviews());
  new MutationObserver(() => {
    if ($('#appShell').classList.contains('hidden')) {
      clearPreviews();
      $('#originalDialog').close();
      $('#keepCapture').checked = $('#keepImport').checked = false;
    }
  }).observe($('#appShell'), {attributes:true, attributeFilter:['class']});
  const board = $('#checkinSeatBoard');
  const flip = button('讲台视角', () => {
    const front = board.classList.toggle('from-front');
    flip.textContent = front ? '讲台视角 ▾' : '学生视角 ▾';
    flip.setAttribute('aria-pressed', front);
  });
  flip.id = 'viewDirection';
  flip.textContent = '讲台视角 ▾';
  flip.setAttribute('aria-pressed', 'true');
  board.classList.add('from-front');
  $('#seatView').before(flip);
  return {setRoster, syncThresholds, showMinutes, remember, preview, clearPreviews};
})();
