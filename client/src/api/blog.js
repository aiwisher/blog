const BASE_URL = "/api";

function authHeader() {
  const token = localStorage.getItem("token");
  return token ? { Authorization: `Bearer ${token}` } : {};
}

async function request(path, options = {}) {
  const headers = { ...authHeader(), ...options.headers };
  if (options.body) {
    headers["Content-Type"] = "application/json";
  }
  const res = await fetch(`${BASE_URL}${path}`, { ...options, headers });
  if (!res.ok) {
    throw new Error(`请求失败：HTTP ${res.status}`);
  }
  const body = await res.json();
  if (body.code !== 0) {
    // 后台接口要求登录：token 缺失或过期时清空登录态并回到登录页。
    if (body.code === 401 && !window.location.pathname.startsWith("/login")) {
      localStorage.removeItem("token");
      localStorage.removeItem("user");
      const redirect = encodeURIComponent(
        window.location.pathname + window.location.search
      );
      window.location.assign(`/login?redirect=${redirect}`);
    }
    throw new Error(body.msg || "接口返回错误");
  }
  return body.data;
}

export function login(username, password) {
  return request("/login", {
    method: "POST",
    body: JSON.stringify({ username, password }),
  });
}

export function fetchArticles(page, pageSize, categoryId = 0) {
  const params = new URLSearchParams({ page, pageSize });
  if (categoryId > 0) {
    params.set("categoryId", categoryId);
  }
  return request(`/?${params.toString()}`);
}

export function fetchTags() {
  return request("/get_tag_list");
}

export function fetchCategories() {
  return request("/get_category_list");
}

export function fetchArticleDetail(articleId) {
  return request(`/get_details?articleId=${articleId}`);
}

export function fetchRankings() {
  return request("/get_viewsranking_list");
}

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
  return request("/admin/article", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export function updateAdminArticle(id, payload) {
  return request(`/admin/article/${id}`, {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export function deleteAdminArticle(id) {
  return request(`/admin/article/${id}`, { method: "DELETE" });
}
