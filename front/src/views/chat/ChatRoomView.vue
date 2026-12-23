<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watchEffect } from "vue";
import { RouterLink, useRouter } from "vue-router";
import {
  buildChatProtocols,
  buildChatWsUrl,
  checkChatSession,
  createClientMsgId,
  fetchChatHistory,
  recallChatMessage,
  reportChatMessage,
  runeLength,
  sanitizeClientMsgId,
  truncateRunes,
  validateMessageContent,
} from "../../api/chat";
import { fetchMyProfile } from "../../api/article";
import PixelIcon from "../../components/PixelIcon.vue";
import PixelMascot from "../../components/PixelMascot.vue";
import { pageTitle, siteConfig } from "../../utils/siteConfig";

const router = useRouter();

const MAX_MESSAGES = 200;
const RECONNECT_BASE = 1000;
const RECONNECT_MAX = 30000;
const SEND_TIMEOUT = 10000;
const MESSAGE_LIMIT_CHARS = 65536;
const REPLY_PREVIEW_MAX = 120;
const BLOCK_STORAGE_KEY = "chat_blocked_users";
const SHIELD_STORAGE_KEY = "chat_shield";

const maxContentRunes = computed(() => siteConfig.chat_max_message_length);
const recallWindowMs = computed(() => siteConfig.chat_recall_window_minutes * 60 * 1000);
const reportReasonMinLength = computed(() => siteConfig.chat_report_reason_min_length);
const reportReasonMaxLength = computed(() => siteConfig.chat_report_reason_max_length);

function readStoredUser() {
  try {
    return JSON.parse(localStorage.getItem("user") || "null");
  } catch {
    return null;
  }
}

function readBlockedKeys() {
  try {
    const parsed = JSON.parse(localStorage.getItem(BLOCK_STORAGE_KEY) || "[]");
    if (!Array.isArray(parsed)) return [];
    return parsed
      .filter((item) => typeof item === "string" && item.length <= 64)
      .slice(0, 200);
  } catch {
    return [];
  }
}

const currentUser = ref(readStoredUser());
const myId = computed(() => {
  const id = Number(currentUser.value?.id);
  return Number.isInteger(id) && id > 0 ? id : 0;
});
const myName = computed(() => {
  const raw = currentUser.value?.nickname;
  const name = typeof raw === "string" ? raw.trim() : "";
  return truncateRunes(name, 32) || "我";
});
const myAvatar = ref("");

// connecting | connected | reconnecting | blocked
const status = ref("connecting");
const closeNotice = ref("");
const retryAttempt = ref(0);
const reconnectLeft = ref(0);
const onlineCount = ref(null);
const serverError = ref("");

const messages = ref([]);
const draft = ref("");
const listRef = ref(null);
const composerRef = ref(null);
const replyingTo = ref(null);
const recallingId = ref(0);
const atBottom = ref(true);
const hasUnread = ref(false);

const historyState = ref("loading"); // loading | available | unavailable
const historyNotice = ref("");
const loadingMore = ref(false);
const noMoreHistory = ref(false);

const shieldOn = ref(localStorage.getItem(SHIELD_STORAGE_KEY) === "1");
const blockedKeys = ref(readBlockedKeys());

const mutedUntil = ref(0);
const nowTick = ref(Date.now());
const globalMuted = ref(false);

const reportTarget = ref(null);
const reportReason = ref("");
const reportSubmitting = ref(false);
const reportError = ref("");
const reportNotice = ref("");
let reportNoticeTimer = null;

let socket = null;
let manualClose = false;
let connectSeq = 0;
let reconnectTimer = null;
let reconnectCountdownTimer = null;
let muteTicker = null;
let localKeySeq = 0;
const sendTimers = new Map();

const lastServerId = computed(() => {
  let max = 0;
  for (const item of messages.value) {
    if (Number.isInteger(item.id) && item.id > max) {
      max = item.id;
    }
  }
  return max;
});

const statusInfo = computed(() => {
  switch (status.value) {
    case "connected":
      return { label: "已连接", className: "is-online" };
    case "connecting":
      return { label: "连接中…", className: "is-connecting" };
    case "reconnecting":
      return { label: "重连中…", className: "is-reconnecting" };
    case "kicked":
      return { label: "已断开（被移出）", className: "is-danger" };
    case "blocked":
      return { label: "已断开（受限）", className: "is-danger" };
    default:
      return { label: "已断开", className: "is-offline" };
  }
});

const isMuted = computed(() => mutedUntil.value > nowTick.value);
const isAdmin = computed(() => Number(currentUser.value?.role) === 1);
const globalMuteBlocked = computed(() => globalMuted.value && !isAdmin.value);
const mutedText = computed(() => {
  if (!isMuted.value) return "";
  const totalSeconds = Math.max(1, Math.ceil((mutedUntil.value - nowTick.value) / 1000));
  const minutes = Math.max(1, Math.ceil(totalSeconds / 60));
  return `你已被禁言，剩余约 ${minutes} 分钟`;
});

const draftCount = computed(() => runeLength(draft.value));
const canSend = computed(
  () =>
    status.value === "connected" &&
    !isMuted.value &&
    !globalMuteBlocked.value &&
    draftCount.value > 0 &&
    draftCount.value <= maxContentRunes.value
);

const composerPlaceholder = computed(() => {
  if (isMuted.value) return mutedText.value;
  if (globalMuteBlocked.value) return "全员禁言中，非管理员用户暂时无法发言";
  if (status.value === "connected") {
    return `输入消息，Enter 发送，Shift + Enter 换行（1~${maxContentRunes.value} 字）`;
  }
  if (status.value === "reconnecting") return "连接已断开，正在自动重连…";
  if (status.value === "blocked") return "当前无法发言";
  return "正在连接聊天室…";
});

const blockedNamesText = computed(() => {
  const labels = blockedKeys.value.map((key) =>
    key.startsWith("n:") ? key.slice(2) : `用户 #${key.slice(2)}`
  );
  return labels.length > 6
    ? `${labels.slice(0, 6).join("、")} 等 ${labels.length} 人`
    : labels.join("、");
});

const visibleMessages = computed(() => {
  if (!shieldOn.value && blockedKeys.value.length === 0) {
    return messages.value;
  }
  return messages.value.filter((msg) => {
    if (msg.kind === "system" || msg.isSelf) return true;
    if (shieldOn.value) return false;
    return !blockedKeys.value.includes(blockKeyOf(msg));
  });
});

const timeFmt = new Intl.DateTimeFormat("zh-CN", {
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
});
const dateTimeFmt = new Intl.DateTimeFormat("zh-CN", {
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
});

function formatTime(value) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  const now = new Date();
  const sameDay =
    date.getFullYear() === now.getFullYear() &&
    date.getMonth() === now.getMonth() &&
    date.getDate() === now.getDate();
  return sameDay ? timeFmt.format(date) : dateTimeFmt.format(date);
}

function initialOf(name) {
  const first = Array.from(typeof name === "string" ? name : "")[0];
  return first ? first.toUpperCase() : "?";
}

function sanitizeAvatar(raw) {
  const value = typeof raw === "string" ? raw.trim() : "";
  if (!value || value.length > 255) return "";
  if (value.startsWith("/")) return value.startsWith("//") ? "" : value;
  return /^https?:\/\//i.test(value) ? value : "";
}

function toPositiveInt(value) {
  const num = Number(value);
  return Number.isInteger(num) && num > 0 ? num : null;
}

function normalizeTime(value) {
  let date;
  if (typeof value === "number" && value < 1e12) {
    date = new Date(value * 1000);
  } else if (typeof value === "string" || typeof value === "number") {
    date = new Date(value);
  }
  if (!date || Number.isNaN(date.getTime())) {
    date = new Date();
  }
  return date.toISOString();
}

function sanitizeText(raw, maxRunes, fallback = "") {
  if (typeof raw !== "string") return fallback;
  const cleaned = raw.replace(/[\u0000-\u001f\u007f]/g, " ").trim();
  if (!cleaned) return fallback;
  return truncateRunes(cleaned, maxRunes);
}

function blockKeyOf(msg) {
  return msg.userId > 0 ? `u:${msg.userId}` : `n:${msg.username}`;
}

