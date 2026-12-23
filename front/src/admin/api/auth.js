import { request } from "./request";

// 用前台跳转携带的一次性票据兑换管理员登录态。
export function exchangeHandoffTicket(ticket) {
  return request("/admin/handoff/exchange", {
    method: "POST",
    body: { ticket },
  });
}

// 退出登录：递增 token_version 使当前 JWT 立即失效。
export function logout() {
  return request("/logout", { method: "POST" });
}
