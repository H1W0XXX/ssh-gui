import { api } from "./api.js";
import { renderLayout } from "./nav.js";
import { connectTerminalStream } from "./sse.js";
import { el, escapeHTML, formatBytes, pushTrendValue, renderSparkline } from "./utils.js";

await renderLayout();

const hostSelect = el("#terminalHostSelect");
const pasteModeSelect = el("#pasteModeSelect");
const highlightToggle = el("#terminalHighlightToggle");
const tabsEl = el("#terminalTabs");
const stage = el("#terminalStage");
const frame = el("#terminalFrame");
const metricsEl = el("#terminalMetrics");
const gpuSection = el("#terminalGpuSection");
const gpuMetricsEl = el("#terminalGpuMetrics");
const mountSelect = el("#terminalMountSelect");
const ifaceSelect = el("#terminalIfaceSelect");
const reloadMetricsBtn = el("#reloadTerminalMetricsBtn");
const filePaneHostLabel = el("#filePaneHostLabel");
const filePathInput = el("#filePathInput");
const fileFavoritePaths = el("#fileFavoritePaths");
const openDirBtn = el("#openDirBtn");
const upDirBtn = el("#upDirBtn");
const uploadFileBtn = el("#uploadFileBtn");
const uploadFolderBtn = el("#uploadFolderBtn");
const uploadFilesInput = el("#uploadFilesInput");
const uploadFolderInput = el("#uploadFolderInput");
const fileTransferStatus = el("#fileTransferStatus");
const fileEntries = el("#fileEntries");
const filePreview = el("#filePreview");
const downloadSelectedBtn = el("#downloadSelectedBtn");

const sessions = new Map();
const cpuHistory = new Map();
const memoryHistory = new Map();
let activeSessionId = null;
let metricsTimer = null;
let selectedEntry = null;
let currentEntries = [];
let loadDirectorySeq = 0;
const favoritePathCandidates = ["/mnt/data", "/mnt/raid"];
const favoritePathCache = new Map();

function buildTerminalTheme() {
  return {
    background: "#16222f",
    foreground: "#e6f0fb",
    cursor: "#7ea8ff",
    selectionBackground: "rgba(126, 168, 255, 0.28)",
  };
}

function applyTerminalTheme() {
  sessions.forEach((session) => {
    session.term.options.theme = buildTerminalTheme();
    session.term.refresh(0, Math.max(session.term.rows - 1, 0));
  });
}

pasteModeSelect.value = localStorage.getItem("terminalPasteMode") || "right";
pasteModeSelect.addEventListener("change", () => {
  localStorage.setItem("terminalPasteMode", pasteModeSelect.value);
});
highlightToggle.checked = localStorage.getItem("terminalSmartHighlight") !== "false";
highlightToggle.addEventListener("change", () => {
  localStorage.setItem("terminalSmartHighlight", String(highlightToggle.checked));
});

async function initHosts() {
  const hosts = await api.hosts();
  hostSelect.innerHTML = hosts.map((host) => `<option value="${host.id}">${escapeHTML(host.name)}</option>`).join("");
}

async function createTerminal() {
  const size = getTerminalSize();
  const hostId = hostSelect.value;
  const session = await api.createTerminal({
    hostId,
    cols: size.cols,
    rows: size.rows,
  });
  attachSession(session);
  setActiveSession(session.id);
}

function attachSession(session) {
  stage.querySelector(".terminal-empty")?.remove();
  const mount = document.createElement("div");
  mount.className = "terminal-session";
  mount.dataset.sessionId = session.id;
  stage.appendChild(mount);

  const term = new window.Terminal({
    cursorBlink: true,
    convertEol: false,
    scrollback: 5000,
    fontFamily: 'Consolas, "Cascadia Mono", monospace',
    fontSize: 14,
    theme: buildTerminalTheme(),
  });
  const fitAddon = new window.FitAddon.FitAddon();
  term.loadAddon(fitAddon);
  term.open(mount);

  const state = {
    ...session,
    currentDir: "/",
    mount,
    term,
    fitAddon,
    replaying: false,
    source: connectTerminalStream(session.id, (type, payload) => {
      if (type === "snapshot") {
        state.replaying = true;
        state.term.write(colorizeTerminalOutput(payload.data || ""), () => {
          state.replaying = false;
        });
      }
      if (type === "output") {
        state.term.write(colorizeTerminalOutput(payload.data || ""));
      }
      if (type === "status") {
        state.status = payload.data || "closed";
        if (state.status === "closed") {
          dropSession(state.id).catch((error) => console.error(error));
          return;
        }
      }
      renderTabs();
    }),
  };

  wireTerminalSession(state);
  sessions.set(session.id, state);
  renderTabs();
}

