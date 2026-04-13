import { api } from "./api.js";

let cachedHosts = [];

export async function loadHosts() {
  cachedHosts = await api.hosts();
  return cachedHosts;
}

export function getHosts() {
  return cachedHosts;
}
