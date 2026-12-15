import { request } from "./request";

export function fetchAdminArticles({
  page = 1,
  pageSize = 10,
  categoryId = 0,
  keyword = "",
} = {}) {
  const params = new URLSearchParams({ page, pageSize });
  if (categoryId > 0) {
    params.set("categoryId", categoryId);
  }
  const trimmed = keyword.trim();
  if (trimmed) {
    params.set("keyword", trimmed);
  }
  return request(`/admin/article/list?${params.toString()}`);
}

export function fetchAdminArticle(id) {
  return request(`/admin/article/${id}`);
}

export function createAdminArticle(payload) {
  return request("/admin/article", { method: "POST", body: payload });
}

export function updateAdminArticle(id, payload) {
  return request(`/admin/article/${id}`, { method: "PUT", body: payload });
}

export function deleteAdminArticle(id) {
  return request(`/admin/article/${id}`, { method: "DELETE" });
}
