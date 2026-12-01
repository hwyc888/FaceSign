const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const root = path.join(__dirname, '..');
const jsDir = path.join(root, 'internal', 'web', 'assets', 'js');
const read = relative => fs.readFileSync(path.join(root, relative), 'utf8').replace(/\r\n/g, '\n');

function extractFunction(source, name) {
  const start = source.indexOf('function ' + name + '(');
  assert.ok(start >= 0, 'missing helper ' + name);
  const nextFunction = source.indexOf('\nfunction ', start + 1);
  const nextAsyncFunction = source.indexOf('\nasync function ', start + 1);
  const candidates = [nextFunction, nextAsyncFunction].filter(index => index >= 0);
  const end = candidates.length ? Math.min(...candidates) : source.length;
  const block = source.slice(start, end);
  const brace = block.lastIndexOf('}');
  assert.ok(brace > 0, 'unterminated helper ' + name);
  return block.slice(0, brace + 1);
}

test('bulk administrator role selection excludes the primary admin and separates grant from revoke', () => {
  const source = fs.readFileSync(path.join(jsDir, 'users.js'), 'utf8').replace(/\r\n/g, '\n');
  const helper = extractFunction(source, 'filterUsersForAdminRoleAction');
  const filterUsers = new Function(helper + '\nreturn filterUsersForAdminRoleAction;')();
  const users = [
    {id: 1, username: 'primary', is_admin: true, is_primary_admin: true},
    {id: 2, username: 'teacher', is_admin: false, is_primary_admin: false},
    {id: 3, username: 'admin-a', is_admin: true, is_primary_admin: false},
    {id: 4, username: 'teacher-b', is_admin: false, is_primary_admin: false}
  ];
  const selected = new Set([1, 2, 3, 4]);
  assert.deepEqual(filterUsers(users, selected, true).map(user => user.id), [2, 4]);
  assert.deepEqual(filterUsers(users, selected, false).map(user => user.id), [3]);
  assert.match(source, /currentUser\.is_primary_admin/);
  assert.match(source, /method: makeAdmin \? 'POST' : 'DELETE'/);
  assert.match(source, /data-user-select/);
  assert.match(source, /\$\$\('\[data-user-select\]'\)\.forEach/);
  assert.match(source, /bulkGrantAdmins/);
  assert.match(source, /bulkRevokeAdmins/);
});

test('attendance filters combine class, student name and student number', () => {
  const source = fs.readFileSync(path.join(jsDir, 'attendance.js'), 'utf8').replace(/\r\n/g, '\n');
  const helper = extractFunction(source, 'filterAttendanceRecords');
  const filterRecords = new Function(helper + '\nreturn filterAttendanceRecords;')();
  const records = [
    {student_no: '2026001', name: '张三', class_name: '1班'},
    {student_no: '2026002', name: '李四', class_name: '1班'},
    {student_no: '2026003', name: '王五', class_name: '2班'}
  ];
  assert.deepEqual(filterRecords(records, '1班', '').map(item => item.student_no), ['2026001', '2026002']);
  assert.deepEqual(filterRecords(records, '', '李四').map(item => item.student_no), ['2026002']);
  assert.deepEqual(filterRecords(records, '', '2026003').map(item => item.name), ['王五']);
  assert.deepEqual(filterRecords(records, '2班', '李四'), []);
});

