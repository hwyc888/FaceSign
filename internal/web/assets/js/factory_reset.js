const factoryResetOpenButton = $('#openFactoryReset');
const factoryResetForm = $('#factoryResetForm');

if (factoryResetOpenButton && factoryResetForm) {
  $('[data-close="factoryResetModal"]').forEach(button => {
    button.addEventListener('click', () => closeModal('factoryResetModal'));
  });

  factoryResetOpenButton.addEventListener('click', () => {
    factoryResetForm.reset();
    $('#factoryResetError').classList.add('hidden');
    $('#factoryResetError').textContent = '';
    openModal('factoryResetModal');
    $('#factoryResetPassword').focus();
  });

  factoryResetForm.addEventListener('submit', async event => {
    event.preventDefault();
    const error = $('#factoryResetError');
    const button = $('#confirmFactoryReset');
    const password = $('#factoryResetPassword').value;
    const confirmation = $('#factoryResetPhrase').value.trim();

    if (!currentUser || !currentUser.is_primary_admin) {
      error.textContent = '只有首个管理员可以恢复出厂设置。';
      error.classList.remove('hidden');
      return;
    }
    if (confirmation !== '恢复出厂设置') {
      error.textContent = '确认文字不正确，请完整输入“恢复出厂设置”。';
      error.classList.remove('hidden');
      return;
    }
    if (!password) {
      error.textContent = '请输入首个管理员当前密码。';
      error.classList.remove('hidden');
      return;
    }

    error.textContent = '';
    error.classList.add('hidden');
    button.disabled = true;
    factoryResetOpenButton.disabled = true;
    try {
      await api('/api/factory-reset', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({password, confirmation})
      });

      if (typeof stopAutoRecognition === 'function') stopAutoRecognition();
      if (typeof stopCamera === 'function') {
        try { await stopCamera(); } catch (_) {}
      }
      if (typeof stopFaceCompareCamera === 'function') {
        try { await stopFaceCompareCamera(); } catch (_) {}
      }
      currentUser = null;
      authAppStarted = false;
      closeModal('factoryResetModal');
      toast('已恢复出厂默认，正在返回首次管理员初始化');
      window.location.reload();
    } catch (err) {
      error.textContent = err.message || '恢复出厂设置失败，请检查服务状态。';
      error.classList.remove('hidden');
      toast(error.message || '恢复出厂设置失败');
    } finally {
      button.disabled = false;
      factoryResetOpenButton.disabled = false;
    }
  });
}
