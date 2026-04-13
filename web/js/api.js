export async function fetchJSON(path) {
  const response = await fetch(path, { headers: { Accept: "application/json" } });
  const payload = await response.json();
  if (!response.ok || payload.ok === false) {
    throw new Error(payload?.error?.message || "请求失败");
  }
  return payload.data;
}

export const api = {
  uiConfig: () => fetchJSON("/api/ui/config"),
  hosts: () => fetchJSON("/api/hosts"),
  hostCapabilities: (host) => fetchJSON(`/api/hosts/capabilities?host=${encodeURIComponent(host)}`),
  listDir: (host, path) => fetchJSON(`/api/fs/list?host=${encodeURIComponent(host)}&path=${encodeURIComponent(path)}`),
  statPath: (host, path) => fetchJSON(`/api/fs/stat?host=${encodeURIComponent(host)}&path=${encodeURIComponent(path)}`),
  readFile: (host, path) => fetchJSON(`/api/fs/read?host=${encodeURIComponent(host)}&path=${encodeURIComponent(path)}`),
  downloadURL: (host, path) => `/api/fs/download?host=${encodeURIComponent(host)}&path=${encodeURIComponent(path)}`,
  containerInspect: (host, container, path) =>
    fetchJSON(
      `/api/containerfs/inspect?host=${encodeURIComponent(host)}&container=${encodeURIComponent(container)}&path=${encodeURIComponent(path)}`,
    ),
  containerListDir: (host, container, path) =>
    fetchJSON(`/api/containerfs/list?host=${encodeURIComponent(host)}&container=${encodeURIComponent(container)}&path=${encodeURIComponent(path)}`),
  containerReadFile: (host, container, path) =>
    fetchJSON(`/api/containerfs/read?host=${encodeURIComponent(host)}&container=${encodeURIComponent(container)}&path=${encodeURIComponent(path)}`),
  containerDownloadURL: (host, container, path) =>
    `/api/containerfs/download?host=${encodeURIComponent(host)}&container=${encodeURIComponent(container)}&path=${encodeURIComponent(path)}`,
  containerUploadFile: async ({ host, container, dstDir, file }) => {
    const formData = new FormData();
    formData.set("host", host);
    formData.set("container", container);
    formData.set("dstDir", dstDir);
    formData.set("file", file, file.name);
    const response = await fetch("/api/containerfs/upload", {
      method: "POST",
      body: formData,
    });
    const data = await response.json();
    if (!response.ok || data.ok === false) {
      throw new Error(data?.error?.message || "容器上传失败");
    }
    return data.data;
  },
  uploadFile: async ({ host, dstDir, relativePath, file }) => {
    const formData = new FormData();
    formData.set("host", host);
    formData.set("dstDir", dstDir);
    formData.set("relativePath", relativePath);
    formData.set("file", file, file.name);
    const response = await fetch("/api/fs/upload", {
      method: "POST",
      body: formData,
    });
    const data = await response.json();
    if (!response.ok || data.ok === false) {
      throw new Error(data?.error?.message || "上传失败");
    }
    return data.data;
  },
  terminalList: () => fetchJSON("/api/terminals"),
  createTerminal: async (payload) => {
    const response = await fetch("/api/terminals", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(payload),
    });
    const data = await response.json();
    if (!response.ok || data.ok === false) {
      throw new Error(data?.error?.message || "创建终端失败");
    }
    return data.data;
  },
  sendTerminalInput: async (payload) => {
    const response = await fetch("/api/terminals/input", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(payload),
    });
    const data = await response.json();
    if (!response.ok || data.ok === false) {
      throw new Error(data?.error?.message || "发送终端输入失败");
    }
    return data.data;
  },
  resizeTerminal: async (payload) => {
    const response = await fetch("/api/terminals/resize", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(payload),
    });
    const data = await response.json();
    if (!response.ok || data.ok === false) {
      throw new Error(data?.error?.message || "调整终端尺寸失败");
    }
    return data.data;
  },
  closeTerminal: async (sessionId) => {
    const response = await fetch(`/api/terminals/${encodeURIComponent(sessionId)}`, {
      method: "DELETE",
      headers: { Accept: "application/json" },
    });
    const data = await response.json();
    if (!response.ok || data.ok === false) {
      throw new Error(data?.error?.message || "关闭终端失败");
    }
    return data.data;
  },
  dockerImages: (host) => fetchJSON(`/api/docker/images?host=${encodeURIComponent(host)}`),
  dockerContainers: (host) => fetchJSON(`/api/docker/containers?host=${encodeURIComponent(host)}`),
  metrics: (host, mount = "/", iface = "") =>
    fetchJSON(`/api/metrics/snapshot?host=${encodeURIComponent(host)}&mount=${encodeURIComponent(mount)}&iface=${encodeURIComponent(iface)}`),
  tunnels: () => fetchJSON("/api/tunnels"),
  createTunnel: async (payload) => {
    const response = await fetch("/api/tunnels", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify(payload),
    });
    const data = await response.json();
    if (!response.ok || data.ok === false) {
      throw new Error(data?.error?.message || "创建隧道失败");
    }
    return data.data;
  },
  closeTunnel: async (id) => {
    const response = await fetch(`/api/tunnels/${encodeURIComponent(id)}`, {
      method: "DELETE",
      headers: { Accept: "application/json" },
    });
    const data = await response.json();
    if (!response.ok || data.ok === false) {
      throw new Error(data?.error?.message || "关闭隧道失败");
    }
    return data.data;
  },
};
