import { request } from "./request";

export function login(email, password, captchaId, captchaCode) {
  return request("/login", {
    method: "POST",
    body: {
      email,
      password,
      captcha_id: captchaId,
      captcha_code: captchaCode,
    },
  });
}

export function fetchCaptcha() {
  return request("/captcha");
}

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
