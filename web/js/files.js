import { api } from "./api.js";
import { renderLayout } from "./nav.js";
import { el, escapeHTML, formatBytes } from "./utils.js";

await renderLayout();

const hostSelect = el("#fileHostSelect");
const pathInput = el("#filePathInput");
const entries = el("#fileEntries");
const content = el("#fileContent");
const favoritePathsEl = el("#fileFavoritePaths");
const favoritePaths = ["/mnt/data", "/mnt/raid"];

async function initHosts() {
  const hosts = await api.hosts();
  hostSelect.innerHTML = hosts.map((host) => `<option value="${host.id}">${escapeHTML(host.name)}</option>`).join("");
}

async function refreshFavoritePaths() {
  const host = hostSelect.value;
  if (!host) {
    favoritePathsEl.hidden = true;
    favoritePathsEl.innerHTML = "";
    return;
  }

  const checks = await Promise.all(
    favoritePaths.map(async (path) => {
      try {
        const entry = await api.statPath(host, path);
        return entry?.isDir ? path : null;
      } catch {
        return null;
      }
    }),
  );

  const existing = checks.filter(Boolean);
  if (!existing.length) {
    favoritePathsEl.hidden = true;
    favoritePathsEl.innerHTML = "";
    return;
  }

  favoritePathsEl.hidden = false;
  favoritePathsEl.innerHTML = existing.map((path) => `<button class="ghost-button" data-favorite="${escapeHTML(path)}">${escapeHTML(path)}</button>`).join("");
  favoritePathsEl.querySelectorAll("[data-favorite]").forEach((button) => {
    button.addEventListener("click", () => {
      pathInput.value = button.dataset.favorite;
      loadDir();
    });
  });
}

async function loadDir() {
  try {
    const listing = await api.listDir(hostSelect.value, pathInput.value);
    content.textContent = "";
    entries.innerHTML = listing.entries
      .map(
        (entry) => `
          <article class="list-card">
            <strong>${entry.isDir ? "目录" : "文件"} · ${escapeHTML(entry.name)}</strong>
            <p class="muted">${escapeHTML(entry.path)}</p>
            <p class="muted">大小：${formatBytes(entry.size)}</p>
            ${entry.isDir ? `<button data-path="${escapeHTML(entry.path)}">进入目录</button>` : `<button data-file="${escapeHTML(entry.path)}">预览文本</button>`}
          </article>
        `,
      )
      .join("");

    entries.querySelectorAll("button[data-path]").forEach((button) => {
      button.addEventListener("click", () => {
        pathInput.value = button.dataset.path;
        loadDir();
      });
    });

    entries.querySelectorAll("button[data-file]").forEach((button) => {
      button.addEventListener("click", async () => {
        try {
          const file = await api.readFile(hostSelect.value, button.dataset.file);
          content.textContent = file.content;
        } catch (error) {
          content.textContent = error.message;
        }
      });
    });
  } catch (error) {
    entries.innerHTML = `<article class="list-card">${escapeHTML(error.message)}</article>`;
    content.textContent = error.message;
  }
}

el("#loadDirBtn").addEventListener("click", loadDir);
try {
  await initHosts();
  await refreshFavoritePaths();
  await loadDir();
} finally {
  document.body.classList.add("page-data-ready");
}

hostSelect.addEventListener("change", async () => {
  await refreshFavoritePaths();
  await loadDir();
});
