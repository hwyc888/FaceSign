(() => {
  const $ = selector => document.querySelector(selector);
  const form = $('#licenseForm');
  const keyInput = $('#licenseKey');
  const rememberInput = $('#rememberKey');
  const activateButton = $('#activateButton');
  const forgetButton = $('#forgetButton');
  const statusBox = $('#licenseStatus');

  function show(message, kind = '') {
    statusBox.textContent = message;
    statusBox.className = 'status' + (kind ? ' ' + kind : '');
  }

  async function request(path, method = 'GET', body) {
    const response = await fetch(path, {
      method,
      credentials: 'same-origin',
      headers: body ? {'Content-Type': 'application/json'} : {},
      body: body ? JSON.stringify(body) : undefined,
      cache: 'no-store'
    });
    const payload = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(payload.error || ('HTTP ' + response.status));
    return payload;
  }

  function formatExpiry(timestamp) {
    if (!timestamp) return '永久授权或未设置固定到期日';
    const date = new Date(timestamp * 1000);
    return Number.isNaN(date.getTime()) ? '授权到期时间不可用' : date.toLocaleString();
  }

  function render(status) {
    if (status.remembered) rememberInput.checked = true;
    if (status.allowed) {
      const warning = status.message || (!status.remembered ? '本次授权未保存认证码，关闭软件后需要重新输入。' : '');
      show(
        '授权有效\\n授权类型：' + (status.license_mode || '在线授权') +
        '\\n到期时间：' + formatExpiry(status.expires_at) +
        (warning ? '\\n提示：' + warning : '') +
        '\\n正在打开 FaceSign…',
        'ok'
      );
      if (warning) window.setTimeout(() => window.location.replace('/'), 1800);
      else window.location.replace('/');
      return;
    }
    const lines = [status.message || '尚未激活，请输入管理员提供的认证码。'];
    if (status.remembered) lines.push('本机已保存认证码，正在等待重新验证。');
    if (status.expires_at) lines.push('上次授权到期：' + formatExpiry(status.expires_at));
    show(lines.join('\\n'), status.message ? 'error' : '');
  }

  async function refresh() {
    try {
      render(await request('/api/license/status'));
    } catch (error) {
      show('无法读取授权状态：' + error.message + '\\n请确认 FaceSign 服务正在运行。', 'error');
    }
  }

  form.addEventListener('submit', async event => {
    event.preventDefault();
    const key = keyInput.value.trim();
    if (!key) {
      show('请输入软件认证码。', 'error');
      keyInput.focus();
      return;
    }
    activateButton.disabled = true;
    show('正在连接授权网站并验证设备…');
    try {
      const status = await request('/api/license/activate', 'POST', {
        key,
        remember: rememberInput.checked
      });
      render(status);
      if (!status.allowed) show(status.message || '认证未通过，请检查认证码。', 'error');
    } catch (error) {
      show('认证失败：' + error.message, 'error');
    } finally {
      activateButton.disabled = false;
    }
  });

  forgetButton.addEventListener('click', async () => {
    if (!window.confirm('确定清除本机保存的认证码并锁定 FaceSign 吗？')) return;
    forgetButton.disabled = true;
    try {
      const status = await request('/api/license/forget', 'POST', {});
      keyInput.value = '';
      render(status);
      show(status.message || '本机认证码已清除。', 'error');
    } catch (error) {
      show('清除失败：' + error.message, 'error');
    } finally {
      forgetButton.disabled = false;
    }
  });

  refresh();
  window.setInterval(refresh, 15000);
})();
