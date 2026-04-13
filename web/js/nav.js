import { api } from "./api.js";
import { el } from "./utils.js";

const navItems = [
  { path: "/hosts.html", key: "hosts", label: "主机" },
  { path: "/terminal.html", key: "terminal", label: "终端" },
  { path: "/files.html", key: "files", label: "文件" },
  { path: "/docker.html", key: "docker", label: "Docker" },
  { path: "/monitor.html", key: "monitor", label: "监控" },
  { path: "/tunnels.html", key: "tunnels", label: "隧道" },
  { path: "/settings.html", key: "settings", label: "设置" },
];

function normalizeTheme(theme) {
  return theme === "dark" ? "dark" : "light";
}

function themeToggleLabel(theme) {
  return theme === "dark" ? "切到浅色" : "切到深色";
}

export function applyTheme(theme, notify = true) {
  const nextTheme = normalizeTheme(theme);
  document.documentElement.dataset.theme = nextTheme;
  localStorage.setItem("uiTheme", nextTheme);
  if (notify) {
    window.dispatchEvent(new CustomEvent("themechange", { detail: { theme: nextTheme } }));
  }
}

export async function renderLayout() {
  const ui = await api.uiConfig();
  document.title = ui.title;
  document.documentElement.lang = ui.defaultLanguage;
  const theme = normalizeTheme(localStorage.getItem("uiTheme") || document.documentElement.dataset.theme || ui.defaultTheme);
  applyTheme(theme, false);

  const sidebar = el("#sidebar");
  const activePage = document.body.dataset.page;
  const collapsed = localStorage.getItem("navCollapsed") === "true";
  sidebar.innerHTML = `
    <div class="floating-nav" id="floatingNav">
      <button class="nav-fab" id="navToggleBtn" type="button">
        <span class="nav-fab-title">${ui.title}</span>
        <span class="nav-fab-hint">${collapsed ? "展开导航" : "收起导航"}</span>
      </button>
      <nav class="nav-menu ${collapsed ? "collapsed" : ""}" id="topNav">
        <div class="nav-menu-head">
          <span class="muted">主题</span>
          <button class="ghost-button nav-theme-toggle" id="themeToggleBtn" type="button">${themeToggleLabel(theme)}</button>
        </div>
        ${navItems
          .map((item) => `<a href="${item.path}" class="${item.key === activePage ? "active" : ""}">${item.label}</a>`)
          .join("")}
      </nav>
    </div>
  `;

  const nav = el("#topNav");
  const floatingNav = el("#floatingNav");
  el("#navToggleBtn")?.addEventListener("click", () => {
    const nextCollapsed = !nav.classList.contains("collapsed");
    nav.classList.toggle("collapsed", nextCollapsed);
    localStorage.setItem("navCollapsed", String(nextCollapsed));
    el(".nav-fab-hint").textContent = nextCollapsed ? "展开导航" : "收起导航";
  });

  el("#themeToggleBtn")?.addEventListener("click", () => {
    const nextTheme = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
    applyTheme(nextTheme);
    el("#themeToggleBtn").textContent = themeToggleLabel(nextTheme);
  });

  sidebar.querySelectorAll(".nav-menu a").forEach((link) => {
    link.addEventListener("click", () => {
      nav.classList.add("collapsed");
      localStorage.setItem("navCollapsed", "true");
      el(".nav-fab-hint").textContent = "展开导航";
    });
  });

  document.addEventListener("click", (event) => {
    if (!floatingNav || !nav || nav.classList.contains("collapsed")) {
      return;
    }
    if (floatingNav.contains(event.target)) {
      return;
    }
    nav.classList.add("collapsed");
    localStorage.setItem("navCollapsed", "true");
    el(".nav-fab-hint").textContent = "展开导航";
  });

  document.body.classList.add("page-ready");
}