function replyFieldsFrom(raw) {
  const replyToId = toPositiveInt(raw.reply_to_id);
  if (!replyToId) {
    return { replyToId: 0, replyToUsername: "", replyToContent: "" };
  }
  return {
    replyToId,
    replyToUsername: sanitizeText(raw.reply_to_username, 32, "访客"),
    replyToContent: sanitizeText(raw.reply_to_content, REPLY_PREVIEW_MAX, ""),
  };
}

function startReply(msg) {
  if (msg.kind !== "chat" || !Number.isInteger(msg.id) || msg.id <= 0) {
    return;
  }
  replyingTo.value = {
    id: msg.id,
    username: msg.username,
    content: sanitizeText(msg.content, REPLY_PREVIEW_MAX, ""),
  };
  nextTick(() => composerRef.value?.focus());
}

function cancelReply() {
  replyingTo.value = null;
}

function canRecall(msg) {
  if (!msg.isSelf || msg.status !== "sent") return false;
  if (!Number.isInteger(msg.id) || msg.id <= 0) return false;
  const created = new Date(msg.createdAt).getTime();
  if (!Number.isFinite(created)) return false;
  return created + recallWindowMs.value > nowTick.value;
}

function applyRecall(rawId, username) {
  const serverId = toPositiveInt(rawId);
  if (serverId === null) return;
  const target = messages.value.find(
    (msg) => msg.kind === "chat" && msg.id === serverId
  );
  if (!target) return;
  const wasSelf = target.isSelf;
  messages.value = messages.value.filter((msg) => msg.id !== serverId);
  for (const msg of messages.value) {
    if (msg.kind === "chat" && msg.replyToId === serverId) {
      msg.replyToContent = "该消息已撤回";
    }
  }
  if (replyingTo.value && replyingTo.value.id === serverId) {
    replyingTo.value = null;
  }
  messages.value.push({
    key: `sys-${++localKeySeq}`,
    kind: "system",
    content: wasSelf
      ? "你撤回了一条消息"
      : `${sanitizeText(username, 32, "访客")} 撤回了一条消息`,
    createdAt: new Date().toISOString(),
  });
  trimMessages();
  scrollAfterAppend();
}

async function recallMessage(msg) {
  if (recallingId.value || !canRecall(msg)) return;
  recallingId.value = msg.id;
  serverError.value = "";
  try {
    await recallChatMessage({ messageId: msg.id });
    applyRecall(msg.id, msg.username);
  } catch (err) {
    serverError.value = err.message || "撤回失败，请稍后重试";
  } finally {
    recallingId.value = 0;
  }
}

function isBlocked(msg) {
  return !msg.isSelf && msg.kind === "chat" && blockedKeys.value.includes(blockKeyOf(msg));
}

function toggleBlock(msg) {
  if (msg.isSelf || msg.kind !== "chat") return;
  const key = blockKeyOf(msg);
  if (blockedKeys.value.includes(key)) {
    blockedKeys.value = blockedKeys.value.filter((item) => item !== key);
  } else {
    blockedKeys.value = [...blockedKeys.value, key].slice(-200);
  }
  try {
    localStorage.setItem(BLOCK_STORAGE_KEY, JSON.stringify(blockedKeys.value));
  } catch {
    // 本地存储不可用时仅保留当前会话内的屏蔽名单
  }
}

function clearBlocked() {
  blockedKeys.value = [];
  try {
    localStorage.removeItem(BLOCK_STORAGE_KEY);
  } catch {
    // 忽略本地存储异常
  }
}

function toggleShield() {
  shieldOn.value = !shieldOn.value;
  try {
    localStorage.setItem(SHIELD_STORAGE_KEY, shieldOn.value ? "1" : "0");
  } catch {
    // 忽略本地存储异常
  }
}

function trimMessages() {
  if (messages.value.length > MAX_MESSAGES) {
    messages.value.splice(0, messages.value.length - MAX_MESSAGES);
  }
}

function sortMessages() {
  // 有服务端编号的消息按编号升序，本地待确认/无编号消息排在末尾。
  messages.value.sort((a, b) => {
    if (a.id !== null && b.id !== null) return a.id - b.id;
    if (a.id !== null) return -1;
    if (b.id !== null) return 1;
    return 0;
  });
}

function isNearBottom() {
  const el = listRef.value;
  if (!el) return true;
  return el.scrollHeight - el.scrollTop - el.clientHeight < 120;
}

function onListScroll() {
  atBottom.value = isNearBottom();
  if (atBottom.value) {
    hasUnread.value = false;
  }
}

function scrollToBottom() {
  const el = listRef.value;
  if (el) {
    el.scrollTop = el.scrollHeight;
  }
  atBottom.value = true;
  hasUnread.value = false;
}

async function scrollAfterAppend(force = false) {
  const shouldScroll = force || atBottom.value;
  if (!shouldScroll) {
    hasUnread.value = true;
    return;
  }
  await nextTick();
  scrollToBottom();
}

function clearSendTimer(clientMsgId) {
  const timer = sendTimers.get(clientMsgId);
  if (timer) {
    clearTimeout(timer);
    sendTimers.delete(clientMsgId);
  }
}

function scheduleSendTimer(msg) {
  clearSendTimer(msg.clientMsgId);
  const timer = setTimeout(() => {
    sendTimers.delete(msg.clientMsgId);
    if (msg.status === "sending") {
      msg.status = "failed";
      msg.failReason = "发送超时，请重试";
    }
  }, SEND_TIMEOUT);
  sendTimers.set(msg.clientMsgId, timer);
}

function markPendingFailed(reason) {
  for (const msg of messages.value) {
    if (msg.isSelf && msg.status === "sending") {
      msg.status = "failed";
      msg.failReason = reason || "发送失败，请重试";
      clearSendTimer(msg.clientMsgId);
    }
  }
}

function confirmOwnMessage(msg, patch) {
  if (patch.id !== null) msg.id = patch.id;
  if (patch.createdAt) msg.createdAt = patch.createdAt;
  if (patch.ipRegion) msg.ipRegion = patch.ipRegion;
  if (patch.avatar) msg.avatar = patch.avatar;
  if (patch.replyToId) {
    msg.replyToId = patch.replyToId;
    msg.replyToUsername = patch.replyToUsername;
    msg.replyToContent = patch.replyToContent;
  }
  msg.status = "sent";
  clearSendTimer(msg.clientMsgId);
}

function sendEnvelope(msg) {
  if (!socket || socket.readyState !== WebSocket.OPEN) return false;
  const payload = {
    type: "chat",
    client_msg_id: msg.clientMsgId,
    content: msg.content,
  };
  if (Number.isInteger(msg.replyToId) && msg.replyToId > 0) {
    payload.reply_to_id = msg.replyToId;
  }
  try {
    socket.send(JSON.stringify(payload));
    return true;
  } catch {
    return false;
  }
}

function sendMessage() {
  if (status.value !== "connected") {
    serverError.value = "当前未连接到聊天室，请稍后再试";
    return;
  }
  if (isMuted.value) return;
  if (globalMuteBlocked.value) {
    serverError.value = "全员禁言中，暂时无法发言";
    return;
  }
  const checked = validateMessageContent(draft.value);
  if (!checked.ok) {
    serverError.value = checked.message;
    return;
  }

  const quote = replyingTo.value;
  const rawMsg = {
    key: `l-${++localKeySeq}`,
    kind: "chat",
    id: null,
    userId: myId.value,
    username: myName.value,
    avatar: myAvatar.value,
    content: checked.content,
    replyToId: quote ? quote.id : 0,
    replyToUsername: quote ? quote.username : "",
    replyToContent: quote ? quote.content : "",
    createdAt: new Date().toISOString(),
    ipRegion: "",
    status: "sending",
    isSelf: true,
    clientMsgId: createClientMsgId(),
  };

  if (!sendEnvelope(rawMsg)) {
    serverError.value = "发送失败，连接已断开";
    return;
  }

  messages.value.push(rawMsg);
  const liveMsg = messages.value[messages.value.length - 1];
  trimMessages();
  scheduleSendTimer(liveMsg);
  draft.value = "";
  replyingTo.value = null;
  serverError.value = "";
  scrollAfterAppend(true);
}

function resendMessage(msg) {
  if (status.value !== "connected" || isMuted.value || globalMuteBlocked.value) return;
  const checked = validateMessageContent(msg.content);
  if (!checked.ok) return;
  msg.clientMsgId = createClientMsgId();
  msg.content = checked.content;
  msg.status = "sending";
  msg.failReason = "";
  msg.createdAt = new Date().toISOString();
  if (!sendEnvelope(msg)) {
    msg.status = "failed";
    msg.failReason = "连接已断开";
    return;
  }
  scheduleSendTimer(msg);
  serverError.value = "";
  scrollAfterAppend(true);
}

