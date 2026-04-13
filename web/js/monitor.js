import { api } from "./api.js";
import { renderLayout } from "./nav.js";
import { el, escapeHTML, formatBytes, pushTrendValue, renderSparkline } from "./utils.js";

await renderLayout();

const hostSelect = el("#monitorHostSelect");
const mountSelect = el("#monitorMountSelect");
const ifaceSelect = el("#monitorIfaceSelect");
const gpuSection = el("#gpuSection");
const gpuCards = el("#gpuCards");
const cpuHistory = new Map();
const memoryHistory = new Map();

async function initHosts() {
  const hosts = await api.hosts();
  hostSelect.innerHTML = hosts.map((host) => `<option value="${host.id}">${escapeHTML(host.name)}</option>`).join("");
}

async function loadMetrics() {
  try {
    const mount = mountSelect.value || "/";
    const iface = ifaceSelect.value || "";
    const data = await api.metrics(hostSelect.value, mount, iface);
    syncMetricsSelectors(data, mount, iface);
    const historyKey = hostSelect.value;
    const cpuTrend = pushTrendValue(cpuHistory, historyKey, data.cpuPercent);
    const memoryPercent = data.memoryTotal ? (data.memoryUsed / data.memoryTotal) * 100 : 0;
    const memoryTrend = pushTrendValue(memoryHistory, historyKey, memoryPercent);
    el("#metricCards").innerHTML = `
      <article class="metric-card">
        <span class="muted">CPU 使用率</span>
        <strong>${escapeHTML(`${data.cpuPercent}%`)}</strong>
        <div class="metric-card-chart">
          ${renderSparkline(cpuTrend, { min: 0, max: 100, stroke: "#0f6cbd", fill: "rgba(15, 108, 189, 0.12)" })}
          <span class="metric-card-chart-label">最近 ${cpuTrend.length} 次</span>
        </div>
      </article>
      <article class="metric-card">
        <span class="muted">内存使用</span>
        <strong>${escapeHTML(`${formatBytes(data.memoryUsed)} / ${formatBytes(data.memoryTotal)}`)}</strong>
        <div class="metric-card-chart">
          ${renderSparkline(memoryTrend, { min: 0, max: 100, stroke: "#c26a00", fill: "rgba(194, 106, 0, 0.12)" })}
          <span class="metric-card-chart-label">最近 ${memoryTrend.length} 次</span>
        </div>
      </article>
      <article class="metric-card">
        <div class="metric-card-head">
          <span class="muted">磁盘使用</span>
          <div class="metric-card-control" id="monitorDiskMountSlot"></div>
        </div>
        <strong>${escapeHTML(`${formatBytes(data.diskUsed)} / ${formatBytes(data.diskTotal)}`)}</strong>
      </article>
      <article class="metric-card">
        <div class="metric-card-head">
          <span class="muted">网卡流量</span>
          <div class="metric-card-control" id="monitorIfaceSlot"></div>
        </div>
        <div class="metric-card-dual">
          <div class="metric-card-dual-line">
            <span class="metric-card-dual-label">下载</span>
            <strong class="metric-card-strong-inline">${escapeHTML(`${formatBytes(data.netRxRate)}/s`)}</strong>
          </div>
          <div class="metric-card-dual-line">
            <span class="metric-card-dual-label">上传</span>
            <strong class="metric-card-strong-inline">${escapeHTML(`${formatBytes(data.netTxRate)}/s`)}</strong>
          </div>
        </div>
      </article>
      <article class="metric-card">
        <span class="muted">登录用户</span>
        <strong>${escapeHTML(data.users?.join(", ") || "暂未采集")}</strong>
      </article>
    `;
    el("#monitorDiskMountSlot")?.appendChild(mountSelect);
    el("#monitorIfaceSlot")?.appendChild(ifaceSelect);
    renderGPUCards(data.gpus || []);
  } catch (error) {
    el("#metricCards").innerHTML = `<article class="metric-card"><span class="muted">监控</span><strong>${escapeHTML(error.message)}</strong></article>`;
    renderGPUCards([]);
  }
}

function renderGPUCards(gpus) {
  if (!gpus.length) {
    gpuSection.hidden = true;
    gpuCards.innerHTML = "";
    return;
  }

  gpuSection.hidden = false;
  gpuCards.innerHTML = gpus
    .map(
      (gpu, index) => `
        <article class="metric-card">
          <span class="muted">GPU ${index} · ${escapeHTML(gpu.name || "NVIDIA")}</span>
          <div class="gpu-metric-stack">
            <div class="gpu-metric-line gpu-metric-util">Util ${escapeHTML(String(gpu.utilizationGpu ?? 0))}%</div>
            <div class="gpu-metric-line gpu-metric-memory">显存 ${escapeHTML(formatBytes(gpu.memoryUsed))} / ${escapeHTML(formatBytes(gpu.memoryTotal))}</div>
          </div>
        </article>
      `,
    )
    .join("");
}

function syncMetricsSelectors(data, mount, iface) {
  const mounts = data.availableMountPaths?.length ? data.availableMountPaths : [mount || "/"];
  const ifaces = data.availableInterfaces?.length ? data.availableInterfaces : [];

  mountSelect.innerHTML = mounts
    .map((item) => `<option value="${escapeHTML(item)}" ${item === (data.mountPath || mount) ? "selected" : ""}>磁盘 ${escapeHTML(item)}</option>`)
    .join("");

  ifaceSelect.innerHTML = ifaces.length
    ? ifaces
        .map((item) => `<option value="${escapeHTML(item)}" ${item === (data.netInterface || iface) ? "selected" : ""}>网卡 ${escapeHTML(item)}</option>`)
        .join("")
    : `<option value="">无可用网卡</option>`;
}

el("#loadMetricsBtn").addEventListener("click", loadMetrics);
mountSelect.addEventListener("change", loadMetrics);
ifaceSelect.addEventListener("change", loadMetrics);
hostSelect.addEventListener("change", loadMetrics);
await initHosts();
await loadMetrics();
