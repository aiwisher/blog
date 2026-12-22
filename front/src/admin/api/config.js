import { request } from "./request";

export function fetchAdminConfigs({ keyword = "", groupName = "" } = {}) {
  const params = new URLSearchParams();
  const trimmed = keyword.trim();
  if (trimmed) {
    params.set("keyword", trimmed);
  }
  if (groupName) {
    params.set("group_name", groupName);
  }
  const query = params.toString();
  return request(`/admin/config/list${query ? `?${query}` : ""}`);
}

export function createAdminConfig(payload) {
  return request("/admin/config", { method: "POST", body: payload });
}

export function updateAdminConfig(id, payload) {
  return request(`/admin/config/${id}`, { method: "PUT", body: payload });
}

export function deleteAdminConfig(id) {
  return request(`/admin/config/${id}`, { method: "DELETE" });
}