function onComposerKeydown(event) {
  if (event.key !== "Enter" || event.shiftKey || event.isComposing) return;
  event.preventDefault();
  sendMessage();
}

function parseMuteMinutes(text) {
  const matched = /剩余\s*(\d+)\s*分钟/.exec(text || "");
  const minutes = matched ? Number(matched[1]) : 1;
  return Math.min(Math.max(minutes, 1), 24 * 60);
}

function handleErrorEvent(code, content) {
  const text = sanitizeText(content, 200, "消息发送失败，请稍后重试");
  const normalizedCode = typeof code === "string" ? code.toUpperCase().slice(0, 32) : "";
  markPendingFailed(text);

  if (normalizedCode === "MUTED") {
    mutedUntil.value = Date.now() + parseMuteMinutes(text) * 60 * 1000;
    serverError.value = text;
    return;
  }
  if (normalizedCode === "GLOBAL_MUTED") {
    globalMuted.value = true;
    serverError.value = text;
    return;
  }
  if (normalizedCode === "BANNED") {
    closeNotice.value = text;
    manualClose = true;
    clearReconnectTimers();
    closeSocket();
    status.value = "blocked";
    return;
  }
  if (normalizedCode === "UNAUTHENTICATED" || normalizedCode === "TOKEN_EXPIRED") {
    closeNotice.value = text;
    manualClose = true;
    clearReconnectTimers();
    closeSocket();
    status.value = "blocked";
    return;
  }
  serverError.value = text;
}

function handleLegacyText(data) {
  const content = truncateRunes(String(data).trim(), maxContentRunes.value);
  if (!content) return;
  messages.value.push({
    key: `g-${++localKeySeq}`,
    kind: "chat",
    id: null,
    userId: 0,
    username: "访客",
    avatar: "",
    content,
    createdAt: new Date().toISOString(),
    ipRegion: "",
    status: "sent",
    isSelf: false,
    clientMsgId: "",
  });
  trimMessages();
  scrollAfterAppend();
}

function handleChatEvent(raw) {
  const checked = validateMessageContent(raw.content);
  if (!checked.ok) return;
  const content = checked.content;
  const clientMsgId = sanitizeClientMsgId(raw.client_msg_id);
  const serverId = toPositiveInt(raw.id);
  const userId = toPositiveInt(raw.user_id) || 0;
  const username = sanitizeText(raw.username, 32, "访客");
  const avatar = sanitizeAvatar(raw.avatar);
  const createdAt = normalizeTime(raw.created_at);
  const ipRegion = sanitizeText(raw.ip_region, 32, "");
  const replyInfo = replyFieldsFrom(raw);

  if (clientMsgId) {
    const pending = messages.value.find(
      (msg) =>
        msg.isSelf &&
        msg.clientMsgId === clientMsgId &&
        (msg.status === "sending" || msg.status === "failed")
    );
    if (pending) {
      confirmOwnMessage(pending, {
        id: serverId,
        createdAt,
        ipRegion,
        avatar,
        ...replyInfo,
      });
      return;
    }
    if (messages.value.some((msg) => msg.clientMsgId === clientMsgId)) {
      return;
    }
  }

  if (serverId !== null && messages.value.some((msg) => msg.id === serverId)) {
    return;
  }

  // 合规服务端回显不带 client_msg_id 时，用“本人 + 内容”匹配还在发送中的乐观消息。
  if (userId > 0 && userId === myId.value) {
    const pending = messages.value.find(
      (msg) => msg.isSelf && msg.status === "sending" && msg.content === content
    );
    if (pending) {
      confirmOwnMessage(pending, {
        id: serverId,
        createdAt,
        ipRegion,
        avatar,
        ...replyInfo,
      });
      return;
    }
  }

  messages.value.push({
    key: serverId !== null ? `s-${serverId}` : `g-${++localKeySeq}`,
    kind: "chat",
    id: serverId,
    userId,
    username,
    avatar,
    content,
    ...replyInfo,
    createdAt,
    ipRegion,
    status: "sent",
    isSelf: userId > 0 && userId === myId.value,
    clientMsgId,
  });
  trimMessages();
  scrollAfterAppend();
}

function mergeHistoryMessages(rawList) {
  if (!Array.isArray(rawList)) return 0;
  const additions = [];
  for (const raw of rawList) {
    if (!raw || typeof raw !== "object") continue;
    const checked = validateMessageContent(raw.content);
    if (!checked.ok) continue;
    const serverId = toPositiveInt(raw.id);
    if (serverId === null) continue;
    if (messages.value.some((msg) => msg.id === serverId)) continue;
    if (additions.some((msg) => msg.id === serverId)) continue;
    const userId = toPositiveInt(raw.user_id) || 0;
    const replyInfo = replyFieldsFrom(raw);
    additions.push({
      key: `h-${serverId}`,
      kind: "chat",
      id: serverId,
      userId,
      username: sanitizeText(raw.username, 32, "访客"),
      avatar: sanitizeAvatar(raw.avatar),
      content: checked.content,
      ...replyInfo,
      createdAt: normalizeTime(raw.created_at),
      ipRegion: sanitizeText(raw.ip_region, 32, ""),
      status: "sent",
      isSelf: userId > 0 && userId === myId.value,
      clientMsgId: sanitizeClientMsgId(raw.client_msg_id),
    });
  }
  if (additions.length === 0) return 0;
  messages.value.push(...additions);
  sortMessages();
  return additions.length;
}

function handleSyncEvent(rawList) {
  if (!Array.isArray(rawList)) return;
  const list = rawList.slice(0, 100);
  let added = 0;
  for (const raw of list) {
    if (!raw || typeof raw !== "object") continue;
    const checked = validateMessageContent(raw.content);
    if (!checked.ok) continue;
    const serverId = toPositiveInt(raw.id);
    if (serverId === null) continue;
    if (messages.value.some((msg) => msg.id === serverId)) continue;
    const clientMsgId = sanitizeClientMsgId(raw.client_msg_id);
    if (clientMsgId && messages.value.some((msg) => msg.clientMsgId === clientMsgId)) {
      continue;
    }
    const userId = toPositiveInt(raw.user_id) || 0;
    const replyInfo = replyFieldsFrom(raw);
    messages.value.push({
      key: `s-${serverId}`,
      kind: "chat",
      id: serverId,
      userId,
      username: sanitizeText(raw.username, 32, "访客"),
      avatar: sanitizeAvatar(raw.avatar),
      content: checked.content,
      ...replyInfo,
      createdAt: normalizeTime(raw.created_at),
      ipRegion: sanitizeText(raw.ip_region, 32, ""),
      status: "sent",
      isSelf: userId > 0 && userId === myId.value,
      clientMsgId,
    });
    added += 1;
  }
  if (added > 0) {
    sortMessages();
    trimMessages();
    scrollAfterAppend();
  }
}

function handleSystemEvent(content) {
  const text = sanitizeText(content, maxContentRunes.value, "");
  if (!text) return;
  messages.value.push({
    key: `sys-${++localKeySeq}`,
    kind: "system",
    content: text,
    createdAt: new Date().toISOString(),
  });
  trimMessages();
  scrollAfterAppend();
}

function handleOnlineEvent(count) {
  const num = Number(count);
  if (Number.isInteger(num) && num >= 0 && num <= 1000000) {
    onlineCount.value = num;
  }
}

function handleDeleteEvent(rawId) {
  const serverId = toPositiveInt(rawId);
  if (serverId === null) return;
  const removed = messages.value.find(
    (msg) => msg.kind === "chat" && msg.id === serverId
  );
  messages.value = messages.value.filter((msg) => msg.id !== serverId);
  if (!removed) return;
  for (const msg of messages.value) {
    if (msg.kind === "chat" && msg.replyToId === serverId) {
      msg.replyToContent = "该消息已删除";
    }
  }
  if (replyingTo.value && replyingTo.value.id === serverId) {
    replyingTo.value = null;
  }
}

function handleRecallEvent(payload) {
  applyRecall(payload?.id, payload?.username);
}

