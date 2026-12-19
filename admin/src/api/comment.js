import { request } from "./request";

export function fetchAdminComments({
  page = 1,
  pageSize = 10,
  keyword = "",
  status = null,
  aiStatus = null,
} = {}) {
  const params = new URLSearchParams({ page, pageSize });
  const trimmed = keyword.trim();
  if (trimmed) {
    params.set("keyword", trimmed);
  }
  if (status !== null && status !== undefined && status !== "") {
    params.set("status", status);
  }
  if (aiStatus !== null && aiStatus !== undefined && aiStatus !== "") {
    params.set("ai_status", aiStatus);
  }
  return request(`/admin/comment/list?${params.toString()}`);
}

export function fetchAdminCommentStats() {
  return request("/admin/comment/review/stats");
}

export function updateAdminCommentStatus(id, status, reason = "") {
  const body = { status };
  if (reason && reason.trim()) {
    body.reason = reason.trim();
  }
  return request(`/admin/comment/${id}/status`, {
    method: "PUT",
    body,
  });
}

export function updateAdminCommentReason(id, reason) {
  return request(`/admin/comment/${id}/reason`, {
    method: "PUT",
    body: { reason },
  });
}

export function reReviewAdminComment(id, mode = "ai") {
  return request(`/admin/comment/${id}/review`, {
    method: "POST",
    body: { mode },
  });
}

export function reReviewPendingAdminComments() {
  return request("/admin/comment/review-pending", { method: "POST" });
}

export function batchAdminComments({ ids, action, reason = "" }) {
  const body = { ids, action };
  if (reason && reason.trim()) {
    body.reason = reason.trim();
  }
  return request("/admin/comment/batch", {
    method: "POST",
    body,
  });
}

export function deleteAdminComment(id) {
  return request(`/admin/comment/${id}`, { method: "DELETE" });
}
