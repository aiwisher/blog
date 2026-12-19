import { request } from "./request";

export function fetchArticles(page, pageSize, categoryId = 0, tagId = 0, keyword = "") {
  const params = new URLSearchParams({ page, pageSize });
  if (categoryId > 0) {
    params.set("categoryId", categoryId);
  }
  if (tagId > 0) {
    params.set("tagId", tagId);
  }
  if (keyword) {
    params.set("keyword", keyword);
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

export function toggleArticleLike(articleId) {
  return request(`/article/${articleId}/like`, { method: "POST" });
}

export function fetchRankings() {
  return request("/get_viewsranking_list");
}

export function fetchSiteProfile() {
  return request("/get_profile");
}

export function fetchMyProfile() {
  return request("/get_my_profile");
}

export function updateMyProfile(payload) {
  return request("/user/profile", { method: "PUT", body: payload });
}

export function uploadMyAvatar(file) {
  const form = new FormData();
  form.append("avatar", file);
  return request("/user/avatar", { method: "POST", body: form });
}

export function fetchPinnedArticles() {
  return request("/get_pinned_articles");
}