function handleIncoming(data) {
  if (typeof data !== "string" || data.length > MESSAGE_LIMIT_CHARS) return;
  let payload;
  try {
    payload = JSON.parse(data);
  } catch {
    handleLegacyText(data);
    return;
  }
  if (!payload || typeof payload !== "object" || Array.isArray(payload)) return;
  switch (payload.type) {
    case "chat":
      handleChatEvent(payload);
      break;
    case "sync":
      handleSyncEvent(payload.messages);
      break;
    case "system":
      handleSystemEvent(payload.content);
      break;
    case "online":
      handleOnlineEvent(payload.count);
      break;
    case "delete":
      handleDeleteEvent(payload.id);
      break;
    case "recall":
      handleRecallEvent(payload);
      break;
    case "mute_all":
      globalMuted.value = Boolean(payload.enabled);
      break;
    case "unmuted":
      mutedUntil.value = 0;
      serverError.value = "";
      break;
    case "error":
      handleErrorEvent(payload.code, payload.content);
      break;
    default:
      break;
  }
}

function clearReconnectTimers() {
  if (reconnectTimer) {
    clearTimeout(reconnectTimer);
    reconnectTimer = null;
  }
  if (reconnectCountdownTimer) {
    clearInterval(reconnectCountdownTimer);
    reconnectCountdownTimer = null;
  }
  reconnectLeft.value = 0;
}

function closeSocket() {
  if (!socket) return;
  const ws = socket;
  socket = null;
  ws.onopen = null;
  ws.onmessage = null;
  ws.onerror = null;
  ws.onclose = null;
  try {
    ws.close(1000, "client closed");
  } catch {
    // 连接可能尚未建立，忽略关闭异常
  }
}

function scheduleReconnect() {
  clearReconnectTimers();
  status.value = "reconnecting";
  const baseDelay = Math.min(
    RECONNECT_MAX,
    RECONNECT_BASE * 2 ** Math.min(retryAttempt.value, 10)
  );
  const jitter = Math.floor(Math.random() * Math.min(1000, baseDelay * 0.2));
  const delay = Math.min(RECONNECT_MAX, baseDelay + jitter);
  retryAttempt.value += 1;
  const reconnectAt = Date.now() + delay;
  reconnectLeft.value = Math.ceil(delay / 1000);

  reconnectCountdownTimer = setInterval(() => {
    reconnectLeft.value = Math.max(0, Math.ceil((reconnectAt - Date.now()) / 1000));
  }, 500);

  reconnectTimer = setTimeout(() => {
    reconnectTimer = null;
    if (reconnectCountdownTimer) {
      clearInterval(reconnectCountdownTimer);
      reconnectCountdownTimer = null;
    }
    connect();
  }, delay);
}

function handleSessionExpired() {
  manualClose = true;
  closeSocket();
  clearReconnectTimers();
  localStorage.removeItem("token");
  localStorage.removeItem("user");
  router.replace({ name: "login", query: { redirect: "/chat" } });
}

function handleSocketClose(event) {
  socket = null;
  markPendingFailed("连接已断开，请重试");
  if (manualClose) return;

  if (event.code === 4001) {
    handleSessionExpired();
    return;
  }
  if (event.code === 1008) {
    clearReconnectTimers();
    status.value = "blocked";
    closeNotice.value =
      sanitizeText(event.reason, 120, "") ||
      "连接被服务器拒绝：账号可能已被封禁或触发安全策略，请查看社区公约或联系管理员。";
    return;
  }
  if (event.code === 4003) {
    clearReconnectTimers();
    // 被踢下线时服务端已递增 token_version，旧令牌失效，清理本地登录态并引导重新登录。
    localStorage.removeItem("token");
    localStorage.removeItem("user");
    window.dispatchEvent(new Event("auth-changed"));
    status.value = "kicked";
    closeNotice.value =
      sanitizeText(event.reason, 120, "") ||
      "你已被管理员移出聊天室，请重新登录。";
    return;
  }
  scheduleReconnect();
}

async function connect() {
  const token = localStorage.getItem("token");
  if (!token) {
    handleSessionExpired();
    return;
  }
  const seq = ++connectSeq;
  const attempt = retryAttempt.value;
  manualClose = false;
  clearReconnectTimers();
  closeSocket();
  status.value = attempt > 0 ? "reconnecting" : "connecting";
  closeNotice.value = "";

  // 重连前先确认登录态仍有效，避免被封禁/登出后无限重连
  if (attempt > 0) {
    const session = await checkChatSession();
    if (seq !== connectSeq) return;
    if (session === "expired") {
      handleSessionExpired();
      return;
    }
    if (session === "blocked") {
      status.value = "blocked";
      closeNotice.value = "账号已被封禁或当前不可用，请查看社区公约或联系管理员。";
      return;
    }
  }
  if (manualClose || seq !== connectSeq) return;
  const latestToken = localStorage.getItem("token");
  if (!latestToken) {
    handleSessionExpired();
    return;
  }

  let ws;
  try {
    ws = new WebSocket(
      buildChatWsUrl(lastServerId.value),
      buildChatProtocols(latestToken)
    );
  } catch {
    scheduleReconnect();
    return;
  }
  socket = ws;

  ws.onopen = () => {
    if (socket !== ws) return;
    retryAttempt.value = 0;
    clearReconnectTimers();
    status.value = "connected";
    serverError.value = "";
  };
  ws.onmessage = (event) => {
    if (socket === ws) {
      handleIncoming(event.data);
    }
  };
  ws.onerror = () => {
    // 浏览器随后会触发 onclose，统一在 onclose 中处理后端断开
  };
  ws.onclose = (event) => {
    if (socket === ws) {
      handleSocketClose(event);
    }
  };
}

function manualReconnect() {
  retryAttempt.value = 0;
  clearReconnectTimers();
  connect();
}

async function loadInitialHistory() {
  historyState.value = "loading";
  historyNotice.value = "";
  try {
    const list = await fetchChatHistory({ limit: 50 });
    mergeHistoryMessages(list);
    historyState.value = "available";
    if (list.length < 50) {
      noMoreHistory.value = true;
    }
    await nextTick();
    scrollToBottom();
  } catch {
    historyState.value = "unavailable";
    historyNotice.value =
      "历史消息暂不可用：当前聊天服务未提供历史接口，仅显示本次实时消息。";
  }
}

async function loadMoreHistory() {
  if (
    loadingMore.value ||
    noMoreHistory.value ||
    historyState.value !== "available"
  ) {
    return;
  }
  if (messages.value.length >= MAX_MESSAGES) {
    noMoreHistory.value = true;
    return;
  }
  const ids = messages.value
    .map((msg) => msg.id)
    .filter((id) => Number.isInteger(id) && id > 0);
  if (ids.length === 0) {
    noMoreHistory.value = true;
    return;
  }
  const beforeId = Math.min(...ids);
  loadingMore.value = true;
  const el = listRef.value;
  const prevHeight = el ? el.scrollHeight : 0;
  const prevTop = el ? el.scrollTop : 0;
  try {
    const list = await fetchChatHistory({ beforeId, limit: 50 });
    const added = mergeHistoryMessages(list);
    if (list.length < 50) {
      noMoreHistory.value = true;
    }
    if (added > 0) {
      await nextTick();
      if (listRef.value) {
        listRef.value.scrollTop =
          listRef.value.scrollHeight - prevHeight + prevTop;
      }
    }
  } catch {
    historyNotice.value = "加载更早消息失败，请稍后重试";
  } finally {
    loadingMore.value = false;
  }
}

function openReport(msg) {
  if (msg.kind !== "chat" || msg.isSelf) return;
  reportTarget.value = msg;
  reportReason.value = "";
  reportError.value = "";
}

function closeReport() {
  if (reportSubmitting.value) return;
  reportTarget.value = null;
}

