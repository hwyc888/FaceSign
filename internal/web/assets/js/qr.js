(() => {
  const desk = $('#qrDesk'), form = $('#qrSetup'), fields = form.elements;
  const select = fields.namedItem('class'), top = $('#checkinSeatClass');
  let session, timer, revision = 0, image = '';
  const clock = date => `${String(date.getHours()).padStart(2,'0')}:${String(date.getMinutes()).padStart(2,'0')}`;
  const text = (id,value) => { $(id).textContent = value; };
  function preview() {
    const minutes = input => input.valueAsNumber / 60000;
    const normal = minutes(fields.late)-minutes(fields.start), late = minutes(fields.end)-minutes(fields.late);
    const valid = normal > 0 && late >= 0;
    $('#qrTimeline').style.setProperty('--normal', valid ? `${100*normal/(normal+late)}%` : '0%');
    text('#qrDuration',valid ? `正常 ${normal} 分钟 · 迟到 ${late} 分钟` : '开始时间应早于迟到时间，截止不得早于迟到时间');
    text('#qrName',select.value || '请选择班级');
    text('#qrHint',fields.live.checked ? '扫码后在手机上完成人脸活体核验' : '扫码后在手机上完成人脸比对');
    text('#qrPeriod',`每 ${fields.interval.value} 秒换码`);
    text('#qrStart',new Date(`${fields.day.value}T${fields.start.value}`)>new Date() ? `保存并于 ${fields.start.value} 开始` : '立即开始签到');
  }
  function defaults() {
    const c = classesCache.find(item => item.name === select.value);
    fields.late.value = c?.late_after || clock(new Date(Date.now()+15*60000));
    fields.end.value = c?.deadline || clock(new Date(Date.now()+30*60000));
    preview();
  }
  function setup() {
    form.hidden = false;
    $('#qrStats').hidden = true;
    select.replaceChildren(...classesCache.map(c => new Option(`${c.name} · ${c.student_count} 人`,c.name)));
    if (top.value) select.value = top.value;
    fields.day.value = today(); fields.start.value = clock(new Date());
    fields.live.checked = true;
    fields.live.disabled = !(currentUser?.is_admin && appSettingsCache.disable_liveness_detection);
    defaults();
  }
  function render(data) {
    session=data;
    const config=data.config, active=!!data.running;
    top.disabled=!!data.open;
    $('#qrEdit').disabled=!!data.open;
    $('#qrRotate').disabled=!active; $('#qrEnd').disabled=!data.open;
    $('#qrCode').hidden=!active; $('#qrBlank').hidden=active;
    if (image !== data.png) {
      image=data.png;
      if (image) $('#qrCode').src='data:image/png;base64,'+image;
      else $('#qrCode').removeAttribute('src');
    }
    text('#qrState',active?'签到中':'待开始');
    text('#qrSeconds',active?data.seconds:'—');
    $('#qrRing').style.setProperty('--remaining',active?`${360*data.seconds/config.interval}deg`:'0deg');
    if (!data.open) {text('#qrBlank','请先设置签到时段');setup();return;}
    form.hidden=true; $('#qrStats').hidden=false;
    if (top.value!==config.class) top.value=config.class;
    text('#qrBlank',`${config.day} ${config.start} 开始`);
    text('#qrName',config.class);
    text('#qrHint',config.live?'扫码后在手机上完成人脸活体核验':'扫码后在手机上完成人脸比对');
    text('#qrPeriod',`每 ${config.interval} 秒换码 · ${config.end} 截止`);
    const records=data.records||[], count=records.length;
    text('#qrCount',count); text('#qrTotal',`/ ${data.total} 人`);
    text('#qrRate',`${data.total?(100*count/data.total).toFixed(1):0}%`);
    $('#qrProgress').max=data.total||1; $('#qrProgress').value=count;
    text('#qrPending',`已签到 ${count} 人　待签到 ${Math.max(0,data.total-count)} 人　核验请求 ${data.pending}`);
    text('#qrRule',`${config.live?'活体检测已开启':'仅人脸比对'} · ${config.late} 起记为迟到`);
    $('#qrRows').innerHTML=records.slice().reverse().map(row=>`<div><strong>${esc(row.name)}</strong><span>${row.seat?row.seat+' 号':'未编排'}</span><time>${esc(row.time)}</time><b>${row.late?'迟到签到':'签到成功'}</b></div>`).join('') || '<p>暂无扫码签到记录</p>';
  }
  async function request(action,config) {
    clearTimeout(timer);
    const generation=++revision;
    try {
      const data=await api('/api/qr-session',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({action,config})});
      if (generation!==revision) return;
      render(data);
      if (action==='start'||action==='end') loadCheckinSeatBoard();
      if (data.open) {
        const delay = data.running ? Math.min(1000, Math.max(20, data.remaining_ms ?? 1000)) : 1000;
        timer = setTimeout(() => request('status'), delay);
      }
    } catch(error) {
      if (generation!==revision) return;
      if (action==='status') {
        $('#qrCode').hidden=true; $('#qrBlank').hidden=false;
        text('#qrBlank','连接中断，正在重试');
        timer=setTimeout(()=>request('status'),4000);
      } else {
        toast(error.message);
        if(session?.open || error.status===409) timer=setTimeout(()=>request('status'),1000);
      }
    }
  }
  $('#qrChoices').onclick=e=>{
    const value=e.target.dataset.period;if(value===undefined)return;
    $$('[data-period]').forEach(el=>el.setAttribute('aria-pressed',el===e.target));
    fields.interval.hidden=value!=='0';
    if(value!=='0') fields.interval.value=value; else { fields.interval.focus(); fields.interval.select(); }
    preview();
  };
  form.oninput=preview;select.onchange=defaults;$('#qrDefaults').onclick=defaults;
  form.onreset=e=>{e.preventDefault();$('[data-view="camera"]').click();};
  form.onsubmit=async e=>{
    e.preventDefault();$('#qrStart').disabled=true;
    const config=Object.fromEntries(new FormData(form));config.live=fields.live.checked;config.interval=Number(config.interval);
    await request('start',config);$('#qrStart').disabled=false;
  };
  $('#qrEdit').onclick=setup;
  $('#qrHistory').onclick=()=>showPage('attendance');
  $('#qrRotate').onclick=()=>request('rotate');
  $('#qrEnd').onclick=async()=>{if(await showConfirmDialog('结束后现有二维码和核验请求将失效，已签到记录保留。',{title:'结束本场签到',confirmText:'结束签到'}))request('end');};
  $('#qrFull').onclick=async()=>{
    try {if(document.fullscreenElement)await document.exitFullscreen();else await $('#qrStage').requestFullscreen();}catch{toast('浏览器不支持全屏');}
  };
  document.addEventListener('fullscreenchange',()=>text('#qrFull',document.fullscreenElement===$('#qrStage')?'退出全屏':'全屏投放'));
  const onClass=()=>{if(!desk.hidden&&!session?.open){select.value=top.value;defaults();}};
  top.addEventListener('change',onClass);
  let cameraTransition = Promise.resolve();
  let resumeCamera = false, resumeScan = false, restoring = false, transitionID = 0;
  const inCheckin = () => $('#page-checkin').classList.contains('active') && !$('#appShell').classList.contains('hidden');
  window.qrMode=enabled=>{
    if (enabled === !desk.hidden) return cameraTransition;
    const id = ++transitionID;
    desk.hidden=!enabled;clearTimeout(timer);revision++;top.disabled=false;
    if (!enabled) {
      if (!inCheckin()) { restoring = false; return cameraTransition; }
      restoring = true;
      cameraTransition = cameraTransition.then(async () => {
        if (id !== transitionID || !desk.hidden || !inCheckin()) return;
        if (resumeScan) await setAutoRecognitionEnabled(true);
        else if (resumeCamera) await startCamera();
        else await enterCheckinPageAutoStart();
      }).catch(error => console.warn('restore check-in camera failed', error))
        .finally(() => { if (id === transitionID) restoring = false; });
      return cameraTransition;
    }
    if (!restoring) {
      resumeCamera = cameraOpen;
      resumeScan = $('#autoScan').checked;
    }
    stopAutoRecognition();
    cameraTransition = cameraTransition.then(async () => {
      // Finish any pending startup before releasing the device. Returning waits for release.
      await checkinAutoStartPromise;
      if (cameraOpen && inCheckin()) await stopCamera();
    }).catch(error => console.warn('release check-in camera failed', error));
    $$('[data-view]').forEach(el=>el.setAttribute('aria-pressed',el.dataset.view==='qr'));
    request('status');
  };
  $('[data-view="qr"]').onclick=()=>window.qrMode(true);
  const visibility=new MutationObserver(()=>{if(!$('#page-checkin').classList.contains('active')||$('#appShell').classList.contains('hidden')){
    if(!desk.hidden){window.qrMode(false);$('[data-view="camera"]').click();$('#qrRows').replaceChildren();$('#qrCode').removeAttribute('src');image='';session=null;}
  }});
  for(const target of [$('#page-checkin'),$('#appShell')]) visibility.observe(target,{attributes:true,attributeFilter:['class']});
})();
