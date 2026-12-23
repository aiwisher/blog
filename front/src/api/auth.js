import { request } from "./request";
import { sha256Hex } from "../utils/passwordDigest";

export async function login(email, password) {
  const emailDigest = await sha256Hex(email.trim().toLowerCase());
  const passwordDigest = await sha256Hex(password);
  return request("/login", {
    method: "POST",
    body: {
      email_hash: emailDigest,
      password: passwordDigest,
    },
  });
}

export function sendEmailCode({ email }) {
  return request("/send_email_code", {
    method: "POST",
    body: {
      email,
    },
  });
}

export async function register({ nickname, password, email, emailCode }) {
  const passwordDigest = await sha256Hex(password);
  return request("/register", {
    method: "POST",
    body: {
      nickname,
      password: passwordDigest,
      email,
      email_code: emailCode,
    },
  });
}

// 管理员前台登录后换取一次性后台登录票据，避免把 JWT 直接放进跳转 URL。
export function createAdminHandoffTicket() {
  return request("/admin/handoff/ticket", { method: "POST" });
}

export function sendResetPasswordCode({ email }) {
  return request("/send_reset_password_code", {
    method: "POST",
    body: {
      email,
    },
  });
}

export async function resetPassword({ email, emailCode, newPassword }) {
  const newPasswordDigest = await sha256Hex(newPassword);
  return request("/reset_password", {
    method: "POST",
    body: {
      email,
      email_code: emailCode,
      new_password: newPasswordDigest,
    },
  });
}
