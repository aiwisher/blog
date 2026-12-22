import { clearAuth, getToken } from "../utils/auth";

const BASE_URL = "/api";

// 统一请求封装：自动带 token；业务码 401 表示登录失效，清理登录态并跳回登录页。
export async function request(path, { method = "GET", body } = {}) {
  const headers = {};
  const token = getToken();
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  const options = { method, headers };
  if (body !== undefined) {
    if (body instanceof FormData) {
      options.body = body;
    } else {
      headers["Content-Type"] = "application/json";
      options.body = JSON.stringify(body);
    }
  }

  const res = await fetch(`${BASE_URL}${path}`, options);
  if (!res.ok) {
    if (res.status === 401) {
      clearAuth();
      if (!window.location.pathname.startsWith("/admin/login")) {
        const redirect = encodeURIComponent(
          window.location.pathname + window.location.search
        );
        window.location.assign(`/admin/login?redirect=${redirect}`);
      }
    }
    let errMsg = "";
    try {
      const errPayload = await res.json();
      errMsg = errPayload.msg || errPayload.error || "";
    } catch {
      // 非 JSON 错误响应忽略
    }
    throw new Error(errMsg || `请求失败：HTTP ${res.status}`);
  }
  const payload = await res.json();
  if (payload.code !== 0) {
    if (payload.code === 401) {
      clearAuth();
      if (!window.location.pathname.startsWith("/admin/login")) {
        const redirect = encodeURIComponent(
          window.location.pathname + window.location.search
        );
        window.location.assign(`/admin/login?redirect=${redirect}`);
      }
    }
    throw new Error(payload.msg || "接口返回错误");
  }
  return payload.data;
}
