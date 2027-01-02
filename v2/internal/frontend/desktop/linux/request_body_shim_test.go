//go:build linux

package linux

import (
	"os/exec"
	"strconv"
	"testing"
)

func TestRequestBodyShim(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is required for request body JavaScript tests")
	}
	script := `
const vm = require('vm');
const assert = require('assert');
const shim = ` + strconv.Quote(requestBodyShimJS) + `;
const base = 'wails://wails/';

// Req remembers what its body was made from, which Request itself hides.
class Req extends Request {
 constructor(input, init) {
  super(typeof input === 'string' ? new URL(input, base) : input, init);
  this.source = init && init.body != null ? init.body : input instanceof Req ? input.source : undefined;
 }
}
// Node has no ProgressEvent.
class ProgressEvent extends Event {}

// "foreign" gives the shim different constructors from the ones that made the
// bodies, as when a same-origin frame passes its own objects to this window.
function setup(foreign) {
 const env = {sent: [], fetched: null};
 let onSend;
 const firstSend = new Promise((resolve) => { onSend = resolve; });
 // Resolves once the native send() has been called.
 env.whenSent = () => bounded(firstSend, 'native send');
 env.XHR = class extends EventTarget {
  open(method) {
   if (method === 'TRACE') throw new DOMException('forbidden method', 'SecurityError');
   this.method = method; this.headers = {};
   if (this.onreadystatechange) this.onreadystatechange();
  }
  setRequestHeader(name, value) { this.headers[name] = value; }
  send(body) { env.sent.push({body, headers: this.headers}); onSend(); this.dispatchEvent(new Event('native')); }
  abort() {}
 };
 env.window = {
  location: {href: base},
  document: {baseURI: base},
  XMLHttpRequest: env.XHR,
  fetch: async (input, init) => { env.fetched = {input, init}; },
 };
 const sub = (type) => foreign ? class extends type {} : type;
 vm.runInNewContext(shim, {window: env.window, URL, Blob: sub(Blob), FormData: sub(FormData), Request: sub(Req), Response, Headers, WeakMap, DOMException, ProgressEvent});
 env.body = () => env.fetched.init && env.fetched.init.body != null ? env.fetched.init.body : env.fetched.input.source;
 env.outgoing = () => new Req(env.fetched.input, env.fetched.init);
 return env;
}

const form = () => { const f = new FormData(); f.append('note', 'spike'); f.append('file', new Blob(['abc']), 'a.bin'); return f; };
const textForm = () => { const f = new FormData(); f.append('note', 'spike'); return f; };
const unfilledForm = () => { const f = textForm(); f.append('file', new Blob([]), ''); return f; };
const blob = () => new Blob(['abc'], {type: 'text/x-probe'});
const text = (bytes) => Buffer.from(bytes).toString();
const bounded = (promise, what) => {
 let timer;
 const late = new Promise((_, reject) => { timer = setTimeout(() => reject(new Error('timed out waiting for ' + what)), 5000); });
 return Promise.race([promise, late]).finally(() => clearTimeout(timer));
};
// A Blob whose read finishes only when the test says so.
const held = (content) => {
 const body = new Blob([content]);
 let finish;
 const read = new Promise((resolve) => { finish = resolve; });
 body.arrayBuffer = () => read;
 const release = async () => {
  finish(new TextEncoder().encode(content).buffer);
  // Lets everything that was waiting for the read run first.
  await new Promise(setImmediate);
 };
 return {body, release};
};
const buffered = (bytes) => assert.equal(Object.prototype.toString.call(bytes), '[object ArrayBuffer]', 'body was not buffered');
const checkForm = (bytes, type) => {
 buffered(bytes);
 assert.ok(type.startsWith('multipart/form-data; boundary='), type);
 assert.ok(text(bytes).includes(type.split('boundary=')[1]));
 assert.ok(text(bytes).includes('filename="a.bin"') && text(bytes).includes('abc'));
};
const checkFetch = async (env) => checkForm(env.body(), env.outgoing().headers.get('content-type'));

const cases = {
 async 'fetch FormData, as it was at call time'(env) {
  const body = form();
  const done = env.window.fetch('/upload', {method: 'POST', body});
  body.append('late', 'change');
  await done;
  await checkFetch(env);
  assert.ok(!text(env.body()).includes('late'));
 },
 async 'fetch Blob'(env) {
  await env.window.fetch('/upload', {method: 'POST', body: blob()});
  buffered(env.body());
  assert.equal(text(env.body()), 'abc');
  assert.equal(env.outgoing().headers.get('content-type'), 'text/x-probe');
 },
 async 'fetch Request with FormData'(env) {
  await env.window.fetch(new Req('/upload', {method: 'POST', body: form()}));
  await checkFetch(env);
 },
 async 'fetch Request with an empty Blob'(env) {
  await env.window.fetch(new Req('/upload', {method: 'POST', body: new Blob([])}));
  buffered(env.body());
  assert.equal(env.body().byteLength, 0);
 },
 async 'relative URL follows baseURI, not location'(env) {
  env.window.location.href = 'about:srcdoc';
  await env.window.fetch('/upload', {method: 'POST', body: blob()});
  buffered(env.body());
  env.window.location.href = base;
  env.window.document.baseURI = 'https://example.com/';
  const init = {method: 'POST', body: blob()};
  await env.window.fetch('/upload', init);
  assert.strictEqual(env.fetched.init, init);
 },
 async 'init can override a Request method with GET'(env) {
  await env.window.fetch(new Req('/upload', {method: 'POST'}), {method: 'GET'});
  assert.equal(env.outgoing().method, 'GET');
 },
 async 'init is read at call time'(env) {
  const init = {method: 'POST', body: blob()};
  const done = env.window.fetch('/upload', init);
  init.method = 'PUT';
  await done;
  assert.equal(env.outgoing().method, 'POST');
 },
 async 'Request without a body gains none'(env) {
  await env.window.fetch(new Req('/upload', {method: 'POST'}));
  assert.equal(env.outgoing().body, null);
 },
 async 'text, unfilled file inputs and other schemes are left alone'(env) {
  for (const [url, body] of [['/upload', textForm()], ['/upload', unfilledForm()], ['https://example.com/upload', form()]]) {
   const init = {method: 'POST', body};
   await env.window.fetch(url, init);
   assert.strictEqual(env.fetched.init, init);
   const xhr = new env.XHR();
   xhr.open('POST', url, false);
   xhr.send(body);
   assert.strictEqual(env.sent.pop().body, body);
  }
 },
 async 'XHR FormData'(env) {
  const xhr = new env.XHR();
  xhr.open('POST', '/upload');
  xhr.send(form());
  assert.throws(() => xhr.send('again'), {name: 'InvalidStateError'});
  await env.whenSent();
  assert.equal(env.sent.length, 1);
  checkForm(env.sent[0].body, env.sent[0].headers['Content-Type']);
 },
 async 'XHR Blob keeps the caller content type'(env) {
  const xhr = new env.XHR();
  xhr.open('POST', '/upload');
  xhr.setRequestHeader('content-type', 'text/custom');
  xhr.send(blob());
  await env.whenSent();
  assert.deepEqual(env.sent[0].headers, {'content-type': 'text/custom'});
  buffered(env.sent[0].body);
 },
 async 'XHR abort while reading'(env) {
  const events = [];
  const xhr = new env.XHR();
  xhr.addEventListener('abort', () => events.push('abort'));
  xhr.addEventListener('loadend', () => events.push('loadend'));
  xhr.open('POST', '/upload');
  const read = held('old');
  xhr.send(read.body);
  xhr.abort();
  await read.release();
  assert.equal(env.sent.length, 0);
  assert.deepEqual(events, ['abort', 'loadend']);
 },
 async 'aborted fetch does not read the body'(env) {
  const body = blob();
  await env.window.fetch('/upload', {method: 'POST', body, signal: AbortSignal.abort()});
  assert.ok(env.fetched.input.signal.aborted);
  assert.equal(Object.prototype.toString.call(env.body()), '[object Blob]');
 },
 async 'fetch aborted while reading rejects at once'(env) {
  const controller = new AbortController();
  // Never closed, so reading it never finishes.
  const body = new ReadableStream();
  const done = env.window.fetch(new Req('/upload', {method: 'POST', body, duplex: 'half', signal: controller.signal}));
  controller.abort();
  await assert.rejects(bounded(done, 'the abort'), {name: 'AbortError'});
  assert.equal(env.fetched, null);
 },
 async 'fetch keeps a falsy abort reason'(env) {
  for (const reason of [0, false, '', null]) {
   const controller = new AbortController();
   // Never closed, so reading it never finishes.
   const body = new ReadableStream();
   const done = env.window.fetch(new Req('/upload', {method: 'POST', body, duplex: 'half', signal: controller.signal}));
   controller.abort(reason);
   await bounded(done.then(() => assert.fail('resolved'), (error) => assert.strictEqual(error, reason)), 'the abort');
  }
  assert.equal(env.fetched, null);
 },
 async 'XHR second send throws once the native send has started'(env) {
  for (const first of ['text', blob()]) {
   const xhr = new env.XHR();
   let sends = 0;
   let started;
   const native = new Promise((resolve) => { started = resolve; });
   xhr.addEventListener('native', () => { sends++; started(); });
   xhr.open('POST', '/upload');
   xhr.send(first);
   await bounded(native, 'native send');
   assert.throws(() => xhr.send(blob()), {name: 'InvalidStateError'});
   assert.equal(sends, 1);
   xhr.open('POST', '/upload');
   xhr.send('again');
   assert.equal(sends, 2);
  }
 },
 async 'fetch keeps the referrer and its policy'(env) {
  await env.window.fetch('/upload', {method: 'POST', body: blob(), referrer: '', referrerPolicy: 'no-referrer'});
  // Building another Request here would reset both in some Node versions.
  const outgoing = env.fetched.input;
  assert.equal(outgoing.referrer, '');
  assert.equal(outgoing.referrerPolicy, 'no-referrer');
 },
 async 'XHR send from inside open'(env) {
  const xhr = new env.XHR();
  xhr.onreadystatechange = () => xhr.send(blob());
  xhr.open('POST', '/upload');
  await env.whenSent();
  assert.equal(env.sent.length, 1);
  buffered(env.sent[0].body);
 },
 async 'XHR failed open keeps the pending send'(env) {
  const xhr = new env.XHR();
  xhr.open('POST', '/upload');
  xhr.send(blob());
  assert.throws(() => xhr.open('TRACE', '/upload'), {name: 'SecurityError'});
  await env.whenSent();
  assert.equal(env.sent.length, 1);
 },
 async 'XHR headers are closed while reading'(env) {
  const xhr = new env.XHR();
  xhr.open('POST', '/upload');
  xhr.send(blob());
  assert.throws(() => xhr.setRequestHeader('x-late', '1'), {name: 'InvalidStateError'});
  await env.whenSent();
  assert.ok(!('x-late' in env.sent[0].headers));
 },
 async 'XHR send after abort sends only the new body'(env) {
  const xhr = new env.XHR();
  xhr.open('POST', '/upload');
  const read = held('old');
  xhr.send(read.body);
  xhr.abort();
  const replacement = held('new');
  xhr.send(replacement.body);
  // The cancelled read finishes while the new body is still being read.
  await read.release();
  assert.equal(env.sent.length, 0);
  await replacement.release();
  assert.equal(env.sent.length, 1);
  assert.equal(text(env.sent[0].body), 'new');
 },
 async 'synchronous XHR with a Blob throws'(env) {
  const xhr = new env.XHR();
  xhr.open('POST', '/upload', false);
  assert.throws(() => xhr.send(blob()), {name: 'NotSupportedError'});
 },
 async 'GET ignores a Blob passed to send'(env) {
  const xhr = new env.XHR();
  xhr.open('get', '/upload', false);
  xhr.send(blob());
  assert.equal(env.sent.length, 1);
 },
};

(async () => {
 let failed = false;
 // A case that never settles lets node exit without reaching process.exit.
 process.exitCode = 1;
 for (const foreign of [false, true]) {
  for (const [name, run] of Object.entries(cases)) {
   try {
    await run(setup(foreign));
   } catch (error) {
    failed = true;
    console.log('case failed: ' + (foreign ? 'other frame: ' : '') + name + ': ' + error.message.split('\n')[0]);
   }
  }
 }
 process.exit(failed ? 1 : 0);
})();
`
	if output, err := exec.Command(node, "-e", script).CombinedOutput(); err != nil {
		t.Fatalf("request body shim: %v\n%s", err, output)
	}
}