async function submitReport() {
  if (!reportTarget.value || reportSubmitting.value) return;
  const reason = reportReason.value.trim();
  const reasonLength = runeLength(reason);
  if (reasonLength < reportReasonMinLength.value) {
    reportError.value = `请填写举报理由（至少 ${reportReasonMinLength.value} 个字）`;
    return;
  }
  if (reasonLength > reportReasonMaxLength.value) {
    reportError.value = `举报理由不能超过 ${reportReasonMaxLength.value} 字`;
    return;
  }
  if (!Number.isInteger(reportTarget.value.id)) {
    reportError.value =
      "该消息缺少服务端编号，无法在线提交举报；请通过页脚或右侧公开举报渠道反馈。";
    return;
  }
  reportSubmitting.value = true;
  reportError.value = "";
  try {
    await reportChatMessage({
      messageId: reportTarget.value.id,
      reason,
    });
    // 提交成功后直接关闭弹窗，并在聊天区顶部给出短暂的成功提示。
    reportTarget.value = null;
    reportReason.value = "";
    showReportNotice("举报已提交，我们会依法依规及时处理。");
  } catch (err) {
    reportError.value = `${err.message || "举报提交失败"}，也可通过公开举报渠道反馈。`;
  } finally {
    reportSubmitting.value = false;
  }
}

function showReportNotice(text) {
  reportNotice.value = text;
  if (reportNoticeTimer) {
    clearTimeout(reportNoticeTimer);
  }
  reportNoticeTimer = setTimeout(() => {
    reportNotice.value = "";
    reportNoticeTimer = null;
  }, 3000);
}

function onWindowOnline() {
  if (status.value === "reconnecting") {
    manualReconnect();
  }
}

watchEffect(() => {
  document.title = pageTitle("聊天室");
});

onMounted(() => {
  if (!localStorage.getItem("token")) {
    router.replace({ name: "login", query: { redirect: "/chat" } });
    return;
  }
  muteTicker = setInterval(() => {
    nowTick.value = Date.now();
  }, 1000);
  window.addEventListener("online", onWindowOnline);
  fetchMyProfile()
    .then((data) => {
      myAvatar.value = sanitizeAvatar(data?.avatar);
    })
    .catch(() => {
      // 获取头像失败时保持首字母占位
    });
  loadInitialHistory();
  connect();
});

onBeforeUnmount(() => {
  manualClose = true;
  connectSeq += 1;
  clearReconnectTimers();
  if (muteTicker) {
    clearInterval(muteTicker);
    muteTicker = null;
  }
  for (const timer of sendTimers.values()) {
    clearTimeout(timer);
  }
  if (reportNoticeTimer) {
    clearTimeout(reportNoticeTimer);
    reportNoticeTimer = null;
  }
  sendTimers.clear();
  window.removeEventListener("online", onWindowOnline);
  closeSocket();
});
</script>

<template>
  <main class="container chat-main">
    <section class="chat-shell">
      <header class="chat-header">
        <div class="chat-title-group">
          <h2 class="chat-title">
            <PixelIcon class="chat-title-icon" name="chat" :size="18" />
            公共聊天室
          </h2>
          <p class="chat-sub">
            当前房间：公共大厅 · 请遵守
            <RouterLink to="/legal/community-convention" target="_blank">
              社区公约
            </RouterLink>
          </p>
        </div>
        <div class="chat-stats">
          <span class="status-pill" :class="statusInfo.className">
            <i class="status-dot" aria-hidden="true"></i>
            {{ statusInfo.label }}
          </span>
          <span
            class="count-pill"
            :title="
              onlineCount === null
                ? '当前聊天服务未下发在线人数'
                : '当前在线人数（按账号去重）'
            "
          >
            在线：{{ onlineCount === null ? "—" : onlineCount }}
          </span>
        </div>
      </header>

      <div v-if="reportNotice" class="chat-banner is-info" role="status">
        <span>{{ reportNotice }}</span>
        <button class="banner-btn" type="button" @click="reportNotice = ''">
          知道了
        </button>
      </div>

      <div v-if="status === 'reconnecting'" class="chat-banner is-warn">
        <span>
          连接已断开，{{ reconnectLeft }} 秒后进行第 {{ retryAttempt }} 次重连…
        </span>
        <button class="banner-btn" type="button" @click="manualReconnect">
          立即重连
        </button>
      </div>
      <div v-else-if="status === 'blocked'" class="chat-banner is-danger">
        <span>{{ closeNotice || "连接已被拒绝，当前无法发言。" }}</span>
        <RouterLink
          class="banner-btn"
          :to="{ name: 'login', query: { redirect: '/chat' } }"
        >
          重新登录
        </RouterLink>
      </div>
      <div v-else-if="status === 'kicked'" class="chat-banner is-warn">
        <span>{{ closeNotice || "你已被管理员移出聊天室，请重新登录。" }}</span>
        <RouterLink
          class="banner-btn"
          :to="{ name: 'login', query: { redirect: '/chat' } }"
        >
          重新登录
        </RouterLink>
      </div>

      <div v-if="globalMuteBlocked" class="chat-banner is-warn">
        <span>管理员已开启全员禁言，当前暂时无法发言（不会封禁账号，关闭后即可恢复发言）。</span>
      </div>
      <div v-if="shieldOn" class="chat-banner is-info">
        <span>一键防护已开启：已隐藏其他用户的消息。</span>
        <button class="banner-btn" type="button" @click="toggleShield">
          关闭防护
        </button>
      </div>
      <div
        v-if="blockedKeys.length > 0 && !shieldOn"
        class="chat-banner is-info"
      >
        <span>已屏蔽 {{ blockedKeys.length }} 个用户：{{ blockedNamesText }}</span>
        <button class="banner-btn" type="button" @click="clearBlocked">
          全部解除
        </button>
      </div>

      <div class="chat-body">
        <div ref="listRef" class="chat-list" @scroll="onListScroll">
          <div
            v-if="historyState === 'available' && messages.length > 0"
            class="history-more"
          >
            <button
              v-if="!noMoreHistory"
              class="history-btn"
              type="button"
              :disabled="loadingMore"
              @click="loadMoreHistory"
            >
              {{ loadingMore ? "加载中…" : "加载更早消息" }}
            </button>
            <span v-else>没有更早的消息了</span>
          </div>
          <p v-else-if="historyState === 'unavailable'" class="history-tip">
            {{ historyNotice }}
          </p>

          <div v-if="visibleMessages.length === 0" class="chat-empty">
            <PixelMascot :size="84" />
            <p>
              {{
                status === "connected"
                  ? "还没有消息，来打个招呼吧"
                  : "正在等待连接…"
              }}
            </p>
          </div>

          <template v-for="msg in visibleMessages" :key="msg.key">
            <div v-if="msg.kind === 'system'" class="msg-system">
              <span>{{ msg.content }}</span>
              <time>{{ formatTime(msg.createdAt) }}</time>
            </div>
            <div v-else class="msg-row" :class="{ 'is-self': msg.isSelf }">
              <span class="msg-avatar" aria-hidden="true">
                <img
                  v-if="msg.avatar"
                  class="msg-avatar-img"
                  :src="msg.avatar"
                  alt=""
                  loading="lazy"
                  referrerpolicy="no-referrer"
                  @error="msg.avatar = ''"
                />
                <template v-else>{{ initialOf(msg.username) }}</template>
              </span>
              <div class="msg-main">
                <div class="msg-meta">
                  <span class="msg-name">{{ msg.username }}</span>
                  <span v-if="msg.isSelf" class="msg-tag">我</span>
                  <span v-if="msg.ipRegion" class="msg-region">
                    {{ msg.ipRegion }}
                  </span>
                  <time class="msg-time">{{ formatTime(msg.createdAt) }}</time>
                </div>
                <div class="msg-bubble">
                  <div v-if="msg.replyToId" class="msg-quote">
                    <span class="msg-quote-name">
                      {{ msg.replyToUsername || "访客" }}
                    </span>
                    <span class="msg-quote-text">{{ msg.replyToContent }}</span>
                  </div>
                  <span class="msg-bubble-text">{{ msg.content }}</span>
                </div>
                <div class="msg-actions">
                  <template v-if="msg.isSelf && msg.status === 'sending'">
                    <span class="msg-state">发送中…</span>
                  </template>
                  <template v-else-if="msg.isSelf && msg.status === 'failed'">
                    <span class="msg-state is-fail">
                      {{ msg.failReason || "发送失败" }}
                    </span>
                    <button
                      class="msg-action"
                      type="button"
                      :disabled="status !== 'connected' || isMuted || globalMuteBlocked"
                      @click="resendMessage(msg)"
                    >
                      重发
                    </button>
                    <button
                      v-if="msg.id"
                      class="msg-action"
                      type="button"
                      @click="startReply(msg)"
                    >
                      引用
                    </button>
                  </template>
                  <template v-else>
                    <button
                      v-if="msg.id"
                      class="msg-action"
                      type="button"
                      @click="startReply(msg)"
                    >
                      引用
                    </button>
                    <button
                      v-if="msg.isSelf && canRecall(msg)"
                      class="msg-action"
                      type="button"
                      :disabled="recallingId === msg.id"
                      @click="recallMessage(msg)"
                    >
                      {{ recallingId === msg.id ? "撤回中…" : "撤回" }}
                    </button>
                    <template v-if="!msg.isSelf">
                      <button
                        class="msg-action"
                        type="button"
                        @click="openReport(msg)"
                      >
                        举报
                      </button>
                      <button
                        class="msg-action"
                        type="button"
                        @click="toggleBlock(msg)"
                      >
                        {{ isBlocked(msg) ? "取消屏蔽" : "屏蔽" }}
                      </button>
                    </template>
                  </template>
                </div>
              </div>
            </div>
          </template>
        </div>

        <button
          v-if="!atBottom"
          class="to-bottom"
          type="button"
          @click="scrollToBottom"
        >
          回到底部<span v-if="hasUnread"> · 有新消息</span>
        </button>
      </div>

      <div v-if="serverError" class="chat-alert" role="alert">
        <span>{{ serverError }}</span>
        <button
          class="alert-close"
          type="button"
          aria-label="关闭提示"
          @click="serverError = ''"
        >
          ×
        </button>
      </div>

      <div v-if="replyingTo" class="composer-quote">
        <div class="composer-quote-body">
          <span class="composer-quote-label">
            引用 {{ replyingTo.username }}
          </span>
          <span class="composer-quote-text">{{ replyingTo.content }}</span>
        </div>
        <button
          class="composer-quote-close"
          type="button"
          aria-label="取消引用"
          @click="cancelReply"
        >
          ×
        </button>
      </div>

      <form class="chat-composer" @submit.prevent="sendMessage">
        <textarea
          ref="composerRef"
          v-model="draft"
          class="composer-input"
          rows="3"
          maxlength="1000"
          :placeholder="composerPlaceholder"
          :disabled="status !== 'connected' || isMuted || globalMuteBlocked"
          @keydown="onComposerKeydown"
        ></textarea>
        <div class="composer-side">
          <span
            class="composer-count"
            :class="{ 'is-over': draftCount > maxContentRunes }"
          >
            {{ draftCount }}/{{ maxContentRunes }}
          </span>
          <button
            class="btn btn-primary composer-send"
            type="submit"
            :disabled="!canSend"
          >
            发送
          </button>
        </div>
      </form>

      <p class="chat-note">
        请遵守法律法规与社区公约，禁止发布违法不良信息。遇到骚扰可使用「屏蔽」或「一键防护」，违规内容可点击「举报」或通过
        <RouterLink to="/legal/community-convention" target="_blank">
          公开举报入口
        </RouterLink>
        反馈；未成年人请查看
        <RouterLink to="/legal/minor-protection" target="_blank">
          未成年人保护提示
        </RouterLink>
        。
      </p>
    </section>

    <aside class="chat-aside">
      <section class="chat-card">
        <h3 class="section-title">安全防护</h3>
        <button
          class="btn shield-btn"
          :class="{ 'is-active': shieldOn }"
          type="button"
          @click="toggleShield"
        >
          {{ shieldOn ? "关闭一键防护" : "开启一键防护" }}
        </button>
        <p class="aside-tip">
          开启后仅显示自己的消息与系统通知。当前屏蔽名单与防护开关仅保存在本浏览器，属于演示实现，未在服务端落库。
        </p>
      </section>

      <section class="chat-card">
        <h3 class="section-title">举报与求助</h3>
        <ul class="aside-list">
          <li>在线举报：点击他人消息下方「举报」</li>
          <li>公开举报邮箱：report@example.com（占位）</li>
          <li>处理时限：【X】个工作日内受理并反馈</li>
        </ul>
        <p class="aside-tip">
          公开举报渠道与受理时限为模板占位，正式上线前需替换为真实信息。
        </p>
      </section>

      <section class="chat-card">
        <h3 class="section-title">规则与说明</h3>
        <ul class="aside-links">
          <li>
            <RouterLink to="/legal/community-convention" target="_blank">
              社区公约
            </RouterLink>
          </li>
          <li>
            <RouterLink to="/legal/user-agreement" target="_blank">
              用户协议
            </RouterLink>
          </li>
          <li>
            <RouterLink to="/legal/privacy-policy" target="_blank">
              隐私政策
            </RouterLink>
          </li>
          <li>
            <RouterLink to="/legal/minor-protection" target="_blank">
              未成年人保护提示
            </RouterLink>
          </li>
        </ul>
      </section>
    </aside>

    <div
      v-if="reportTarget"
      class="report-mask"
      role="dialog"
      aria-modal="true"
      aria-label="举报消息"
      @click.self="closeReport"
    >
      <div class="report-dialog">
        <h3 class="report-title">举报消息</h3>
        <p class="report-label">被举报内容</p>
        <div class="report-preview">{{ reportTarget.content }}</div>
        <p class="report-label">
          举报理由（{{ reportReasonMinLength }}~{{ reportReasonMaxLength }} 字）
        </p>
        <textarea
          v-model="reportReason"
          class="report-textarea"
          rows="4"
          :maxlength="reportReasonMaxLength"
          placeholder="请描述该消息违反的规则，例如骚扰、辱骂、广告等"
          :disabled="reportSubmitting"
        ></textarea>
        <p v-if="reportError" class="report-msg is-error">{{ reportError }}</p>
        <div class="report-actions">
          <button
            class="btn"
            type="button"
            :disabled="reportSubmitting"
            @click="closeReport"
          >
            关闭
          </button>
          <button
            class="btn btn-primary"
            type="button"
            :disabled="reportSubmitting"
            @click="submitReport"
          >
            {{ reportSubmitting ? "提交中…" : "提交举报" }}
          </button>
        </div>
      </div>
    </div>
  </main>
