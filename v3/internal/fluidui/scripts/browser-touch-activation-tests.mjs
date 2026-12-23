// Engine-backed protocol controls. Observations never grant user activation.
import {createServer} from 'node:http';
import {readFile, writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
import {pathToFileURL} from 'node:url';

if (!process.env.PLAYWRIGHT_MODULE || !process.env.CHROME_BIN || !process.argv[2]) {
  throw new Error('Set PLAYWRIGHT_MODULE and CHROME_BIN; pass the prepared test output directory');
}
const {chromium} = await import(pathToFileURL(process.env.PLAYWRIGHT_MODULE).href);
const root = resolve(process.argv[2]);
const html = `<!doctype html><script>
window.audit={logs:[],done:false};const originalLog=console.log;
console.log=(...args)=>{audit.logs.push(args.join(' '));originalLog(...args)};
</script><script src='/wasm_exec.js'></script><script>
const go=new Go();go.argv=['touch-controls','-test.run','TestTrustedBrowser','-test.v'];
go.exit=code=>{audit.code=code;audit.done=true};
WebAssembly.instantiateStreaming(fetch('/touch-controls.test.wasm'),go.importObject)
.then(result=>go.run(result.instance)).catch(error=>{audit.error=String(error);audit.done=true});
</script>`;
const server = createServer(async (request, response) => {
  try {
    if (request.url === '/') {
      response.setHeader('content-type', 'text/html'); response.end(html); return;
    }
    const files = {'/wasm_exec.js': 'wasm_exec.js', '/touch-controls.test.wasm': 'touch-controls.test.wasm'};
    const file = files[request.url];
    if (!file) { response.writeHead(404).end(); return; }
    response.setHeader('content-type', file.endsWith('.wasm') ? 'application/wasm' : 'application/javascript');
    response.end(await readFile(resolve(root, file)));
  } catch (error) { response.writeHead(500).end(String(error)); }
});
await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
let browser;
try {
  browser = await chromium.launch({executablePath: process.env.CHROME_BIN, headless: true,
    args: ['--use-angle=swiftshader', '--enable-unsafe-swiftshader', '--no-sandbox']});
  const page = await browser.newPage({hasTouch: true, isMobile: true});
  await page.goto(`http://127.0.0.1:${server.address().port}`);
  const cdp = await page.context().newCDPSession(page);
  let result;
  const deadline = Date.now() + 60000;
  do {
    // Playwright evaluation/wait helpers can grant transient activation, hiding
    // deferred-editor bugs. This is deliberately a read-only protocol query.
    const value = await cdp.send('Runtime.evaluate', {expression: 'JSON.stringify(window.audit)',
      returnByValue: true, userGesture: false});
    result = JSON.parse(value.result.value);
    if (result.done) break;
    await new Promise(resolve => setTimeout(resolve, 100));
  } while (Date.now() < deadline);
  await writeFile(resolve(root, 'result.json'), JSON.stringify(result, null, 2));
  if (!result.done || result.code !== 0) throw new Error(JSON.stringify(result));
  console.log(`Browser touch controls passed (${result.logs.filter(line => line.startsWith('=== RUN')).length} cases)`);
} finally {
  await browser?.close();
  await new Promise(resolve => server.close(resolve));
}
