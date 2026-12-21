import { request } from "./request";

export function fetchAdminChatStats() {
  return request("/admin/chat/stats");
}

export function fetchAdminChatReports({ status = -1, limit = 100 } = {}) {
  const params = new URLSearchParams({ limit: String(limit) });
  if (status !== null && status !== undefined && status !== -1) {
    params.set("status", String(status));
  }
  return request(`/admin/reports?${params.toString()}`);
}

export function handleAdminChatReport(id, { action, minutes } = {}) {
  const body = { action };
  if (minutes !== undefined) {
    body.minutes = minutes;
  }
  return request(`/admin/reports/${id}/handle`, { method: "POST", body });
}

export function fetchAdminChatMessages({
  page = 1,
  pageSize = 10,
  keyword = "",
  status = -1,
  userId = 0,
} = {}) {
  const params = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });
  const trimmed = keyword.trim();
  if (trimmed) {
    params.set("keyword", trimmed);
  }
  if (status !== null && status !== undefined && status !== -1) {
    params.set("status", String(status));
  }
  if (userId && userId > 0) {
    params.set("user_id", String(userId));
  }
  return request(`/admin/messages?${params.toString()}`);
}

export function fetchAdminChatSettings() {
  return request("/admin/chat/settings");
}

export function setAdminGlobalMute(enabled) {
  return request("/admin/chat/mute-all", {
    method: "POST",
    body: { enabled: Boolean(enabled) },
  });
}

export function fetchAdminChatOnline() {
  return request("/admin/chat/online");
}

export function fetchAdminChatUserComments(userId, limit = 30) {
  const params = new URLSearchParams({
    user_id: String(userId),
    limit: String(limit),
  });
  return request(`/admin/chat/user-comments?${params.toString()}`);
}

export function fetchAdminChatUsers({
  page = 1,
  pageSize = 10,
  keyword = "",
  status = -1,
} = {}) {
  const params = new URLSearchParams({
    page: String(page),
    pageSize: String(pageSize),
  });
  const trimmed = keyword.trim();
  if (trimmed) {
    params.set("keyword", trimmed);
  }
  if (status !== null && status !== undefined && status !== -1) {
    params.set("status", String(status));
  }
  return request(`/admin/chat/users?${params.toString()}`);
}

export function deleteAdminChatMessage(id) {
  return request(`/admin/messages/${id}`, { method: "DELETE" });
}

export function muteChatUser(userId, minutes) {
  return request("/admin/mute", {
    method: "POST",
    body: { user_id: userId, minutes },
  });
}

export function kickChatUser(userId) {
  return request("/admin/kick", {
    method: "POST",
    body: { user_id: userId },
  });
}

export function banChatUser(userId, { hours, permanent = false, reason = "" } = {}) {
  const body = { user_id: userId, permanent };
  if (!permanent) {
    body.hours = hours;
  }
  const trimmed = reason.trim();
  if (trimmed) {
    body.reason = trimmed;
  }
  return request("/admin/ban", {
    method: "POST",
    body,
  });
}

export function fetchAdminChatBanList({ limit = 100 } = {}) {
  const params = new URLSearchParams({ limit: String(limit) });
  return request(`/admin/chat/banlist?${params.toString()}`);
}

export function unbanChatUser(userId) {
  return request("/admin/chat/unban", {
    method: "POST",
    body: { user_id: userId },
  });
}

export function fetchAdminChatMuted({ limit = 100 } = {}) {
  const params = new URLSearchParams({ limit: String(limit) });
  return request(`/admin/chat/muted?${params.toString()}`);
}

export function unmuteChatUser(userId) {
  return request("/admin/chat/unmute", {
    method: "POST",
    body: { user_id: userId },
  });
}