</template>

<style scoped>
.chat-main {
  max-width: 1180px;
  padding-top: 24px;
  padding-bottom: 48px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 280px;
  gap: 20px;
  align-items: start;
}

.chat-shell {
  display: flex;
  flex-direction: column;
  height: calc(100vh - 170px);
  min-height: 520px;
  max-height: 860px;
  background: var(--card-bg);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-sm);
  overflow: hidden;
}

.chat-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border);
}

.chat-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  color: #111c2b;
}

.chat-sub {
  margin: 3px 0 0;
  color: var(--text-secondary);
  font-size: 13px;
}

.chat-sub a {
  color: var(--accent-strong);
  font-weight: 600;
  text-decoration: none;
}

.chat-sub a:hover {
  text-decoration: underline;
}

.chat-stats {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.status-pill,
.count-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.status-pill {
  background: #f1f4f7;
  color: var(--text-secondary);
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: currentColor;
}

.status-pill.is-online {
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.status-pill.is-connecting,
.status-pill.is-reconnecting {
  background: #fff6e0;
  color: #9a6700;
}

.status-pill.is-danger,
.status-pill.is-offline {
  background: #fff0ee;
  color: var(--danger);
}

.count-pill {
  background: #f8fafb;
  border: 1px solid var(--border);
  color: var(--text-secondary);
}

.chat-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 9px 20px;
  border-bottom: 1px solid var(--border);
  font-size: 13px;
  line-height: 1.6;
}

.chat-banner.is-warn {
  background: #fff9ec;
  color: #8a5a00;
}

.chat-banner.is-danger {
  background: #fff3f1;
  color: var(--danger);
}

.chat-banner.is-info {
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.banner-btn {
  flex-shrink: 0;
  padding: 4px 12px;
  border: 1px solid currentColor;
  border-radius: 999px;
  background: transparent;
  color: inherit;
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
}

.banner-btn:hover {
  background: rgba(255, 255, 255, 0.55);
}

.chat-body {
  position: relative;
  flex: 1;
  min-height: 0;
  display: flex;
}

.chat-list {
  width: 100%;
  padding: 16px 18px 20px;
  overflow-y: auto;
  background: #f8fafb;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.history-more {
  align-self: center;
  color: var(--text-tertiary);
  font-size: 12px;
}

.history-btn {
  padding: 4px 14px;
  border: 1px solid var(--border-strong);
  border-radius: 999px;
  background: #fff;
  color: var(--text-secondary);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}

.history-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent-strong);
}

