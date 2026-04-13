import { api } from "./api.js";
import { renderLayout } from "./nav.js";
import { el, escapeHTML, formatBytes } from "./utils.js";

await renderLayout();

const LARGE_FILE_THRESHOLD = 100 * 1024 * 1024;
const K8S_FILTER_KEY = "dockerHideK8sRelated";

const hostSelect = el("#dockerHostSelect");
const loadDockerBtn = el("#loadDockerBtn");
const hideK8sCheckbox = el("#hideK8sDockerCheckbox");
const selectedContainerLabel = el("#dockerSelectedContainerLabel");
const containerPathInput = el("#containerPathInput");
const openDirBtn = el("#openContainerDirBtn");
const upDirBtn = el("#upContainerDirBtn");
const inspectPathBtn = el("#inspectContainerPathBtn");
const downloadPathBtn = el("#downloadContainerPathBtn");
const uploadDirInput = el("#containerUploadDirInput");
const uploadBtn = el("#containerUploadBtn");
const uploadInput = el("#containerUploadInput");
const openTerminalBtn = el("#openContainerTerminalBtn");
const transferStatus = el("#containerTransferStatus");
const inspectResult = el("#containerInspectResult");
const fileEntries = el("#containerFileEntries");
const filePreview = el("#containerFilePreview");
const downloadSelectedBtn = el("#downloadSelectedContainerEntryBtn");

let selectedContainer = null;
let lastInspectInfo = null;
let allImages = [];
let allContainers = [];
let currentEntries = [];
let selectedEntry = null;
let loadDirectorySeq = 0;

hideK8sCheckbox.checked = localStorage.getItem(K8S_FILTER_KEY) !== "false";

async function initHosts() {
  const hosts = await api.hosts();
  hostSelect.innerHTML = hosts.map((host) => `<option value="${host.id}">${escapeHTML(host.name)}</option>`).join("");
}

async function loadDocker() {
  [allImages, allContainers] = await Promise.all([api.dockerImages(hostSelect.value), api.dockerContainers(hostSelect.value)]);
  await renderDockerTables();
}

async function renderDockerTables() {
  const images = hideK8sCheckbox.checked ? allImages.filter((image) => !isK8sImage(image)) : allImages;
  const containers = hideK8sCheckbox.checked ? allContainers.filter((container) => !isK8sContainer(container)) : allContainers;

  el("#imageTable").innerHTML = renderImageTable(images);
  el("#containerTable").innerHTML = renderContainerTable(containers);
  bindContainerTable(containers);

  if (!containers.length) {
    selectedContainer = null;
    lastInspectInfo = null;
    currentEntries = [];
    selectedEntry = null;
    renderSelectedContainer();
    fileEntries.innerHTML = `<div class="list-card">当前没有可显示的容器。</div>`;
    filePreview.textContent = "先选择一个容器。";
    inspectResult.textContent = "当前主机没有容器。";
    transferStatus.textContent = "先启动容器，再做传输。";
    return;
  }

  const nextContainer =
    containers.find((container) => container.containerId === selectedContainer?.containerId) ||
    containers.find((container) => container.names.some((name) => name === selectedContainer?.names?.[0])) ||
    containers[0];

  await setSelectedContainer(nextContainer);
}

function renderImageTable(images) {
  return `<table class="table"><thead><tr><th>仓库</th><th>标签</th><th>ID</th><th>创建时间</th><th>大小</th></tr></thead><tbody>${images
    .map(
      (image) =>
        `<tr><td>${escapeHTML(image.repository)}</td><td>${escapeHTML(image.tag)}</td><td>${escapeHTML(image.imageId)}</td><td>${escapeHTML(image.created)}</td><td>${escapeHTML(image.size)}</td></tr>`,
    )
    .join("")}</tbody></table>`;
}

