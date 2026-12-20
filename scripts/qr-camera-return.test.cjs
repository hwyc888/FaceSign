const test = require('node:test');
const assert = require('node:assert/strict');
const vm = require('node:vm');
const fs = require('node:fs');
const path = require('node:path');
const source = fs.readFileSync(path.join(__dirname, '../internal/web/assets/js/qr.js'), 'utf8');

function setup(open, scanning, release = Promise.resolve()) {
  const calls = [];
  const desk = {hidden:true};
  const scan = {checked:scanning};
  const page = {active:true};
  const context = vm.createContext({
    desk, top:{}, timer:null, revision:0, clearTimeout, console,
    cameraOpen:open, checkinAutoStartPromise:null, request() {}, $$:()=>[],
    $:id=>id==='#autoScan' ? scan : {classList:{contains:()=>id==='#page-checkin' && page.active}},
    stopAutoRecognition(){scan.checked=false;},
    async stopCamera(){calls.push('release');context.cameraOpen=false;await release;},
    async startCamera(){calls.push('camera');context.cameraOpen=true;},
    async setAutoRecognitionEnabled(){calls.push('scan');scan.checked=true;context.cameraOpen=true;},
    async enterCheckinPageAutoStart(){calls.push('settings');}
  });
  context.window=context;
  const start=source.indexOf('  let cameraTransition');
  const end=source.indexOf(`  $('[data-view="qr"]').onclick`,start);
  assert.ok(start>=0 && end>start);
  vm.runInContext(source.slice(start,end),context);
  return {mode:context.qrMode,calls,page};
}

test('return waits for camera release and restores auto scan once',async()=>{
  let finish;
  const {mode,calls}=setup(true,true,new Promise(resolve=>{finish=resolve;}));
  mode(true);const back=mode(false);mode(false);
  await new Promise(resolve=>setImmediate(resolve));
  assert.deepEqual(calls,['release']);
  finish();await back;
  assert.deepEqual(calls,['release','scan']);
});
test('manual camera stays manual; closed camera respects startup preferences',async()=>{
  for(const open of [true,false]){
    const {mode,calls}=setup(open,false);mode(true);await mode(false);
    assert.deepEqual(calls,open?['release','camera']:['settings']);
  }
});
test('rapid QR toggles do not duplicate starts',async()=>{
  const {mode,calls}=setup(true,true);mode(true);mode(false);mode(true);await mode(false);
  assert.deepEqual(calls,['release','scan']);
});
test('leaving check-in before release finishes cancels restoration',async()=>{
  const {mode,calls,page}=setup(true,true);mode(true);await new Promise(resolve=>setImmediate(resolve));
  const back=mode(false);page.active=false;await back;assert.deepEqual(calls,['release']);
});
