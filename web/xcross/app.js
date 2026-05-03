import { createPlayer } from "../cube.js";

const $ = (sel) => document.querySelector(sel);

const worker = new Worker("worker.js?v=" + Date.now());

let currentScramble = null;
let player = null;
let state = "loading"; // loading | initializing | ready | working

const els = {
  warningOverlay: $("#warning-overlay"),
  btnContinue: $("#btn-continue"),
  loadingOverlay: $("#loading-overlay"),
  loadingText: $("#loading-text"),
  mainUI: $("#main-ui"),
  scrambleText: $("#scramble-text"),
  cubeContainer: $("#cube-container"),
  solutionList: $("#solution-list"),
  solutionPanel: $("#solution-panel"),
  btnScramble: $("#btn-scramble"),
  btnSolve: $("#btn-solve"),
  selSlot: $("#sel-slot"),
  selRotation: $("#sel-rotation"),
  inpMinLen: $("#inp-min-len"),
  inpMaxLen: $("#inp-max-len"),
  btnApply: $("#btn-apply"),
  slotHint: $("#slot-hint"),
  chkSlotHint: $("#chk-slot-hint"),
};

function setState(s) {
  state = s;
  const working = s === "working";
  els.btnScramble.disabled = s !== "ready" && !working;
  els.btnSolve.disabled = s !== "ready" || !currentScramble;
  els.btnApply.disabled = working;

  if (s === "confirm") {
    els.warningOverlay.classList.remove("hidden");
    els.loadingOverlay.classList.add("hidden");
    els.mainUI.classList.add("hidden");
  } else if (s === "loading" || s === "initializing") {
    els.warningOverlay.classList.add("hidden");
    els.loadingOverlay.classList.remove("hidden");
    els.mainUI.classList.add("hidden");
  } else {
    els.warningOverlay.classList.add("hidden");
    els.loadingOverlay.classList.add("hidden");
    els.mainUI.classList.remove("hidden");
  }
}

function getSettings() {
  return {
    slot: parseInt(els.selSlot.value),
    rotation: parseInt(els.selRotation.value),
    minLength: parseInt(els.inpMinLen.value),
    maxLength: parseInt(els.inpMaxLen.value),
    maxSolutions: 10,
  };
}

function updateSlotHint() {
  if (!currentScramble) {
    els.slotHint.textContent = "";
    return;
  }
  els.slotHint.textContent = els.chkSlotHint.checked
    ? `Target: ${currentScramble.slotName}`
    : "";
}

async function showScramble(data) {
  currentScramble = data;
  els.scrambleText.textContent = data.display;
  updateSlotHint();
  els.solutionList.innerHTML = "";
  els.solutionPanel.classList.add("hidden");
  els.btnSolve.disabled = false;

  player = await createPlayer(els.cubeContainer, { setupAlg: data.display });
}

function showSolutions(solutions) {
  els.solutionList.innerHTML = "";
  els.solutionPanel.classList.remove("hidden");

  if (solutions.length === 0) {
    els.solutionList.innerHTML = '<li class="solution-item"><span class="solution-moves">No solutions found</span></li>';
    return;
  }

  solutions.forEach((sol, i) => {
    const li = document.createElement("li");
    li.className = "solution-item";

    const moveCount = sol.split(" ").filter(Boolean).length;
    li.innerHTML = `<span class="solution-len">${moveCount}</span><span class="solution-moves">${sol}</span>`;

    li.addEventListener("click", async () => {
      document.querySelectorAll(".solution-item.active").forEach((el) => el.classList.remove("active"));
      li.classList.add("active");

      player = await createPlayer(els.cubeContainer, {
        setupAlg: currentScramble.display,
        alg: sol,
        controlPanel: "bottom",
      });
    });

    els.solutionList.appendChild(li);
  });
}

worker.onerror = (e) => {
  console.error("Worker uncaught error:", e.message);
  setState("ready");
};

worker.onmessage = (e) => {
  const msg = e.data;

  if (msg.type === "wasmLoaded") {
    els.loadingText.textContent = "Building tables (~15 s)...";
    setState("initializing");
    worker.postMessage({ type: "init", options: getSettings() });
    return;
  }

  if (msg.type === "ready") {
    setState("working");
    worker.postMessage({ type: "scramble" });
    return;
  }

  if (msg.type === "scramble") {
    showScramble(msg.data);
    setState("ready");
    return;
  }

  if (msg.type === "solutions") {
    showSolutions(msg.data);
    setState("ready");
    return;
  }

  if (msg.type === "error") {
    console.error("Worker error:", msg.error);
    setState("ready");
    return;
  }
};

els.btnScramble.addEventListener("click", () => {
  setState("working");
  worker.postMessage({ type: "scramble" });
});

els.btnSolve.addEventListener("click", () => {
  if (!currentScramble) return;
  setState("working");
  worker.postMessage({ type: "solve", scramble: JSON.stringify(currentScramble) });
});

els.chkSlotHint.addEventListener("change", updateSlotHint);

function applySettings() {
  if (state === "loading" || state === "confirm") return;
  setState("initializing");
  els.loadingOverlay.classList.remove("hidden");
  els.mainUI.classList.add("hidden");
  els.loadingText.textContent = "Reinitializing...";
  worker.postMessage({ type: "init", options: getSettings() });
}

els.btnApply.addEventListener("click", applySettings);

[els.selSlot, els.selRotation, els.inpMinLen, els.inpMaxLen].forEach((el) =>
  el.addEventListener("change", applySettings),
);

setState("confirm");

els.btnContinue.addEventListener("click", () => {
  setState("loading");
  els.loadingText.textContent = "Loading WASM...";
  worker.postMessage({ type: "load" });
});
