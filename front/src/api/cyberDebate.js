import { request } from "./request";

export function fetchCyberDebates(limit = 50) {
  return request(`/cyber-debates?limit=${limit}`);
}

export function fetchCyberDebate(id) {
  return request(`/cyber-debates/${encodeURIComponent(id)}`);
}

export function createCyberDebate(payload) {
  return request("/cyber-debates", { method: "POST", body: payload });
}

export function startCyberDebate(id) {
  return request(`/cyber-debates/${encodeURIComponent(id)}/start`, {
    method: "POST",
  });
}

export function stopCyberDebate(id) {
  return request(`/cyber-debates/${encodeURIComponent(id)}/stop`, {
    method: "POST",
  });
}

export function deleteCyberDebate(id) {
  return request(`/cyber-debates/${encodeURIComponent(id)}`, {
    method: "DELETE",
  });
}

export function buildCyberDebateEventsUrl(id) {
  return `/api/cyber-debates/${encodeURIComponent(id)}/events`;
}
