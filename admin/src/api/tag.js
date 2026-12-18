import { request } from "./request";

export function fetchTags() {
  return request("/get_tag_list");
}

export function fetchAdminTags() {
  return request("/admin/tag/list");
}

export function createAdminTag(payload) {
  return request("/admin/tag", { method: "POST", body: payload });
}

export function updateAdminTag(id, payload) {
  return request(`/admin/tag/${id}`, { method: "PUT", body: payload });
}

export function deleteAdminTag(id) {
  return request(`/admin/tag/${id}`, { method: "DELETE" });
}
