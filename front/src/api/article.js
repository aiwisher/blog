import { request } from "./request";
import { sha256Hex } from "../utils/passwordDigest";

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

export async function fetchRandomArticle() {
  const first = await fetchArticles(1, 1);
  const firstList = Array.isArray(first?.List) ? first.List : [];
  const total = Number(first?.Total ?? firstList.length);
  if (total <= 0 || firstList.length === 0) {
    throw new Error("还没有可以阅读的文章");
  }
  const index = Math.floor(Math.random() * total);
  if (index === 0) {
    return firstList[0];
  }
  const data = await fetchArticles(index + 1, 1);
  const list = Array.isArray(data?.List) ? data.List : [];
  if (list[0]) {
    return list[0];
  }
  return firstList[0];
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

export function fetchSiteConfig() {
  return request("/get_site_config");
}

export function fetchLegalDocs() {
  return request("/get_legal_docs");
}

export async function changePassword(payload) {
  const oldPasswordDigest = await sha256Hex(payload.old_password);
  const newPasswordDigest = await sha256Hex(payload.new_password);
  return request("/user/password", {
    method: "PUT",
    body: {
      old_password: oldPasswordDigest,
      new_password: newPasswordDigest,
      email_code: payload.email_code,
    },
  });
}

export function sendChangePasswordCode() {
  return request("/user/password/code", { method: "POST" });
}

export function sendChangeEmailCode({ email }) {
  return request("/user/email/code", {
    method: "POST",
    body: {
      email,
    },
  });
}

export async function changeEmail(payload) {
  const passwordDigest = await sha256Hex(payload.current_password);
  return request("/user/email", {
    method: "PUT",
    body: {
      new_email: payload.new_email,
      email_code: payload.email_code,
      current_password: passwordDigest,
    },
  });
}
