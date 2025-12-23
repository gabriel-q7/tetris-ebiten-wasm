// Minimal WASM bootstrap.
// Requires wasm_exec.js (from Go) and web/main.wasm (built by Makefile).

(async () => {
  const status = document.getElementById("status");
  if (!("WebAssembly" in window)) {
    status.textContent = "WebAssembly is not supported in this browser.";
    return;
  }

  const go = new Go();

  try {
    const resp = await fetch("/main.wasm");
    if (!resp.ok) throw new Error(`Failed to fetch /main.wasm: ${resp.status} ${resp.statusText}`);
    const bytes = await resp.arrayBuffer();
    const result = await WebAssembly.instantiate(bytes, go.importObject);

    status.textContent = "Running!";
    await go.run(result.instance);
  } catch (err) {
    console.error(err);
    status.textContent = "Error: " + err.message;
  }
})();