function renderContainerTable(containers) {
  return `<table class="table docker-container-table"><thead><tr><th>名称</th><th>ID</th><th>镜像</th><th>状态</th><th>端口</th><th>操作</th></tr></thead><tbody>${containers
    .map((container) => {
      const active = container.containerId === selectedContainer?.containerId ? "is-active" : "";
      const name = container.names[0] || container.containerId;
      return `<tr class="${active}" data-container="${escapeHTML(container.containerId)}">
        <td>${escapeHTML(name)}</td>
        <td>${escapeHTML(container.containerId.slice(0, 12))}</td>
        <td>${escapeHTML(container.image)}</td>
        <td>${escapeHTML(container.status)}</td>
        <td>${escapeHTML(container.ports || "-")}</td>
        <td>
          <div class="docker-actions">
            <button class="ghost-button" data-select="${escapeHTML(container.containerId)}">选中</button>
            <button class="ghost-button" data-shell="${escapeHTML(container.containerId)}">终端</button>
          </div>
        </td>
      </tr>`;
    })
    .join("")}</tbody></table>`;
}

function bindContainerTable(containers) {
  el("#containerTable").querySelectorAll("[data-select]").forEach((button) => {
    button.addEventListener("click", async () => {
      const container = containers.find((item) => item.containerId === button.dataset.select);
      if (container) {
        await setSelectedContainer(container);
      }
    });
  });

  el("#containerTable").querySelectorAll("[data-shell]").forEach((button) => {
    button.addEventListener("click", async () => {
      const container = containers.find((item) => item.containerId === button.dataset.shell);
      if (!container) {
        return;
      }
      await setSelectedContainer(container);
      await openContainerTerminal();
    });
  });

  el("#containerTable").querySelectorAll("tbody tr[data-container]").forEach((row) => {
    row.addEventListener("dblclick", async () => {
      const container = containers.find((item) => item.containerId === row.dataset.container);
      if (!container) {
        return;
      }
      await setSelectedContainer(container);
    });
  });
}

async function setSelectedContainer(container) {
  selectedContainer = container;
  lastInspectInfo = null;
  selectedEntry = null;
  renderSelectedContainer();
  inspectResult.textContent = "已切换容器，可以直接浏览目录、检查路径或进入终端。";
  filePreview.textContent = "单击文件预览，双击目录进入。";
  await loadContainerDirectory(containerPathInput.value || "/");
}

function renderSelectedContainer() {
  if (!selectedContainer) {
    selectedContainerLabel.textContent = "未选择容器";
    return;
  }
  const name = selectedContainer.names[0] || selectedContainer.containerId.slice(0, 12);
  selectedContainerLabel.textContent = `${name} · ${selectedContainer.containerId.slice(0, 12)}`;
}

function requireSelectedContainer() {
  if (selectedContainer) {
    return selectedContainer;
  }
  throw new Error("请先选择一个容器");
}

function hasK8sKeyword(value) {
  const text = String(value || "").toLowerCase();
  return [
    "k8s",
    "kube-",
    "kube_",
    "kubernetes",
    "pause",
    "coredns",
    "calico",
    "flannel",
    "weave",
    "cilium",
    "etcd",
    "kube-proxy",
    "kube-apiserver",
    "kube-controller-manager",
    "kube-scheduler",
    "kube-state-metrics",
    "metrics-server",
    "ingress-nginx",
    "argocd",
  ].some((keyword) => text.includes(keyword));
}

function isK8sImage(image) {
  return [image.repository, image.tag, image.imageId].some(hasK8sKeyword);
}

function isK8sContainer(container) {
  return [container.image, container.status, container.containerId, ...(container.names || [])].some(hasK8sKeyword);
}

function formatInspectInfo(info) {
  if (!info.exists) {
    return "容器内路径不存在。";
  }
  const lines = [
    `路径：${info.path}`,
    `类型：${info.isDir ? "目录" : "文件"}`,
    `大小：${formatBytes(info.sizeBytes)}`,
  ];
  if (info.warnLarge) {
    lines.push("提醒：该路径超过 100MB，传输前建议确认一次。");
  }
  return lines.join("\n");
}

async function inspectContainerPath() {
  try {
    const container = requireSelectedContainer();
    transferStatus.textContent = "检查容器路径中...";
    const info = await api.containerInspect(hostSelect.value, container.containerId, containerPathInput.value || "/");
    lastInspectInfo = info;
    inspectResult.textContent = formatInspectInfo(info);
    transferStatus.textContent = info.exists ? "检查完成" : "路径不存在";
  } catch (error) {
    lastInspectInfo = null;
    inspectResult.textContent = error.message;
    transferStatus.textContent = "检查失败";
  }
}