.history-btn:disabled {
  opacity: 0.6;
  cursor: wait;
}

.history-tip {
  align-self: center;
  margin: 0;
  padding: 5px 14px;
  border-radius: 999px;
  background: #fff;
  border: 1px dashed var(--border-strong);
  color: var(--text-tertiary);
  font-size: 12px;
  text-align: center;
}

.chat-empty {
  margin: auto;
  color: var(--text-tertiary);
  font-size: 14px;
}

.msg-system {
  align-self: center;
  display: flex;
  align-items: center;
  gap: 8px;
  max-width: 92%;
  padding: 4px 12px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.05);
  color: var(--text-secondary);
  font-size: 12px;
  line-height: 1.5;
}

.msg-system span {
  word-break: break-word;
}

.msg-system time {
  flex-shrink: 0;
  color: var(--text-tertiary);
  font-size: 11px;
}

.msg-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.msg-row.is-self {
  flex-direction: row-reverse;
}

.msg-avatar {
  flex-shrink: 0;
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border-radius: 11px;
  overflow: hidden;
  background: #e3ebf5;
  color: #3f5b7a;
  font-size: 14px;
  font-weight: 700;
}

.msg-avatar-img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.msg-row.is-self .msg-avatar {
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.msg-main {
  max-width: min(76%, 560px);
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.msg-row.is-self .msg-main {
  align-items: flex-end;
}

.msg-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  color: var(--text-tertiary);
  font-size: 12px;
  line-height: 1.4;
}

.msg-row.is-self .msg-meta {
  justify-content: flex-end;
}

.msg-name {
  max-width: 180px;
  overflow: hidden;
  color: var(--text-secondary);
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.msg-tag,
.msg-region {
  padding: 1px 7px;
  border-radius: 999px;
  background: #edf1f5;
  color: var(--text-secondary);
  font-size: 11px;
}

.msg-time {
  color: var(--text-tertiary);
}

.msg-bubble {
  padding: 9px 13px;
  border: 1px solid var(--border);
  border-radius: 4px 14px 14px 14px;
  background: #fff;
  color: var(--text);
  font-size: 14px;
  line-height: 1.65;
  white-space: pre-wrap;
  word-break: break-word;
  overflow-wrap: anywhere;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.03);
}

.msg-row.is-self .msg-bubble {
  border-color: transparent;
  border-radius: 14px 4px 14px 14px;
  background: linear-gradient(135deg, #2fbf8a, #21906a);
  color: #fff;
  box-shadow: 0 4px 12px rgba(18, 153, 106, 0.18);
}

.msg-quote {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-bottom: 7px;
  padding: 6px 9px;
  border-left: 3px solid var(--accent);
  border-radius: 6px;
  background: #f1f6f4;
  color: var(--text-secondary);
  font-size: 12px;
  line-height: 1.5;
  white-space: normal;
}

.msg-row.is-self .msg-quote {
  border-left-color: rgba(255, 255, 255, 0.85);
  background: rgba(255, 255, 255, 0.18);
  color: rgba(255, 255, 255, 0.92);
}

.msg-quote-name {
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.msg-quote-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  opacity: 0.9;
}

.msg-bubble-text {
  white-space: pre-wrap;
  word-break: break-word;
  overflow-wrap: anywhere;
}

.msg-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 18px;
  font-size: 12px;
}

.msg-state {
  color: var(--text-tertiary);
}

.msg-state.is-fail {
  color: var(--danger);
}

.msg-action {
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--text-tertiary);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
}

.msg-action:hover:not(:disabled) {
  color: var(--accent-strong);
}

.msg-action:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.to-bottom {
  position: absolute;
  left: 50%;
  bottom: 14px;
  transform: translateX(-50%);
  padding: 6px 14px;
  border: 1px solid var(--border-strong);
  border-radius: 999px;
  background: #fff;
  box-shadow: var(--shadow-sm);
  color: var(--accent-strong);
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}

.chat-alert {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 16px;
  border-top: 1px solid #f4d3cf;
  background: #fff6f5;
  color: var(--danger);
  font-size: 13px;
  line-height: 1.5;
}

.alert-close {
  flex-shrink: 0;
  padding: 0 4px;
  border: 0;
  background: transparent;
  color: inherit;
  font-size: 18px;
  line-height: 1;
  cursor: pointer;
}

.composer-quote {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 16px;
  border-top: 1px solid var(--border);
  background: #f5faf8;
}

.composer-quote-body {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 12px;
  line-height: 1.5;
}

.composer-quote-label {
  color: var(--accent-strong);
  font-weight: 600;
}

