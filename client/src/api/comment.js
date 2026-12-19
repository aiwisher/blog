import { request } from "./request";

export function fetchComments(articleId) {
  return request(`/get_comments?articleId=${articleId}`);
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
