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

export function sendEmailCode({ email, captchaId, captchaCode }) {
  return request("/send_email_code", {
    method: "POST",
    body: {
      email,
      captcha_id: captchaId,
      captcha_code: captchaCode,
    },
  });
}

export function register({ nickname, password, email, emailCode }) {
  return request("/register", {
    method: "POST",
    body: {
      nickname,
      password,
      email,
      email_code: emailCode,
    },
  });
}

// 管理员前台登录后换取一次性后台登录票据，避免把 JWT 直接放进跳转 URL。
export function createAdminHandoffTicket() {
  return request("/admin/handoff/ticket", { method: "POST" });
}

export function sendResetPasswordCode({ email, captchaId, captchaCode }) {
  return request("/send_reset_password_code", {
    method: "POST",
    body: {
      email,
      captcha_id: captchaId,
      captcha_code: captchaCode,
    },
  });
}

export function resetPassword({ email, emailCode, newPassword }) {
  return request("/reset_password", {
    method: "POST",
    body: {
      email,
      email_code: emailCode,
      new_password: newPassword,
    },
  });
}
