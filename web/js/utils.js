export function el(selector) {
  return document.querySelector(selector);
}

export function escapeHTML(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;");
}

export function formatBytes(bytes) {
  const units = ["B", "KB", "MB", "GB", "TB"];
  let value = Number(bytes || 0);
  let index = 0;
  while (value >= 1024 && index < units.length - 1) {
    value /= 1024;
    index += 1;
  }
  return `${value.toFixed(index === 0 ? 0 : 1)} ${units[index]}`;
}

export function pushTrendValue(store, key, nextValue, limit = 15) {
  const values = store.get(key) || [];
  values.push(Number(nextValue || 0));
  if (values.length > limit) {
    values.splice(0, values.length - limit);
  }
  store.set(key, values);
  return values.slice();
}

export function renderSparkline(values, options = {}) {
  const points = Array.isArray(values) ? values.filter((value) => Number.isFinite(value)) : [];
  const width = options.width || 160;
  const height = options.height || 42;
  const stroke = options.stroke || "#0f6cbd";
  const fill = options.fill || "rgba(15, 108, 189, 0.12)";
  const baseline = height - 4;
  const min = Number.isFinite(options.min) ? options.min : Math.min(...points, 0);
  const max = Number.isFinite(options.max) ? options.max : Math.max(...points, 1);
  const span = Math.max(max - min, 1);

  if (!points.length) {
    return "";
  }

  const xy = points.map((value, index) => {
    const x = points.length === 1 ? width / 2 : (index / (points.length - 1)) * (width - 8) + 4;
    const y = baseline - ((value - min) / span) * (height - 8);
    return [x, y];
  });
  const polyline = xy.map(([x, y]) => `${x.toFixed(1)},${y.toFixed(1)}`).join(" ");
  const area = [`4,${baseline}`, ...xy.map(([x, y]) => `${x.toFixed(1)},${y.toFixed(1)}`), `${width - 4},${baseline}`].join(" ");
  const last = xy[xy.length - 1];

  return `
    <svg viewBox="0 0 ${width} ${height}" class="sparkline" preserveAspectRatio="none" aria-hidden="true">
      <polyline class="sparkline-area" points="${area}" fill="${fill}"></polyline>
      <polyline class="sparkline-line" points="${polyline}" fill="none" stroke="${stroke}" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"></polyline>
      <circle cx="${last[0].toFixed(1)}" cy="${last[1].toFixed(1)}" r="3" fill="${stroke}"></circle>
    </svg>
  `;
}
