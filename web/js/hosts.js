import { api } from "./api.js";
import { renderLayout } from "./nav.js";
import { el, escapeHTML } from "./utils.js";

await renderLayout();

async function load() {
  const hosts = await api.hosts();
  const list = el("#hostList");
  const detail = el("#hostDetail");

  list.innerHTML = hosts
    .map(
      (host) => `
        <article class="host-card">
          <strong>${escapeHTML(host.name)}</strong>
          <p class="muted">${escapeHTML(host.user)}@${escapeHTML(host.host)}:${host.port}</p>
          <p class="muted">${escapeHTML(host.remark || "未填写备注")}</p>
          <button data-host="${escapeHTML(host.id)}">探测能力</button>
        </article>
      `,
    )
    .join("");

  detail.innerHTML = `<p class="muted">点击左侧按钮，查看远端是否具备 Python3、Docker、nvidia-smi 等能力。</p>`;

  list.querySelectorAll("button").forEach((button) => {
    button.addEventListener("click", async () => {
      detail.innerHTML = `<p class="muted">正在探测 ${button.dataset.host} ...</p>`;
      try {
        const capability = await api.hostCapabilities(button.dataset.host);
        detail.innerHTML = `
          <span class="status-chip">${capability.message}</span>
          <div class="list-card">平台：${escapeHTML(capability.remotePlatform || "未知")}</div>
          <div class="list-card">Python3：${capability.python3 ? "可用" : "不可用"}</div>
          <div class="list-card">Docker：${capability.docker ? "可用" : "不可用"}</div>
          <div class="list-card">nvidia-smi：${capability.nvidiaSmi ? "可用" : "不可用"}</div>
        `;
      } catch (error) {
        detail.innerHTML = `<div class="list-card">探测失败：${escapeHTML(error.message)}</div>`;
      }
    });
  });
}

el("#refreshHostsBtn").addEventListener("click", load);
await load();