test('recent attendance sorts by last recognition while keeping the selected filters', async () => {
  const records = [
    {id: 1, checked_at: '2026-12-01 09:00:00', student_no: '03', name: '王五', class_name: '2班'},
    {id: 2, checked_at: '2026-12-01 08:30:00', last_seen_at: '2026-12-01 08:30:00', student_no: '02', name: '李四', class_name: '1班'},
    {id: 3, checked_at: '2026-12-01 08:00:00', last_seen_at: '2026-12-01 10:00:00', student_no: '01', name: '张三', class_name: '1班', snapshot_count: 2}
  ];
  const controls = new Map();
  function node(selector) {
    if (!controls.has(selector)) {
      const listeners = {};
      controls.set(selector, {
        value: '',
        listeners,
        addEventListener(event, handler) { listeners[event] = handler; }
      });
    }
    return controls.get(selector);
  }
  node('#attendanceDay').value = '2026-12-01';
  node('#attendanceSort').value = 'first';
  vm.runInNewContext(read('internal/web/assets/js/attendance.js'), {
    $: node,
    document: node('document'),
    api: async url => {
      if (url === '/api/classes') return [{name: '1班'}, {name: '2班'}];
      assert.equal(url, '/api/attendance?day=2026-12-01');
      return records;
    },
    esc: String,
    toast: assert.fail
  });

  const renderedNames = () => [...node('#attendanceBody').innerHTML.matchAll(/<td>(张三|李四|王五)<\/td>/g)]
    .map(match => match[1]);
  const sort = node('#attendanceSort');
  await node('#refreshAttendance').listeners.click();
  assert.deepEqual(renderedNames(), ['王五', '李四', '张三']);
  sort.value = 'recent';
  sort.listeners.change();
  assert.deepEqual(renderedNames(), ['张三', '王五', '李四']);
  const classFilter = node('#attendanceClassFilter');
  classFilter.value = '1班';
  classFilter.listeners.change();
  assert.deepEqual(renderedNames(), ['张三', '李四']);
  const studentSearch = node('#attendanceStudentSearch');
  studentSearch.value = '02';
  studentSearch.listeners.input();
  assert.deepEqual(renderedNames(), ['李四']);
  studentSearch.value = '';
  studentSearch.listeners.input();
  sort.value = 'first';
  sort.listeners.change();
  assert.deepEqual(renderedNames(), ['李四', '张三']);
});

test('attendance and account filter controls are present and responsive styles prevent overflow', () => {
  const html = read('internal/web/assets/index.html');
  const css = read('internal/web/assets/style.css');
  assert.match(html, /id="attendanceClassFilter"/);
  assert.match(html, /id="attendanceStudentSearch"/);
  assert.match(html, /id="attendanceSort"[^>]*>.*value="recent"/);
  assert.match(html, /id="userBulkToolbar"/);
  assert.match(html, /id="userSelectAll"/);
  assert.match(html, /id="bulkGrantAdmins"/);
  assert.match(html, /id="bulkRevokeAdmins"/);
  assert.match(html, /<th>选择<\/th>/);
  assert.match(css, /@media \(max-width: 1100px\)/);
  assert.match(css, /\.user-table tbody tr:not\(\.user-table-empty\)/);
  assert.match(css, /\.attendance-filters/);
});


test('user account table fits its card and lays actions out in a balanced grid', () => {
  const css = read('internal/web/assets/style.css');
  const users = read('internal/web/assets/js/users.js');
  const allRules = selector => {
    const matches = [...css.matchAll(new RegExp('\\.' + selector + '\\s*\\{([^}]*)\\}', 'g'))];
    assert.ok(matches.length, 'missing CSS rule ' + selector);
    return matches.map(match => match[1]).join(';');
  };
  const table = allRules('user-table');
  const actions = allRules('user-row-actions');
  assert.match(table, /width:\s*100%/);
  assert.match(table, /min-width:\s*0/);
  assert.doesNotMatch(table, /min-width:\s*1154px/);
  assert.match(actions, /display:\s*grid/);
  assert.match(actions, /grid-template-columns:\s*repeat\(2,\s*minmax\(0,\s*1fr\)\)/);
  assert.match(actions, /width:\s*min\(100%,\s*380px\)/);
  assert.match(css, /content:\s*attr\(data-label\)/);
  for (const label of ['选择', '账号', '操作']) {
    assert.ok(users.includes('data-label="' + label + '"'), 'missing compact-layout label ' + label);
  }
  for (const label of ['修改资料', '新增学生', '人脸采样', '座位编排', '修改设置']) {
    assert.ok(users.includes("checkmark('" + label + "')") || users.includes(", '" + label + "')"),
      'missing permission label ' + label);
  }
});
