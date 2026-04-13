export function connectEventStream(onEvent) {
  const source = new EventSource("/api/events/stream");
  source.addEventListener("hello", (event) => onEvent("hello", JSON.parse(event.data)));
  source.addEventListener("ping", (event) => onEvent("ping", JSON.parse(event.data)));
  return source;
}

export function connectTerminalStream(sessionId, onEvent) {
  const source = new EventSource(`/api/terminals/stream?session=${encodeURIComponent(sessionId)}`);
  source.addEventListener("snapshot", (event) => onEvent("snapshot", JSON.parse(event.data)));
  source.addEventListener("output", (event) => onEvent("output", JSON.parse(event.data)));
  source.addEventListener("status", (event) => onEvent("status", JSON.parse(event.data)));
  return source;
}
