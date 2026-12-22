import { request } from "./request";

export function fetchAdminArticles({
  page = 1,
  pageSize = 10,
  categoryId = 0,
  keyword = "",
  status = null,
} = {}) {
  const params = new URLSearchParams({ page, pageSize });
  if (categoryId > 0) {
    params.set("categoryId", categoryId);
  }
  const trimmed = keyword.trim();
  if (trimmed) {
    params.set("keyword", trimmed);
  }
  if (status === 0 || status === 1) {
    params.set("status", status);
  }
  return request(`/admin/article/list?${params.toString()}`);
}

export function fetchAdminArticleStats() {
  return request("/admin/article/stats");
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

export function uploadArticleImage(file) {
  const form = new FormData();
  form.append("image", file);
  return request("/admin/article/image", { method: "POST", body: form });
}

export function aiAssistArticle(payload) {
  return request("/admin/article/ai-assist", { method: "POST", body: payload });
}
