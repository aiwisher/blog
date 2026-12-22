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

export function changePassword(payload) {
  return request("/user/password", { method: "PUT", body: payload });
}

export function sendChangeEmailCode({ email, captchaId, captchaCode }) {
  return request("/user/email/code", {
    method: "POST",
    body: {
      email,
      captcha_id: captchaId,
      captcha_code: captchaCode,
    },
  });
}

export function changeEmail(payload) {
  return request("/user/email", { method: "PUT", body: payload });
}

export function deleteAccount(payload) {
  return request("/user/account/delete", { method: "POST", body: payload });
}
