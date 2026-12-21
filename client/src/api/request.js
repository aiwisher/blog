const BASE_URL = "/api";

function authHeader() {
  const token = localStorage.getItem("token");
  return token ? { Authorization: `Bearer ${token}` } : {};
}

// 登录态失效（HTTP 401 或业务码 401）时清理本地登录信息并通知页面同步；
// 位于需要登录的页面时跳回登录页，公开页面保持停留但顶栏会切回未登录状态。
function handleUnauthorized() {
  const hadAuth = Boolean(localStorage.getItem("token") || localStorage.getItem("user"));
  localStorage.removeItem("token");
  localStorage.removeItem("user");
  if (!hadAuth) {
    return;
  }
  window.dispatchEvent(new Event("auth-changed"));
  const { pathname, search } = window.location;
  if (pathname.startsWith("/chat") || pathname.startsWith("/settings")) {
    const redirect = encodeURIComponent(pathname + search);
    window.location.assign(`/login?redirect=${redirect}`);
  }
}

// 统一请求封装：自动带 token、解析业务码 code（0 成功），返回 data 字段。
export async function request(path, { method = "GET", body } = {}) {
  const headers = { ...authHeader() };
  const options = { method, headers };
  if (body instanceof FormData) {
    options.body = body;
  } else if (body !== undefined) {
    headers["Content-Type"] = "application/json";
    options.body = JSON.stringify(body);
  }

  const res = await fetch(`${BASE_URL}${path}`, options);
  if (!res.ok) {
    let payload = null;
    try {
      payload = await res.json();
    } catch {
      // 非 JSON 错误响应忽略
    }
    const err = new Error(payload?.msg || `请求失败：HTTP ${res.status}`);
    err.code = res.status;
    if (res.status === 401) {
      handleUnauthorized();
    }
    throw err;
  }
  const payload = await res.json();
  if (payload.code !== 0) {
    const err = new Error(payload.msg || "接口返回错误");
    err.code = payload.code;
    if (payload.code === 401) {
      handleUnauthorized();
    }
    throw err;
  }
  return payload.data;
}
