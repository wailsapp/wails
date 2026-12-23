"use strict";
(async () => {
  const status = document.getElementById("status");
  try {
    const go = new Go();
    go.argv = ["clipboard-test", "-test.run", "^TestBrowserClipboard", "-test.v"];
    let exitCode = -1;
    go.exit = code => { exitCode = code; };
    const response = await fetch("clipboard-test.wasm");
    if (!response.ok) throw new Error(`Test download failed (${response.status})`);
    const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
    await go.run(instance);
    document.documentElement.dataset.testExit = String(exitCode);
    status.textContent = exitCode === 0 ? "Clipboard tests passed." : `Clipboard tests failed (${exitCode}).`;
  } catch (error) {
    document.documentElement.dataset.testExit = "1";
    status.textContent = String(error);
  }
})();
