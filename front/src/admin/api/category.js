import { request } from "./request";

export function fetchCategories() {
  return request("/get_category_list");
}

export function fetchAdminCategories() {
  return request("/admin/category/list");
}

export function createAdminCategory(payload) {
  return request("/admin/category", { method: "POST", body: payload });
}

export function updateAdminCategory(id, payload) {
  return request(`/admin/category/${id}`, { method: "PUT", body: payload });
}

export function deleteAdminCategory(id) {
  return request(`/admin/category/${id}`, { method: "DELETE" });
}
