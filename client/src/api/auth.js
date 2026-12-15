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