.composer-quote-text {
  overflow: hidden;
  color: var(--text-secondary);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.composer-quote-close {
  flex-shrink: 0;
  padding: 0 4px;
  border: 0;
  background: transparent;
  color: var(--text-tertiary);
  font-size: 18px;
  line-height: 1;
  cursor: pointer;
}

.composer-quote-close:hover {
  color: var(--text);
}

.chat-composer {
  display: flex;
  align-items: flex-end;
  gap: 10px;
  padding: 12px 16px;
  border-top: 1px solid var(--border);
  background: #fff;
}

.composer-input {
  flex: 1;
  min-width: 0;
  min-height: 68px;
  max-height: 140px;
  padding: 10px 12px;
  border: 1px solid var(--border-strong);
  border-radius: 10px;
  background: #f8fafb;
  color: var(--text);
  font: inherit;
  font-size: 14px;
  line-height: 1.6;
  resize: none;
  outline: none;
  transition: border-color 0.15s ease, box-shadow 0.15s ease, background-color 0.15s ease;
}

.composer-input:focus {
  border-color: var(--accent);
  background: #fff;
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.composer-input:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.composer-side {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
}

.composer-count {
  color: var(--text-tertiary);
  font-size: 12px;
}

.composer-count.is-over {
  color: var(--danger);
  font-weight: 600;
}

.composer-send {
  min-width: 88px;
  padding: 9px 22px;
  border-radius: 10px;
  font-size: 14px;
}

.chat-note {
  margin: 0;
  padding: 10px 16px 13px;
  border-top: 1px dashed var(--border);
  color: var(--text-tertiary);
  font-size: 12px;
  line-height: 1.7;
}

.chat-note a {
  color: var(--accent-strong);
  text-decoration: none;
}

.chat-note a:hover {
  text-decoration: underline;
}

.chat-aside {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.chat-card {
  padding: 16px;
  background: var(--card-bg);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: var(--shadow-sm);
}

.shield-btn {
  width: 100%;
  border-radius: 10px;
}

.shield-btn.is-active {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.aside-tip {
  margin: 10px 0 0;
  color: var(--text-tertiary);
  font-size: 12px;
  line-height: 1.7;
}

.aside-list,
.aside-links {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 8px;
  color: var(--text-secondary);
  font-size: 13px;
  line-height: 1.6;
}

.aside-links a {
  color: var(--accent-strong);
  font-weight: 600;
  text-decoration: none;
}

.aside-links a:hover {
  text-decoration: underline;
}

.report-mask {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: grid;
  place-items: center;
  padding: 20px;
  background: rgba(15, 23, 42, 0.45);
}

.report-dialog {
  width: min(440px, 100%);
  padding: 22px;
  border-radius: 16px;
  background: #fff;
  box-shadow: var(--shadow-md);
}

.report-title {
  margin: 0 0 14px;
  font-size: 18px;
}

.report-label {
  margin: 12px 0 6px;
  color: var(--text-secondary);
  font-size: 13px;
}

.report-preview {
  max-height: 110px;
  padding: 9px 12px;
  overflow-y: auto;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: #f8fafb;
  color: var(--text-secondary);
  font-size: 13px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}

.report-textarea {
  width: 100%;
  min-height: 88px;
  padding: 9px 12px;
  border: 1px solid var(--border-strong);
  border-radius: 10px;
  background: #f8fafb;
  color: var(--text);
  font: inherit;
  font-size: 14px;
  line-height: 1.6;
  resize: vertical;
  outline: none;
}

.report-textarea:focus {
  border-color: var(--accent);
  background: #fff;
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.report-msg {
  margin: 10px 0 0;
  font-size: 13px;
  line-height: 1.6;
}

.report-msg.is-error {
  color: var(--danger);
}

.report-msg.is-success {
  color: var(--accent-strong);
}

.report-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 16px;
}

.report-actions .btn {
  border-radius: 10px;
}

@media (max-width: 900px) {
  .chat-main {
    grid-template-columns: 1fr;
  }

  .chat-shell {
    height: auto;
    max-height: none;
    min-height: 0;
  }

  .chat-body {
    height: 56vh;
    min-height: 340px;
  }

  .chat-aside {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  }
}

@media (max-width: 600px) {
  .chat-main {
    padding-top: 16px;
    padding-bottom: 36px;
  }

  .chat-header {
    padding: 14px 16px;
  }

  .chat-title {
    font-size: 18px;
  }

  .chat-banner {
    padding: 8px 14px;
    flex-wrap: wrap;
  }

  .chat-list {
    padding: 14px 12px 18px;
  }

  .msg-main {
    max-width: 82%;
  }

  .chat-composer {
    padding: 10px 12px;
  }

  .composer-send {
    min-width: 72px;
    padding: 9px 16px;
  }

  .chat-note {
    padding: 9px 12px 12px;
  }
}

/* ---------- 樱粉像素主题覆盖 ---------- */

.chat-main {
  padding-top: 26px;
}

.chat-shell {
  background: var(--card-bg);
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  box-shadow: 6px 6px 0 var(--pixel-ink);
}

.chat-header {
  border-bottom: 2px dashed var(--border);
  background: linear-gradient(180deg, var(--accent-soft), transparent);
}

.chat-title {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text);
  font-family: var(--font-display);
  font-size: 23px;
  font-weight: 400;
}

.chat-title-icon {
  color: var(--accent-strong);
}

.chat-sub {
  color: var(--text-secondary);
}

.chat-sub a {
  color: var(--accent-strong);
}

.status-pill,
.count-pill {
  border-radius: 4px;
  border: 2px solid var(--pixel-line);
  font-family: var(--font-pixel);
  font-size: 7px;
  letter-spacing: 0.03em;
  box-shadow: 2px 2px 0 var(--pixel-shadow-soft);
}

.status-pill {
  background: var(--surface-2);
  color: var(--text-secondary);
}

.status-pill.is-online {
  background: var(--accent);
  border-color: var(--pixel-line);
  color: #fff;
}

.status-pill.is-connecting,
.status-pill.is-reconnecting {
  background: var(--star);
  color: #5d3a00;
}

.status-pill.is-danger,
.status-pill.is-offline {
  background: #ffe0e6;
  color: var(--danger);
}

[data-theme="dark"] .status-pill.is-danger,
[data-theme="dark"] .status-pill.is-offline {
  background: rgba(255, 123, 150, 0.16);
}

.count-pill {
  background: var(--card-bg);
  color: var(--text-secondary);
}

.chat-banner {
  border-bottom: 2px dashed var(--border);
  color: var(--text-secondary);
}

.chat-banner.is-warn {
  background: rgba(255, 214, 107, 0.24);
  color: #8a5a00;
}

[data-theme="dark"] .chat-banner.is-warn {
  background: rgba(255, 224, 138, 0.1);
  color: var(--star);
}

.chat-banner.is-danger {
  background: rgba(217, 67, 107, 0.1);
  color: var(--danger);
}

.chat-banner.is-info {
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.banner-btn {
  border-radius: 4px;
  border-width: 2px;
}

.chat-list {
  background:
    radial-gradient(circle at 10% 10%, rgba(255, 143, 189, 0.12), transparent 46%),
    var(--surface-2);
}

[data-theme="dark"] .chat-list {
  background:
    radial-gradient(circle at 10% 10%, rgba(255, 143, 189, 0.09), transparent 46%),
    #15101c;
}

.chat-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  color: var(--text-tertiary);
}

.chat-empty p {
  margin: 0;
}

.chat-empty :deep(.pixel-mascot) {
  opacity: 0.92;
}

.history-btn,
.history-tip {
  border: 2px solid var(--border-strong);
  border-radius: 4px;
  background: var(--card-bg);
  color: var(--text-secondary);
}

.history-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent-strong);
}

.history-tip {
  border-style: dashed;
  color: var(--text-tertiary);
}

.msg-system {
  border-radius: 4px;
  background: rgba(38, 24, 41, 0.06);
  color: var(--text-secondary);
}

[data-theme="dark"] .msg-system {
  background: rgba(255, 255, 255, 0.08);
}

.msg-system time {
  color: var(--text-tertiary);
}

.msg-avatar {
  border-radius: 6px;
  border: 2px solid var(--pixel-line);
  background: var(--accent-soft);
  color: var(--accent-strong);
  box-shadow: 2px 2px 0 var(--pixel-shadow-soft);
}

.msg-row.is-self .msg-avatar {
  background: var(--accent);
  color: #fff;
}

.msg-name {
  color: var(--text);
}

.msg-tag,
.msg-region {
  border-radius: 4px;
  border: 1px solid var(--border-strong);
  background: var(--surface-2);
  color: var(--text-secondary);
}

.msg-time {
  color: var(--text-tertiary);
}

.msg-bubble {
  border: 2px solid var(--border-strong);
  border-radius: 2px 10px 10px 10px;
  background: var(--card-bg);
  color: var(--text);
  box-shadow: 2px 2px 0 var(--pixel-shadow-soft);
}

.msg-row.is-self .msg-bubble {
  border: 2px solid var(--pixel-line);
  border-radius: 10px 2px 10px 10px;
  background: var(--accent);
  color: #fff;
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.msg-quote {
  border: 0;
  border-left: 0;
  border-radius: 4px;
  background: var(--accent-soft);
  color: var(--text-secondary);
}

.msg-row.is-self .msg-quote {
  border: 0;
  background: rgba(255, 255, 255, 0.2);
  color: #fff;
}

.msg-action {
  color: var(--text-tertiary);
}

.msg-action:hover:not(:disabled) {
  color: var(--accent-strong);
}

.msg-row.is-self .msg-action {
  color: var(--text-tertiary);
}

.to-bottom {
  border: 2px solid var(--pixel-line);
  border-radius: 4px;
  background: var(--card-bg);
  color: var(--accent-strong);
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.chat-alert {
  border-top: 2px dashed var(--border-strong);
  background: rgba(217, 67, 107, 0.08);
  color: var(--danger);
}

.composer-quote {
  border-top: 2px dashed var(--border);
  background: var(--accent-soft);
}

.composer-quote-label {
  color: var(--accent-strong);
}

.composer-quote-text {
  color: var(--text-secondary);
}

.composer-quote-close,
.alert-close {
  color: var(--text-tertiary);
}

.chat-composer {
  border-top: 2px dashed var(--border);
  background: var(--card-bg);
}

.composer-input {
  border: 2px solid var(--border-strong);
  border-radius: 6px;
  background: var(--input-bg);
  color: var(--text);
}

.composer-input::placeholder {
  color: var(--text-tertiary);
}

.composer-input:focus {
  border-color: var(--accent);
  background: var(--card-bg);
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.composer-count {
  color: var(--text-tertiary);
}

.composer-send {
  border-radius: 6px;
  padding: 8px 20px;
}

.chat-note {
  border-top: 2px dashed var(--border);
  color: var(--text-tertiary);
}

.chat-note a {
  color: var(--accent-strong);
}

.chat-card {
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--card-bg);
  box-shadow: 4px 4px 0 var(--pixel-ink);
}

.shield-btn {
  border-radius: 6px;
}

.shield-btn.is-active {
  border-color: var(--pixel-line);
  background: var(--accent);
  color: #fff;
}

.aside-tip {
  color: var(--text-tertiary);
}

.aside-list,
.aside-links {
  color: var(--text-secondary);
}

.aside-links a {
  color: var(--accent-strong);
}

.report-mask {
  background: var(--scrim);
}

.report-dialog {
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--card-bg);
  box-shadow: 6px 6px 0 var(--pixel-ink);
}

.report-title {
  color: var(--text);
  font-family: var(--font-display);
}

.report-label {
  color: var(--text-secondary);
}

.report-preview,
.report-textarea {
  border: 2px solid var(--border-strong);
  border-radius: 6px;
  background: var(--input-bg);
  color: var(--text);
}

.report-textarea:focus {
  border-color: var(--accent);
  background: var(--card-bg);
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.report-actions .btn {
  border-radius: 6px;
}

@media (max-width: 600px) {
  .chat-title {
    font-size: 20px;
  }
}
</style>