function renderTabs() {
  const list = Array.from(sessions.values());
  if (list.length === 0) {
    tabsEl.innerHTML = `<div class="list-card">还没有终端会话，先从上面选择主机并点击“新建终端”。</div>`;
    return;
  }
  tabsEl.innerHTML = list
    .map(
      (session) => `
        <div class="terminal-tab ${session.id === activeSessionId ? "active" : ""}" data-session="${session.id}">
          <span>${escapeHTML(session.hostName)} · ${escapeHTML(session.status)}</span>
          <button data-close="${session.id}" class="ghost-button">关闭</button>
        </div>
      `,
    )
    .join("");

  tabsEl.querySelectorAll("[data-session]").forEach((node) => {
    node.addEventListener("click", (event) => {
      if (event.target.closest("[data-close]")) {
        return;
      }
      setActiveSession(node.dataset.session);
    });
  });

  tabsEl.querySelectorAll("[data-close]").forEach((button) => {
    button.addEventListener("click", async (event) => {
      event.stopPropagation();
      const sessionId = button.dataset.close;
      await closeSession(sessionId);
    });
  });
}

async function closeSession(sessionId) {
  await dropSession(sessionId, true);
}

function isMissingSessionError(error) {
  return /terminal session .* not found/i.test(error?.message || "");
}

async function dropSession(sessionId, closeRemote = false) {
  const session = sessions.get(sessionId);
  if (!session) {
    return;
  }
  session.source.close();
  session.term.dispose();
  session.mount.remove();
  if (closeRemote) {
    try {
      await api.closeTerminal(sessionId);
    } catch (error) {
      if (!isMissingSessionError(error)) {
        throw error;
      }
    }
  }
  sessions.delete(sessionId);
  if (activeSessionId === sessionId) {
    activeSessionId = sessions.size ? Array.from(sessions.keys())[0] : null;
  }
  if (!activeSessionId && metricsTimer) {
    clearInterval(metricsTimer);
    metricsTimer = null;
  }
  renderTabs();
  activateTerminalSurface();
}

function setActiveSession(sessionId) {
  activeSessionId = sessionId;
  const session = getActiveSession();
  if (session) {
    hostSelect.value = session.hostId;
  }
  renderTabs();
  activateTerminalSurface();
  startMetricsLoop();
  refreshFavoritePaths(session?.hostId).catch((error) => {
    console.error(error);
  });
  loadDirectory(session?.currentDir || "/").catch((error) => {
    console.error(error);
    fileTransferStatus.textContent = error.message;
  });
}

function getActiveSession() {
  return sessions.get(activeSessionId);
}

async function sendInput(data) {
  const session = getActiveSession();
  if (!session || !data) {
    return;
  }
  try {
    await api.sendTerminalInput({ sessionId: session.id, data });
  } catch (error) {
    if (isMissingSessionError(error)) {
      await dropSession(session.id);
      return;
    }
    throw error;
  }
}

async function pasteClipboard() {
  try {
    const text = await navigator.clipboard.readText();
    if (text) {
      await sendInput(text);
    }
  } catch (error) {
    console.error(error);
  }
}

function selectedTerminalText() {
  const session = getActiveSession();
  if (!session) {
    return "";
  }
  return session.term.getSelection();
}

async function copySelection() {
  const text = selectedTerminalText();
  if (!text) {
    return false;
  }
  try {
    await navigator.clipboard.writeText(text);
    const session = getActiveSession();
    if (session) {
      session.term.clearSelection();
    }
    return true;
  } catch (error) {
    console.error(error);
    return false;
  }
}

