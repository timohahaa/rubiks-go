let twistyModule = null;

async function ensureTwisty() {
  if (!twistyModule) {
    twistyModule = await import("https://cdn.cubing.net/v0/js/cubing/twisty");
  }
  return twistyModule;
}

export async function createPlayer(container, { setupAlg = "", alg = "", controlPanel = "none" } = {}) {
  const { TwistyPlayer } = await ensureTwisty();
  const player = new TwistyPlayer({
    puzzle: "3x3x3",
    experimentalSetupAlg: setupAlg,
    alg: alg,
    background: "none",
    controlPanel: controlPanel,
  });
  container.innerHTML = "";
  container.appendChild(player);
  return player;
}