async function ensureInspectInfo() {
  const container = requireSelectedContainer();
  const targetPath = containerPathInput.value || "/";
  if (lastInspectInfo && lastInspectInfo.container === container.containerId && lastInspectInfo.path === targetPath) {
    return lastInspectInfo;
  }
  return api.containerInspect(hostSelect.value, container.containerId, targetPath);
}

async function downloadContainerPath() {
  try {
    const container = requireSelectedContainer();
    transferStatus.textContent = "准备下载...";
    const info = await ensureInspectInfo();
    lastInspectInfo = info;
    inspectResult.textContent = formatInspectInfo(info);
    if (!info.exists) {
      throw new Error("容器内路径不存在");
    }
    if (info.warnLarge && !window.confirm(`${info.warnMessage}\n当前路径：${info.path}\n大小：${formatBytes(info.sizeBytes)}`)) {
      transferStatus.textContent = "已取消下载";
      return;
    }
    transferStatus.textContent = `开始下载 ${info.name || info.path}`;
    window.location.assign(api.containerDownloadURL(hostSelect.value, container.containerId, info.path));
  } catch (error) {
    transferStatus.textContent = error.message;
  }
}

async function uploadContainerFile(file) {
  if (!file) {
    return;
  }
  try {
    const container = requireSelectedContainer();
    if (file.size > LARGE_FILE_THRESHOLD) {
      const confirmed = window.confirm(`文件 ${file.name} 超过 100MB，确认继续上传到 ${uploadDirInput.value || "/tmp"} 吗？`);
      if (!confirmed) {
        transferStatus.textContent = "已取消上传";
        return;
      }
    }
    transferStatus.textContent = `上传 ${file.name} 中...`;
    await api.containerUploadFile({
      host: hostSelect.value,
      container: container.containerId,
      dstDir: uploadDirInput.value || "/tmp",
      file,
    });
    transferStatus.textContent = `上传完成：${file.name}`;
    inspectResult.textContent = `已上传到 ${uploadDirInput.value || "/tmp"}，如果需要可以再检查一次目标目录。`;
    await loadContainerDirectory(containerPathInput.value || "/");
  } catch (error) {
    transferStatus.textContent = error.message;
  } finally {
    uploadInput.value = "";
  }
}

async function openContainerTerminal() {
  try {
    const container = requireSelectedContainer();
    const name = container.names[0] || container.containerId.slice(0, 12);
    transferStatus.textContent = `正在进入容器 ${name}...`;
    const execCommand = [
      `docker exec -it ${container.containerId} /bin/bash -il 2>/dev/null`,
      `docker exec -it ${container.containerId} bash -il 2>/dev/null`,
      `docker exec -it ${container.containerId} /bin/ash -il 2>/dev/null`,
      `docker exec -it ${container.containerId} ash -il 2>/dev/null`,
      `docker exec -it ${container.containerId} /bin/sh -i`,
      `docker exec -it ${container.containerId} sh -i`,
    ].join(" || ");
    const session = await api.createTerminal({
      hostId: hostSelect.value,
      cols: 120,
      rows: 32,
      command: execCommand,
      title: `容器 · ${name}`,
    });
    window.location.href = `/terminal.html?session=${encodeURIComponent(session.id)}`;
  } catch (error) {
    transferStatus.textContent = error.message;
  }
}

async function loadContainerDirectory(targetPath = "/") {
  try {
    const container = requireSelectedContainer();
    const seq = ++loadDirectorySeq;
    transferStatus.textContent = `读取目录 ${targetPath} ...`;
    const listing = await api.containerListDir(hostSelect.value, container.containerId, targetPath);
    if (seq !== loadDirectorySeq) {
      return;
    }
    currentEntries = listing.entries || [];
    selectedEntry = null;
    containerPathInput.value = listing.path || targetPath;
    renderContainerEntries();
    filePreview.textContent = `当前目录：${containerPathInput.value}`;
    transferStatus.textContent = `目录加载完成，共 ${currentEntries.length} 项`;
  } catch (error) {
    currentEntries = [];
    selectedEntry = null;
    fileEntries.innerHTML = `<div class="list-card">${escapeHTML(error.message)}</div>`;
    filePreview.textContent = error.message;
    transferStatus.textContent = error.message;
  }
}