function getTerminalSize() {
  const session = getActiveSession();
  if (!session) {
    return { cols: 120, rows: 32 };
  }
  session.fitAddon.fit();
  return { cols: session.term.cols, rows: session.term.rows };
}

async function resizeActiveTerminal() {
  const session = getActiveSession();
  if (!session) {
    return;
  }
  session.fitAddon.fit();
  const size = getTerminalSize();
  session.cols = size.cols;
  session.rows = size.rows;
  try {
    await api.resizeTerminal({ sessionId: session.id, cols: size.cols, rows: size.rows });
  } catch (error) {
    if (isMissingSessionError(error)) {
      await dropSession(session.id);
      return;
    }
    throw error;
  }
}

const resizeObserver = new ResizeObserver(() => {
  resizeActiveTerminal().catch((error) => console.error(error));
});
resizeObserver.observe(el("#terminalFrame"));

function activateTerminalSurface() {
  const session = getActiveSession();
  stage.querySelectorAll(".terminal-session").forEach((node) => {
    node.classList.toggle("active", node.dataset.sessionId === activeSessionId);
  });
  if (!session) {
    stage.querySelectorAll(".terminal-session").forEach((node) => node.remove());
    stage.innerHTML = `<div class="terminal-session terminal-empty active">请选择或新建一个终端会话。</div>`;
    metricsEl.innerHTML = "";
    return;
  }
  filePaneHostLabel.textContent = session.hostName;
  if (!session.mount.isConnected) {
    stage.appendChild(session.mount);
  }
  setTimeout(() => {
    session.fitAddon.fit();
    session.term.focus();
    resizeActiveTerminal().catch((error) => console.error(error));
  }, 0);
}

function wireTerminalSession(session) {
  session.term.onData((data) => {
    if (session.replaying) {
      return;
    }
    sendInput(data).catch((error) => console.error(error));
  });

  session.term.attachCustomKeyEventHandler((event) => {
    if (event.type !== "keydown") {
      return true;
    }
    if (event.shiftKey && event.key === "Insert") {
      event.preventDefault();
      event.stopPropagation();
      event.stopImmediatePropagation?.();
      pasteClipboard().catch((error) => console.error(error));
      return false;
    }
    if (event.ctrlKey && !event.shiftKey && !event.altKey && !event.metaKey && (event.key === "c" || event.key === "C")) {
      event.preventDefault();
      event.stopPropagation();
      event.stopImmediatePropagation?.();
      sendInput("\u0003").catch((error) => console.error(error));
      return false;
    }
    return true;
  });

  session.mount.addEventListener("contextmenu", async (event) => {
    event.preventDefault();
    if (activeSessionId !== session.id) {
      setActiveSession(session.id);
    }
    if (session.term.hasSelection()) {
      await copySelection();
      session.term.focus();
      return;
    }
    if (pasteModeSelect.value === "right") {
      await pasteClipboard();
      session.term.focus();
    }
  });

  session.mount.addEventListener("auxclick", async (event) => {
    if (event.button === 1 && pasteModeSelect.value === "middle") {
      event.preventDefault();
      if (activeSessionId !== session.id) {
        setActiveSession(session.id);
      }
      await pasteClipboard();
      session.term.focus();
    }
  });
}

