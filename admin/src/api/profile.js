import { request } from "./request";

export function fetchProfile() {
  return request("/admin/profile");
}

export function fetchProfileArticles() {
  return request("/admin/profile/articles");
}

export function updateProfile(profile) {
  return request("/admin/profile", { method: "PUT", body: profile });
}

export function uploadAvatar(file) {
  const form = new FormData();
  form.append("avatar", file);
  return request("/admin/profile/avatar", { method: "POST", body: form });
}