function renderContainerEntries() {
  if (!currentEntries.length) {
    fileEntries.innerHTML = `<div class="list-card">当前目录为空。</div>`;
    return;
  }
  fileEntries.innerHTML = currentEntries
    .map((entry) => {
      const active = selectedEntry?.path === entry.path ? "is-active" : "";
      return `<article class="docker-file-entry ${active}" data-path="${encodeURIComponent(entry.path)}" data-dir="${entry.isDir}">
        <div class="docker-file-entry-head">
          <strong class="docker-file-entry-title">${entry.isDir ? "目录" : "文件"} · ${escapeHTML(entry.name)}</strong>
          <button data-download="${encodeURIComponent(entry.path)}">下载</button>
        </div>
        <div class="muted docker-file-entry-meta">${escapeHTML(entry.path)}${entry.isDir ? "" : ` · ${formatBytes(entry.size)}`}</div>
      </article>`;
    })
    .join("");

  fileEntries.querySelectorAll(".docker-file-entry").forEach((node) => {
    node.addEventListener("click", async () => {
      const entry = findEntryByPath(decodeURIComponent(node.dataset.path));
      if (!entry) {
        return;
      }
      selectedEntry = entry;
      renderContainerEntries();
      containerPathInput.value = entry.path;
      if (entry.isDir) {
        filePreview.textContent = `当前目录：${entry.path}\n双击进入目录，或点右侧下载按钮下载该目录。`;
        return;
      }
      await previewContainerFile(entry);
    });

    node.addEventListener("dblclick", async () => {
      const entry = findEntryByPath(decodeURIComponent(node.dataset.path));
      if (!entry || !entry.isDir) {
        return;
      }
      containerPathInput.value = entry.path;
      await loadContainerDirectory(entry.path);
    });
  });

  fileEntries.querySelectorAll("[data-download]").forEach((button) => {
    button.addEventListener("click", async (event) => {
      event.stopPropagation();
      const entry = findEntryByPath(decodeURIComponent(button.dataset.download));
      if (!entry) {
        return;
      }
      selectedEntry = entry;
      renderContainerEntries();
      containerPathInput.value = entry.path;
      await downloadContainerPath();
    });
  });
}

function findEntryByPath(targetPath) {
  return currentEntries.find((entry) => entry.path === targetPath) || null;
}

async function previewContainerFile(entry) {
  try {
    const container = requireSelectedContainer();
    transferStatus.textContent = `读取文件 ${entry.name} ...`;
    const content = await api.containerReadFile(hostSelect.value, container.containerId, entry.path);
    filePreview.textContent = content.content;
    transferStatus.textContent = `预览 ${entry.name}`;
  } catch (error) {
    filePreview.textContent = error.message;
    transferStatus.textContent = error.message;
  }
}

function currentParentPath() {
  const current = containerPathInput.value || "/";
  if (current === "/") {
    return "/";
  }
  return current.replace(/\/+$/, "").split("/").slice(0, -1).join("/") || "/";
}

hostSelect.addEventListener("change", async () => {
  selectedContainer = null;
  lastInspectInfo = null;
  currentEntries = [];
  selectedEntry = null;
  renderSelectedContainer();
  await loadDocker();
});

loadDockerBtn.addEventListener("click", loadDocker);
hideK8sCheckbox.addEventListener("change", async () => {
  localStorage.setItem(K8S_FILTER_KEY, String(hideK8sCheckbox.checked));
  await renderDockerTables();
});
openDirBtn.addEventListener("click", async () => {
  await loadContainerDirectory(containerPathInput.value || "/");
});
upDirBtn.addEventListener("click", async () => {
  await loadContainerDirectory(currentParentPath());
});
inspectPathBtn.addEventListener("click", inspectContainerPath);
downloadPathBtn.addEventListener("click", downloadContainerPath);
uploadBtn.addEventListener("click", () => uploadInput.click());
uploadInput.addEventListener("change", async () => {
  const file = uploadInput.files?.[0];
  await uploadContainerFile(file);
});
openTerminalBtn.addEventListener("click", openContainerTerminal);
downloadSelectedBtn.addEventListener("click", async () => {
  if (!selectedEntry) {
    transferStatus.textContent = "先选中文件或目录";
    return;
  }
  containerPathInput.value = selectedEntry.path;
  await downloadContainerPath();
});
containerPathInput.addEventListener("keydown", async (event) => {
  if (event.key === "Enter") {
    await loadContainerDirectory(containerPathInput.value || "/");
  }
});

await initHosts();
await loadDocker();
