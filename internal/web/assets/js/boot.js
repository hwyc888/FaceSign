function updateCheckinClock() {
  const clock = $('#checkinClock');
  if (!clock) return;
  const now = new Date();
  const pad = value => String(value).padStart(2, '0');
  clock.textContent = `${pad(now.getHours())}:${pad(now.getMinutes())}:${pad(now.getSeconds())}`;
}

updateCheckinClock();
window.setInterval(updateCheckinClock, 1000);

function startAuthenticatedApp() {
  loadCameraConfigs().catch(() => {});
  loadRecognitionStats().catch(() => {});
  enterCheckinPageAutoStart();
  $('#attendanceDay').value = today();
  updateCameraControls();
  loadHealth();
  loadClasses().then(classesLoaded => {
    loadStudents();
    if (classesLoaded && typeof loadCheckinSeatBoard === 'function') loadCheckinSeatBoard();
  });
  loadAttendance();
}

initializeAuth().catch(error => {
  const message = $('#authError');
  if (message) message.textContent = error.message || '无法连接 FaceSign 服务';
});