function colorizeTerminalOutput(data) {
  if (!highlightToggle.checked || !data) {
    return data;
  }
  if (/\u001b\[[0-9;?]*[A-Za-z]/.test(data)) {
    return data;
  }
  if (/[\u0000-\u0008\u000b\u000c\u000e-\u001f]/.test(data)) {
    return data;
  }

  return data
    .split(/(\r?\n)/)
    .map((chunk) => (chunk === "\n" || chunk === "\r\n" ? chunk : colorizePlainLine(chunk)))
    .join("");
}

function colorizePlainLine(line) {
  const psLine = colorizePsAuxLine(line);
  if (psLine) {
    return psLine;
  }

  let output = line;
  output = output.replace(/"([^"\n]{1,40})"\s*:\s*"([^"\n]*)"/g, (_, key, value) => {
    return `${ansiKey(`"${key}"`)}: ${ansiValue(`"${value}"`)}`;
  });
  output = output.replace(/\b([A-Za-z_][A-Za-z0-9_.-]{1,40})(=)([^\s,;]+)/g, (_, key, joiner, value) => {
    return `${ansiKey(key)}${joiner}${ansiValue(value)}`;
  });
  output = output.replace(/\b(true|success|successful|succeeded|ok|passed|ready|running)\b/gi, (match) => ansiGreen(match));
  output = output.replace(/\b(false|error|failed|failure|fatal|panic|denied|invalid|timeout|exception)\b/gi, (match) => ansiRed(match));
  return colorizeCommandText(output);
}

function colorizePsAuxLine(line) {
  const match = line.match(
    /^(\S+)(\s+)(\d+)(\s+)([\d.]+)(\s+)([\d.]+)(\s+)(\d+)(\s+)(\d+)(\s+)(\S+)(\s+)(\S+)(\s+)(\S+)(\s+)(\S+)(\s+)(.*)$/,
  );
  if (!match) {
    return "";
  }

  const command = colorizeCommandText(match[21]);
  return [
    ansiUser(match[1]),
    match[2],
    ansiNumber(match[3]),
    match[4],
    ansiMetric(match[5]),
    match[6],
    ansiMetric(match[7]),
    match[8],
    ansiNumber(match[9]),
    match[10],
    ansiNumber(match[11]),
    match[12],
    ansiMuted(match[13]),
    match[14],
    ansiState(match[15]),
    match[16],
    ansiMuted(match[17]),
    match[18],
    ansiMuted(match[19]),
    match[20],
    command,
  ].join("");
}

function colorizeCommandText(text) {
  let output = text;
  output = output.replace(/(^|[\s([{\|&;])(-m)(\s+)([A-Za-z0-9._-]+)/g, (_, prefix, key, gap, value) => {
    return `${prefix}${ansiKey(key)}${gap}${ansiValue(value)}`;
  });
  output = output.replace(/(^|[\s([{\|&;])(--?[A-Za-z0-9][A-Za-z0-9-]*)(=)(("[^"]*"|'[^']*'|[^\s"'`]+))/g, (_, prefix, key, joiner, value) => {
    return `${prefix}${ansiKey(key)}${joiner}${ansiValue(value)}`;
  });
  output = output.replace(/(^|[\s([{\|&;])(--?[A-Za-z0-9][A-Za-z0-9-]*)(\s+)(("[^"]*"|'[^']*'|[^\s"'`]+))/g, (_, prefix, key, gap, value) => {
    return `${prefix}${ansiKey(key)}${gap}${ansiValue(value)}`;
  });
  output = output.replace(/(^|[\s([{\|&;])((?:\/[A-Za-z0-9._@%+=:,~-]+)+)(?=\s|$)/g, (_, prefix, value) => {
    return `${prefix}${ansiPath(value)}`;
  });
  output = output.replace(/(\>\>?|\|\||&&|2>&1|\|)/g, (match) => ansiOperator(match));
  output = output.replace(/\b(python3?|bash|sh|grep|docker|ssh|rsync|node|npm|go|java)\b/g, (match) => ansiCommand(match));
  output = output.replace(/\b(true|success|successful|succeeded|ok|passed|ready|running)\b/gi, (match) => ansiGreen(match));
  output = output.replace(/\b(false|error|failed|failure|fatal|panic|denied|invalid|timeout|exception)\b/gi, (match) => ansiRed(match));
  return output;
}

function ansiWrap(code, text) {
  return `\u001b[${code}m${text}\u001b[39m`;
}

function ansiKey(text) {
  return ansiWrap("38;5;81", text);
}

function ansiValue(text) {
  return ansiWrap("38;5;223", text);
}

function ansiGreen(text) {
  return ansiWrap("38;5;114", text);
}

function ansiRed(text) {
  return ansiWrap("38;5;203", text);
}

function ansiCommand(text) {
  return ansiWrap("38;5;141", text);
}

function ansiOperator(text) {
  return ansiWrap("38;5;110", text);
}

function ansiPath(text) {
  return ansiWrap("38;5;151", text);
}

function ansiUser(text) {
  return ansiWrap("38;5;117", text);
}

function ansiNumber(text) {
  return ansiWrap("38;5;216", text);
}

function ansiMetric(text) {
  return ansiWrap("38;5;186", text);
}

function ansiMuted(text) {
  return ansiWrap("38;5;250", text);
}

function ansiState(text) {
  return ansiWrap("38;5;121", text);
}

function currentWorkbenchHost() {
  const session = getActiveSession();
  if (session) {
    return session.hostId;
  }
  return hostSelect.value;
}

async function refreshFavoritePaths(host = currentWorkbenchHost(), force = false) {
  if (!host) {
    fileFavoritePaths.hidden = true;
    fileFavoritePaths.innerHTML = "";
    return;
  }

  let existing = favoritePathCache.get(host);
  if (!existing || force) {
    const checks = await Promise.all(
      favoritePathCandidates.map(async (path) => {
        try {
          const entry = await api.statPath(host, path);
          return entry?.isDir ? path : null;
        } catch {
          return null;
        }
      }),
    );
    existing = checks.filter(Boolean);
    favoritePathCache.set(host, existing);
  }

  if (!existing.length) {
    fileFavoritePaths.hidden = true;
    fileFavoritePaths.innerHTML = "";
    return;
  }

  fileFavoritePaths.hidden = false;
  fileFavoritePaths.innerHTML = existing
    .map((path) => `<button class="ghost-button" data-favorite-path="${escapeHTML(path)}">${escapeHTML(path)}</button>`)
    .join("");
  fileFavoritePaths.querySelectorAll("[data-favorite-path]").forEach((button) => {
    button.addEventListener("click", () => {
      loadDirectory(button.dataset.favoritePath).catch((error) => {
        fileTransferStatus.textContent = error.message;
      });
    });
  });
}

async function loadMetrics() {
  const session = getActiveSession();
  if (!session) {
    metricsEl.innerHTML = "";
    renderGPUCards([]);
    return;
  }
  const mount = mountSelect.value || "/";
  const iface = ifaceSelect.value || "";
  try {
    const metrics = await api.metrics(session.hostId, mount, iface);
    syncMetricsSelectors(metrics, mount, iface);
    const historyKey = session.id;
    const cpuTrend = pushTrendValue(cpuHistory, historyKey, metrics.cpuPercent);
    const memoryPercent = metrics.memoryTotal ? (metrics.memoryUsed / metrics.memoryTotal) * 100 : 0;
    const memoryTrend = pushTrendValue(memoryHistory, historyKey, memoryPercent);
    metricsEl.innerHTML = `
      <article class="metric-card">
        <span class="muted">CPU</span>
        <strong>${escapeHTML(`${metrics.cpuPercent}%`)}</strong>
        <div class="metric-card-chart">
          ${renderSparkline(cpuTrend, { min: 0, max: 100, stroke: "#7ea8ff", fill: "rgba(126, 168, 255, 0.16)" })}
          <span class="metric-card-chart-label">最近 ${cpuTrend.length} 次</span>
        </div>
      </article>
      <article class="metric-card">
        <span class="muted">内存</span>
        <strong>${escapeHTML(`${formatBytes(metrics.memoryUsed)} / ${formatBytes(metrics.memoryTotal)}`)}</strong>
        <div class="metric-card-chart">
          ${renderSparkline(memoryTrend, { min: 0, max: 100, stroke: "#f0a54a", fill: "rgba(240, 165, 74, 0.16)" })}
          <span class="metric-card-chart-label">最近 ${memoryTrend.length} 次</span>
        </div>
      </article>
      <article class="metric-card">
        <div class="metric-card-head">
          <span class="muted">磁盘</span>
          <div class="metric-card-control" id="terminalDiskMountSlot"></div>
        </div>
        <strong>${escapeHTML(`${formatBytes(metrics.diskUsed)} / ${formatBytes(metrics.diskTotal)}`)}</strong>
      </article>
      <article class="metric-card">
        <div class="metric-card-head">
          <span class="muted">网卡流量</span>
          <div class="metric-card-control" id="terminalIfaceSlot"></div>
        </div>
        <div class="metric-card-dual">
          <div class="metric-card-dual-line">
            <span class="metric-card-dual-label">下载</span>
            <strong class="metric-card-strong-inline">${escapeHTML(`${formatBytes(metrics.netRxRate)}/s`)}</strong>
          </div>
          <div class="metric-card-dual-line">
            <span class="metric-card-dual-label">上传</span>
            <strong class="metric-card-strong-inline">${escapeHTML(`${formatBytes(metrics.netTxRate)}/s`)}</strong>
          </div>
        </div>
      </article>
    `;
    el("#terminalDiskMountSlot")?.appendChild(mountSelect);
    el("#terminalIfaceSlot")?.appendChild(ifaceSelect);
    renderGPUCards(metrics.gpus || []);
  } catch (error) {
    metricsEl.innerHTML = `<article class="metric-card"><span class="muted">监控</span><strong>${escapeHTML(error.message)}</strong></article>`;
    renderGPUCards([]);
  }
}

function renderGPUCards(gpus) {
  if (!gpus.length) {
    gpuSection.hidden = true;
    gpuMetricsEl.innerHTML = "";
    return;
  }

  gpuSection.hidden = false;
  gpuMetricsEl.innerHTML = gpus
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

function startMetricsLoop() {
  if (metricsTimer) {
    clearInterval(metricsTimer);
  }
  loadMetrics();
  metricsTimer = setInterval(loadMetrics, 5000);
}

el("#newTerminalBtn").addEventListener("click", createTerminal);
reloadMetricsBtn.addEventListener("click", loadMetrics);
mountSelect.addEventListener("change", loadMetrics);
ifaceSelect.addEventListener("change", loadMetrics);

async function loadDirectory(path = "/") {
  const host = currentWorkbenchHost();
  if (!host) {
    return;
  }
  const seq = ++loadDirectorySeq;
  selectedEntry = null;
  const activeSession = getActiveSession();
  filePaneHostLabel.textContent = activeSession?.hostName || host;
  const listing = await api.listDir(host, path);
  if (seq !== loadDirectorySeq) {
    return;
  }
  if (activeSession) {
    activeSession.currentDir = listing.path;
  }
  filePathInput.value = listing.path;
  fileTransferStatus.textContent = "";
  renderFileEntries(listing.entries);
}

function renderFileEntries(entries) {
  currentEntries = entries;
  fileEntries.innerHTML = entries
    .map((entry) => {
      const isActive = selectedEntry?.path === entry.path;
      return `
        <article class="file-entry ${isActive ? "active" : ""}" data-path="${encodeURIComponent(entry.path)}" data-dir="${entry.isDir}">
          <div class="file-entry-head">
            <strong class="file-entry-title">${entry.isDir ? "目录" : "文件"} · ${escapeHTML(entry.name)}</strong>
            <button data-download="${encodeURIComponent(entry.path)}">下载</button>
          </div>
          <div class="muted file-entry-meta">${escapeHTML(entry.path)}${entry.isDir ? "" : ` · ${formatBytes(entry.size)}`}</div>
        </article>
      `;
    })
    .join("");

  fileEntries.querySelectorAll(".file-entry").forEach((card) => {
    card.addEventListener("click", async () => {
      const path = decodeURIComponent(card.dataset.path);
      const entry = findEntryByPath(path);
      if (!entry) {
        return;
      }
      selectedEntry = entry;
      renderFileEntries(currentEntries);
      if (!entry.isDir) {
        await previewFile(entry);
      } else {
        filePreview.textContent = `当前目录：${entry.path}\n双击进入目录，或点右侧下载按钮下载为 tar.gz。`;
      }
    });

    card.addEventListener("dblclick", async () => {
      const path = decodeURIComponent(card.dataset.path);
      const entry = findEntryByPath(path);
      if (!entry || !entry.isDir) {
        return;
      }
      selectedEntry = entry;
      await loadDirectory(entry.path);
      filePreview.textContent = `当前目录：${entry.path}`;
    });
  });

  fileEntries.querySelectorAll("[data-download]").forEach((button) => {
    button.addEventListener("click", (event) => {
      event.stopPropagation();
      const path = decodeURIComponent(button.dataset.download);
      const entry = findEntryByPath(path);
      if (entry) {
        selectedEntry = entry;
        renderFileEntries(currentEntries);
        downloadEntry(entry);
      }
    });
  });
}

function findEntryByPath(path) {
  return currentEntries.find((entry) => entry.path === path) || null;
}

async function previewFile(entry) {
  const host = currentWorkbenchHost();
  const content = await api.readFile(host, entry.path);
  fileTransferStatus.textContent = "";
  filePreview.textContent = content.content;
}

function downloadEntry(entry) {
  const host = currentWorkbenchHost();
  window.open(api.downloadURL(host, entry.path), "_blank");
}

async function uploadFiles(files, directoryMode) {
  const host = currentWorkbenchHost();
  const dstDir = filePathInput.value || "/";
  if (!host || !files?.length) {
    return;
  }
  fileTransferStatus.textContent = "开始上传...";
  for (let index = 0; index < files.length; index += 1) {
    const file = files[index];
    const relativePath = directoryMode ? file.webkitRelativePath || file.name : file.name;
    fileTransferStatus.textContent = `上传 ${index + 1}/${files.length}: ${relativePath}`;
    await api.uploadFile({
      host,
      dstDir,
      relativePath,
      file,
    });
  }
  fileTransferStatus.textContent = "上传完成";
  await loadDirectory(dstDir);
}

openDirBtn.addEventListener("click", () => {
  loadDirectory(filePathInput.value || getActiveSession()?.currentDir || "/").catch((error) => {
    fileTransferStatus.textContent = error.message;
  });
});

upDirBtn.addEventListener("click", () => {
  const current = filePathInput.value || "/";
  const parent = current === "/" ? "/" : current.replace(/\/+$/, "").split("/").slice(0, -1).join("/") || "/";
  loadDirectory(parent).catch((error) => {
    fileTransferStatus.textContent = error.message;
  });
});

uploadFileBtn.addEventListener("click", () => uploadFilesInput.click());
uploadFolderBtn.addEventListener("click", () => uploadFolderInput.click());
uploadFilesInput.addEventListener("change", async () => {
  try {
    await uploadFiles(Array.from(uploadFilesInput.files || []), false);
  } catch (error) {
    fileTransferStatus.textContent = error.message;
  } finally {
    uploadFilesInput.value = "";
  }
});
uploadFolderInput.addEventListener("change", async () => {
  try {
    await uploadFiles(Array.from(uploadFolderInput.files || []), true);
  } catch (error) {
    fileTransferStatus.textContent = error.message;
  } finally {
    uploadFolderInput.value = "";
  }
});
downloadSelectedBtn.addEventListener("click", () => {
  if (selectedEntry) {
    downloadEntry(selectedEntry);
  }
});
filePathInput.addEventListener("keydown", (event) => {
  if (event.key === "Enter") {
    loadDirectory(filePathInput.value || "/").catch((error) => {
      fileTransferStatus.textContent = error.message;
    });
  }
});
hostSelect.addEventListener("change", () => {
  if (!getActiveSession()) {
    filePaneHostLabel.textContent = hostSelect.options[hostSelect.selectedIndex]?.textContent || hostSelect.value;
  }
  refreshFavoritePaths(hostSelect.value, true).catch((error) => {
    console.error(error);
  });
  loadDirectory(filePathInput.value || "/").catch((error) => {
    fileTransferStatus.textContent = error.message;
  });
});

window.addEventListener("themechange", () => {
  applyTerminalTheme();
});

await initHosts();
const existing = await api.terminalList();
existing.forEach(attachSession);
const preferredSessionId = new URLSearchParams(window.location.search).get("session");
const preferredSession = preferredSessionId && sessions.has(preferredSessionId) ? preferredSessionId : null;
if (existing.length > 0) {
  setActiveSession(preferredSession || existing[0].id);
} else {
  filePaneHostLabel.textContent = hostSelect.options[hostSelect.selectedIndex]?.textContent || hostSelect.value;
  await refreshFavoritePaths(hostSelect.value, true);
  await loadDirectory("/");
}
