import { api } from "./api.js";
import { renderLayout } from "./nav.js";
import { el, escapeHTML } from "./utils.js";

await renderLayout();

const hostSelect = el("#tunnelHostSelect");
const directionSelect = el("#tunnelDirectionSelect");
const listenLabel = el("#tunnelListenLabel");
const targetLabel = el("#tunnelTargetLabel");
const nameInput = el("#tunnelNameInput");
const listenInput = el("#tunnelListenAddrInput");
const targetInput = el("#tunnelTargetAddrInput");
const warningEl = el("#tunnelWarning");
const statusEl = el("#tunnelStatusText");
const directionHintEl = el("#tunnelDirectionHint");
const createBtn = el("#createTunnelBtn");
const tunnelListEl = el("#tunnelList");

async function initHosts() {
  const hosts = await api.hosts();
  hostSelect.innerHTML = hosts.map((host) => `<option value="${host.id}">${escapeHTML(host.name)}</option>`).join("");
}

function updateDirectionUI() {
  const isRemote = directionSelect.value === "remote";
  directionHintEl.textContent = isRemote
    ? "远端机器监听 listenAddr，流量再转到你这台电脑的 targetAddr"
    : "你这台电脑监听 listenAddr，流量再转到远端机器的 targetAddr";
  listenLabel.textContent = isRemote ? "远端监听地址" : "本地监听地址";
  targetLabel.textContent = isRemote ? "本地目标地址" : "远端目标地址";
  listenInput.value = isRemote ? "127.0.0.1:8080" : "127.0.0.1:8080";
  targetInput.value = isRemote ? "127.0.0.1:80" : "127.0.0.1:80";
  nameInput.placeholder = isRemote ? "比如：远端监听 8080 -> 本地 80" : "比如：本地监听 8080 -> 远端 80";
  updateWarning();
}

function needsRemoteGatewayPortsWarning() {
  if (directionSelect.value !== "remote") {
    return false;
  }
  const value = listenInput.value.trim();
  return value.startsWith("0.0.0.0:") || value.startsWith("[::]:") || value.startsWith(":::") || value === "0.0.0.0";
}

function updateWarning() {
  const warnings = [];
  if (needsRemoteGatewayPortsWarning()) {
    warnings.push("远端监听 0.0.0.0 需要在 sshd_config 开启 GatewayPorts yes 或 clientspecified，并重启 sshd。");
  }
  if (!warnings.length) {
    warningEl.hidden = true;
    warningEl.textContent = "";
    return;
  }
  warningEl.hidden = false;
  warningEl.textContent = warnings.join("\n");
}

function applyTemplate(button) {
  directionSelect.value = button.dataset.template || "local";
  updateDirectionUI();
  nameInput.value = button.dataset.name || "";
  listenInput.value = button.dataset.listen || "";
  targetInput.value = button.dataset.target || "";
  updateWarning();
  statusEl.textContent = "已把例子填入表单，你可以直接点“新建隧道”。";
  createBtn.scrollIntoView({ behavior: "smooth", block: "center" });
}

async function loadTunnels() {
  const tunnels = await api.tunnels();
  if (!tunnels.length) {
    tunnelListEl.innerHTML = `<div class="list-card">当前还没有活动隧道。你可以在上面新建本地映射到远端，或者远端映射到本地。</div>`;
    return;
  }

  tunnelListEl.innerHTML = tunnels
    .map(
      (tunnel) => `
        <article class="list-card tunnel-card">
          <div class="tunnel-card-head">
            <div>
              <strong>${escapeHTML(tunnel.name || "未命名隧道")}</strong>
              <p class="muted">${escapeHTML(tunnel.hostId)} · ${tunnel.direction === "remote" ? "远端监听 -> 本地目标 (-R)" : "本地监听 -> 远端目标 (-L)"} · ${escapeHTML(tunnel.status)}</p>
            </div>
            <button class="ghost-button" data-close="${escapeHTML(tunnel.id)}">关闭</button>
          </div>
          <div class="tunnel-card-route">${escapeHTML(tunnel.listenAddr)} -> ${escapeHTML(tunnel.targetAddr)}</div>
          ${tunnel.warning ? `<div class="tunnel-card-warning">${escapeHTML(tunnel.warning)}</div>` : ""}
        </article>
      `,
    )
    .join("");

  tunnelListEl.querySelectorAll("[data-close]").forEach((button) => {
    button.addEventListener("click", async () => {
      try {
        statusEl.textContent = `正在关闭隧道 ${button.dataset.close} ...`;
        await api.closeTunnel(button.dataset.close);
        statusEl.textContent = "隧道已关闭";
        await loadTunnels();
      } catch (error) {
        statusEl.textContent = error.message;
      }
    });
  });
}

async function createTunnel() {
  try {
    createBtn.disabled = true;
    statusEl.textContent = "正在创建隧道...";
    await api.createTunnel({
      hostId: hostSelect.value,
      direction: directionSelect.value,
      name: nameInput.value.trim(),
      listenAddr: listenInput.value.trim(),
      targetAddr: targetInput.value.trim(),
    });
    statusEl.textContent = "隧道已创建";
    await loadTunnels();
  } catch (error) {
    statusEl.textContent = error.message;
  } finally {
    createBtn.disabled = false;
  }
}

directionSelect.addEventListener("change", updateDirectionUI);
listenInput.addEventListener("input", updateWarning);
createBtn.addEventListener("click", createTunnel);
document.querySelectorAll("[data-template]").forEach((button) => {
  button.addEventListener("click", () => applyTemplate(button));
});

try {
  await initHosts();
  updateDirectionUI();
  await loadTunnels();
} finally {
  document.body.classList.add("page-data-ready");
}
