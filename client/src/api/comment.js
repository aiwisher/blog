import { request } from "./request";

export function fetchComments(articleId, { page = 1, pageSize = 20 } = {}) {
  const params = new URLSearchParams({
    articleId: String(articleId),
    page: String(page),
    pageSize: String(pageSize),
  });
  return request(`/get_comments?${params.toString()}`);
}

export function createComment(articleId, content) {
  return request("/comment", {
    method: "POST",
    body: { article_id: Number(articleId), content },
  });
}

export function deleteComment(commentId) {
  return request(`/comment/${commentId}`, { method: "DELETE" });
}
