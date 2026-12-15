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
