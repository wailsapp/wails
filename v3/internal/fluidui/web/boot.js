"use strict";

const status = document.getElementById("status");
window.fluiduiReady = () => {
  status.hidden = true;
  document.documentElement.dataset.fluiduiReady = "true";
};
window.fluiduiFailed = (message) => {
  status.hidden = false;
  status.classList.add("error");
  status.textContent = `FluidUI could not open: ${message}`;
};

(async () => {
  try {
    const go = new Go();
    const response = await fetch("fluidui.wasm");
    if (!response.ok) throw new Error(`Application download failed (${response.status})`);
    // ArrayBuffer also works on static hosts that omit application/wasm.
    const {instance} = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
    await go.run(instance);
  } catch (error) {
    window.fluiduiFailed(error.message || String(error));
  }
})();
