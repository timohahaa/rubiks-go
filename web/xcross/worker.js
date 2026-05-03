importScripts("../wasm_exec.js");

let ready = false;

async function loadWasm() {
  const go = new Go();
  const result = await WebAssembly.instantiateStreaming(fetch("xcross.wasm"), go.importObject);
  go.run(result.instance);
  ready = true;
  self.postMessage({ type: "wasmLoaded" });
}

self.onmessage = async function (e) {
  const msg = e.data;

  if (msg.type === "load") {
    try {
      await loadWasm();
    } catch (err) {
      self.postMessage({ type: "error", error: "Failed to load WASM: " + err.message });
    }
    return;
  }

  if (!ready) {
    self.postMessage({ type: "error", error: "WASM not loaded yet" });
    return;
  }

  if (msg.type === "init") {
    const res = initTrainer(msg.options);
    if (res.ok) {
      self.postMessage({ type: "ready" });
    } else {
      self.postMessage({ type: "error", error: res.error });
    }
    return;
  }

  if (msg.type === "scramble") {
    const res = generateScramble();
    if (res.ok) {
      self.postMessage({ type: "scramble", data: JSON.parse(res.data) });
    } else {
      self.postMessage({ type: "error", error: res.error });
    }
    return;
  }

  if (msg.type === "solve") {
    const res = solve(msg.scramble);
    if (res.ok) {
      self.postMessage({ type: "solutions", data: JSON.parse(res.data) });
    } else {
      self.postMessage({ type: "error", error: res.error });
    }
    return;
  }
};
