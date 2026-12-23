import { siteConfig } from "../utils/siteConfig";

function resolveDefaultWsUrl() {
  if (typeof window === "undefined" || !window.location) {
    return "ws://localhost:8008/ws";
  }
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  return `${protocol}//${window.location.host}/ws`;
}

export const CHAT_WS_URL = import.meta.env.VITE_CHAT_WS_URL || resolveDefaultWsUrl();
// 历史/举报 HTTP 接口默认与前台同源（/api 由 Vite 代理或反向代理转发到 Go 后端），可用 VITE_CHAT_API_URL 覆盖。
function resolveChatApiBase() {
  const configured = import.meta.env.VITE_CHAT_API_URL;
  if (typeof configured === "string" && configured.trim()) {
    return configured.trim().replace(/\/+$/, "");
  }
  return "";
}

export const CHAT_API_BASE = resolveChatApiBase();

export function runeLength(text) {
  return Array.from(typeof text === "string" ? text : "").length;
}

export function truncateRunes(text, max) {
  const runes = Array.from(typeof text === "string" ? text : "");
  return runes.length <= max ? runes.join("") : runes.slice(0, max).join("");
}

export function validateMessageContent(raw) {
  const content = typeof raw === "string" ? raw.trim() : "";
  const length = runeLength(content);
  if (length === 0) {
    return { ok: false, message: "消息不能为空" };
  }
  const maxLength = siteConfig.chat_max_message_length;
  if (length > maxLength) {
    return { ok: false, message: `消息不能超过 ${maxLength} 字` };
  }
  return { ok: true, content, length };
}

export function createClientMsgId() {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `m-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`;
}

export function sanitizeClientMsgId(raw) {
  const maxLen = siteConfig.chat_max_client_msg_id_length;
  return typeof raw === "string" ? raw.trim().slice(0, maxLen) : "";
}

// 浏览器 WebSocket 不能自定义 Header，token 走 Sec-WebSocket-Protocol 子协议避免进入 URL 访问日志。
export function buildChatWsUrl(lastId) {
  const url = new URL(CHAT_WS_URL, window.location.origin);
  if (Number.isInteger(lastId) && lastId > 0) {
    url.searchParams.set("last_id", String(lastId));
  }
  return url.toString();
}

export function buildChatProtocols(token) {
  return token ? ["chat", token] : ["chat"];
}

function authHeaders() {
  const token = localStorage.getItem("token");
  return token ? { Authorization: `Bearer ${token}` } : {};
}

async function parseJsonSafe(res) {
  try {
    return await res.json();
  } catch {
    return null;
  }
}

function extractMessages(payload) {
  if (Array.isArray(payload)) {
    return payload;
  }
  if (!payload || typeof payload !== "object") {
    return [];
  }
  if (Array.isArray(payload.messages)) return payload.messages;
  if (Array.isArray(payload.List)) return payload.List;
  if (Array.isArray(payload.list)) return payload.list;
  if (payload.data) {
    if (Array.isArray(payload.data)) return payload.data;
    if (Array.isArray(payload.data.messages)) return payload.data.messages;
    if (Array.isArray(payload.data.List)) return payload.data.List;
    if (Array.isArray(payload.data.list)) return payload.data.list;
  }
  return [];
}

// 历史消息：GET /api/messages?before_id=&limit=50，仅返回 status=1 的消息。
export async function fetchChatHistory({ beforeId, limit = 50 } = {}) {
  const params = new URLSearchParams({ limit: String(limit) });
  if (Number.isInteger(beforeId) && beforeId > 0) {
    params.set("before_id", String(beforeId));
  }
  const res = await fetch(`${CHAT_API_BASE}/api/messages?${params.toString()}`, {
    method: "GET",
    headers: { ...authHeaders() },
  });
  if (!res.ok) {
    throw new Error(
      res.status === 404
        ? "历史消息接口未接入"
        : `历史消息加载失败：HTTP ${res.status}`
    );
  }
  const payload = await parseJsonSafe(res);
  if (
    payload &&
    typeof payload === "object" &&
    typeof payload.code === "number" &&
    payload.code !== 0
  ) {
    throw new Error(payload.msg || "历史消息加载失败");
  }
  return extractMessages(payload);
}

// 查询当前登录用户的聊天室状态；返回会话是否仍有效，供重连前判断登录态/封禁状态。
export async function checkChatSession() {
  try {
    const res = await fetch(`${CHAT_API_BASE}/api/chat/me`, {
      method: "GET",
      headers: { ...authHeaders() },
    });
    if (res.status === 401) return "expired";
    if (res.status === 403) return "blocked";
    return "ok";
  } catch {
    return "offline";
  }
}

// 退出登录：使聊天室旧 token 立即失效（best-effort，失败不阻塞前端清理登录态）。
export async function logoutChat() {
  const token = localStorage.getItem("token");
  if (!token) return;
  try {
    await fetch(`${CHAT_API_BASE}/api/logout`, {
      method: "POST",
      headers: { ...authHeaders() },
    });
  } catch {
    // 网络异常时仍由前端清理本地登录态
  }
}

// 撤回自己的消息（2 分钟内）：POST /api/messages/:id/recall
export async function recallChatMessage({ messageId }) {
  const res = await fetch(
    `${CHAT_API_BASE}/api/messages/${messageId}/recall`,
    {
      method: "POST",
      headers: { ...authHeaders() },
    }
  );
  if (!res.ok) {
    throw new Error(
      res.status === 404
        ? "撤回接口不可用：请确认后端已更新并重启服务"
        : `撤回失败：HTTP ${res.status}`
    );
  }
  const payload = await parseJsonSafe(res);
  if (payload && typeof payload === "object") {
    if (typeof payload.code === "number" && payload.code !== 0) {
      throw new Error(payload.msg || "撤回失败");
    }
    if (payload.error) {
      throw new Error(String(payload.error));
    }
  }
}

// 举报消息：POST /api/reports {message_id, reason}。
export async function reportChatMessage({ messageId, reason }) {
  const res = await fetch(`${CHAT_API_BASE}/api/reports`, {
    method: "POST",
    headers: { "Content-Type": "application/json", ...authHeaders() },
    body: JSON.stringify({ message_id: messageId, reason }),
  });
  if (!res.ok) {
    throw new Error(
      res.status === 404 ? "举报接口未接入" : `举报提交失败：HTTP ${res.status}`
    );
  }
  const payload = await parseJsonSafe(res);
  if (payload && typeof payload === "object") {
    if (typeof payload.code === "number" && payload.code !== 0) {
      throw new Error(payload.msg || "举报提交失败");
    }
    if (payload.error) {
      throw new Error(String(payload.error));
    }
  }
}
