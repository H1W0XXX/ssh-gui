import { connectEventStream } from "./sse.js";
import { renderLayout } from "./nav.js";
import { el, escapeHTML } from "./utils.js";

await renderLayout();

const log = el("#eventLog");
const source = connectEventStream((type, data) => {
  const line = `[${new Date().toLocaleTimeString("zh-CN")}] ${type} ${JSON.stringify(data)}`;
  log.innerHTML = `${escapeHTML(line)}\n${log.innerHTML}`;
});

window.addEventListener("beforeunload", () => source.close());
