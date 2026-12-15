const BASE_URL = "/api";

function authHeader() {
  const token = localStorage.getItem("token");
  return token ? { Authorization: `Bearer ${token}` } : {};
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
    throw new Error(`请求失败：HTTP ${res.status}`);
  }
  const payload = await res.json();
  if (payload.code !== 0) {
    const err = new Error(payload.msg || "接口返回错误");
    err.code = payload.code;
    throw err;
  }
  return payload.data;
}
