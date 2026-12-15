import { request } from "./request";

export function fetchAdminComments({ page = 1, pageSize = 10, keyword = "" } = {}) {
  const params = new URLSearchParams({ page, pageSize });
  const trimmed = keyword.trim();
  if (trimmed) {
    params.set("keyword", trimmed);
  }
  return request(`/admin/comment/list?${params.toString()}`);
}

export function deleteAdminComment(id) {
  return request(`/admin/comment/${id}`, { method: "DELETE" });
}
