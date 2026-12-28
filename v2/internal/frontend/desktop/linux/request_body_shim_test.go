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

const sent = [];
class XHR extends EventTarget {
 open() { this.headers = {}; }
 setRequestHeader(name, value) { this.headers[name] = value; }
 send(body) { sent.push({body, headers: this.headers}); }
 abort() {}
}
// Node has no ProgressEvent.
class ProgressEvent extends Event {}
let fetched;
const base = 'wails://wails/';
class Req extends Request {
 constructor(input, init) { super(typeof input === 'string' ? new URL(input, base) : input, init); }
}
const window = {location: {href: base}, XMLHttpRequest: XHR, fetch: async (input, init) => { fetched = {input, init}; }};
vm.runInNewContext(shim, {window, URL, Blob, FormData, Response, Headers, Request: Req, WeakMap, DOMException, ProgressEvent});

const form = () => { const f = new FormData(); f.append('note', 'spike'); f.append('file', new Blob(['abc']), 'a.bin'); return f; };
const text = (bytes) => Buffer.from(bytes).toString();
const tick = () => new Promise((resolve) => setTimeout(resolve, 20));
const checkForm = (bytes, type) => {
 assert.ok(bytes instanceof ArrayBuffer, 'body was not buffered');
 assert.ok(type.startsWith('multipart/form-data; boundary='), type);
 assert.ok(text(bytes).includes(type.split('boundary=')[1]));
 assert.ok(text(bytes).includes('filename="a.bin"') && text(bytes).includes('abc'));
};

(async () => {
 const body = form();
 const done = window.fetch('/upload', {method: 'POST', body});
 body.append('late', 'change');
 await done;
 checkForm(fetched.init.body, fetched.init.headers.get('content-type'));
 assert.ok(!text(fetched.init.body).includes('late'));

 await window.fetch('/upload', {method: 'POST', body: new Blob(['abc'], {type: 'text/x-probe'})});
 assert.equal(text(fetched.init.body), 'abc');
 assert.equal(fetched.init.headers.get('content-type'), 'text/x-probe');

 await window.fetch(new Req('/upload', {method: 'POST', body: form()}));
 checkForm(await fetched.input.arrayBuffer(), fetched.input.headers.get('content-type'));

 const external = {method: 'POST', body: form()};
 await window.fetch('https://example.com/upload', external);
 assert.strictEqual(fetched.init, external);

 let xhr = new XHR();
 xhr.open('POST', '/upload');
 xhr.send(form());
 assert.throws(() => xhr.send('again'), {name: 'InvalidStateError'});
 await tick();
 assert.equal(sent.length, 1);
 checkForm(sent[0].body, sent[0].headers['Content-Type']);

 xhr.open('POST', '/upload');
 xhr.setRequestHeader('content-type', 'text/custom');
 xhr.send(new Blob(['abc'], {type: 'text/x-probe'}));
 await tick();
 assert.deepEqual(sent[1].headers, {'content-type': 'text/custom'});
 assert.equal(text(sent[1].body), 'abc');

 const events = [];
 xhr = new XHR();
 xhr.addEventListener('abort', () => events.push('abort'));
 xhr.addEventListener('loadend', () => events.push('loadend'));
 xhr.open('POST', '/upload');
 xhr.send(form());
 xhr.abort();
 await tick();
 assert.equal(sent.length, 2);
 assert.deepEqual(events, ['abort', 'loadend']);

 xhr.open('POST', '/upload', false);
 assert.throws(() => xhr.send(form()), {name: 'NotSupportedError'});

 const untouched = form();
 xhr.open('POST', 'https://example.com/upload');
 xhr.send(untouched);
 assert.strictEqual(sent[2].body, untouched);
})().catch((error) => { console.error(error); process.exit(1); });
`
	if output, err := exec.Command(node, "-e", script).CombinedOutput(); err != nil {
		t.Fatalf("request body shim: %v\n%s", err, output)
	}
}
