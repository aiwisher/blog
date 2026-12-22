<script setup>
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
  watchEffect,
} from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import {
  buildCyberDebateEventsUrl,
  deleteCyberDebate,
  fetchCyberDebate,
  startCyberDebate,
  stopCyberDebate,
} from "../../api/cyberDebate";
import {
  DEBATE_SCORE_LABELS,
  DEBATE_STAGES,
  DEBATE_STATUS_META,
  TERMINAL_STATUSES,
  canManageDebate,
  computeDebateProgress,
  formatDebateArenaTime,
  formatDebateLabel,
  formatDebateMessageTime,
  readStoredUser,
  sideName,
} from "../../utils/cyberDebate";
import { pageTitle } from "../../utils/siteConfig";

const DEFAULT_HOST_TIP = "本场辩论尚未开始。点击「开始辩论」后，主持人将在这里为你播报赛程。";

const route = useRoute();
const router = useRouter();
const debateId = computed(() => String(route.params.id || ""));

const debate = ref(null);
const displayMessages = ref([]);
const knownIds = new Set();
const loading = ref(true);
const errorMsg = ref("");
const starting = ref(false);
const reconnectLabel = ref(false);
const streamingHint = ref(false);
const transcriptEl = ref(null);
const showJumpLatest = ref(false);
const currentUser = ref(readStoredUser());
const toast = ref({ show: false, text: "", type: "success" });

let toastTimer = null;
let eventSource = null;
let openToken = 0;

const statusMeta = computed(
  () => DEBATE_STATUS_META[debate.value?.status] || DEBATE_STATUS_META.draft
);
const scoreLabel = computed(() => {
  if (reconnectLabel.value) return "连接恢复中";
  return DEBATE_SCORE_LABELS[debate.value?.status] || DEBATE_SCORE_LABELS.draft;
});
const canManage = computed(() => canManageDebate(debate.value, currentUser.value));
const formalCount = computed(
  () => displayMessages.value.filter((m) => typeof m.id === "number").length
);
const hostTip = computed(() => {
  let latest = "";
  for (const m of displayMessages.value) {
    if (m.role === "host") latest = m.content;
  }
  return latest || DEFAULT_HOST_TIP;
});
const progress = computed(() => computeDebateProgress(debate.value));
const stageList = computed(
  () => DEBATE_STAGES[debate.value?.format] || DEBATE_STAGES.standard
);
const verdictTitle = computed(() => {
  const r = debate.value?.result;
  if (!r) return "";
  return r.winner === "平局" ? "本场比赛平局" : `${r.winner}获胜`;
});

function showToast(text, type = "success") {
  toast.value = { show: true, text, type };
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => {
    toast.value.show = false;
  }, 3600);
}

function handleAuthChanged() {
  currentUser.value = readStoredUser();
}

function clearTempMessages() {
  if (!displayMessages.value.some((m) => typeof m.id === "string")) return;
  displayMessages.value = displayMessages.value.filter((m) => typeof m.id !== "string");
  streamingHint.value = false;
}

function isNearBottom() {
  const el = transcriptEl.value;
  if (!el) return true;
  return el.scrollHeight - el.scrollTop - el.clientHeight < 140;
}

function scrollToBottom(smooth = false) {
  const el = transcriptEl.value;
  if (!el) return;
  el.scrollTo({ top: el.scrollHeight, behavior: smooth ? "smooth" : "auto" });
}

function onTranscriptScroll() {
  const el = transcriptEl.value;
  if (!el) return;
  showJumpLatest.value = el.scrollHeight - el.scrollTop - el.clientHeight > 100;
}

async function afterAppend(nearBottomBefore) {
  await nextTick();
  if (nearBottomBefore) scrollToBottom(false);
  onTranscriptScroll();
}

function closeEvents() {
  if (eventSource) {
    eventSource.close();
    eventSource = null;
  }
}

async function loadDebate({ silent = false } = {}) {
  const token = ++openToken;
  if (!silent) {
    loading.value = true;
    errorMsg.value = "";
  }
  closeEvents();
  reconnectLabel.value = false;
  try {
    const data = await fetchCyberDebate(debateId.value);
    if (token !== openToken) return;
    debate.value = data;
    knownIds.clear();
    const list = [];
    const messages = Array.isArray(data.messages) ? data.messages : [];
    for (const m of messages) {
      if (knownIds.has(m.id)) continue;
      knownIds.add(m.id);
      list.push({ ...m, streaming: false });
    }
    displayMessages.value = list;
    streamingHint.value = false;
    if (data.status === "running") {
      connectEvents(data.id);
    }
    await nextTick();
    scrollToBottom(false);
    onTranscriptScroll();
  } catch (err) {
    if (token !== openToken) return;
    if (!silent) {
      errorMsg.value = err.message || "打开比赛失败";
      debate.value = null;
      displayMessages.value = [];
    }
  } finally {
    if (token === openToken) loading.value = false;
  }
}

function connectEvents(id) {
  closeEvents();
  const es = new EventSource(buildCyberDebateEventsUrl(id));
  eventSource = es;

  es.onmessage = (event) => {
    if (eventSource !== es) return;
    let payload;
    try {
      payload = JSON.parse(event.data);
    } catch {
      return;
    }
    handleStreamEvent(payload);
  };

  es.onerror = () => {
    if (eventSource !== es) return;
    const d = debate.value;
    if (!d || d.id !== id || d.status !== "running") return;
    reconnectLabel.value = true;
  };
}

function handleStreamEvent(payload) {
  if (!payload || !payload.type) return;
  const data = payload.data || {};
  switch (payload.type) {
    case "connected":
      return;
    case "message":
      handleFormalMessage(data);
      return;
    case "message_start":
      handleMessageStart(data);
      return;
    case "message_delta":
      handleMessageDelta(data);
      return;
    case "message_end":
      handleMessageEnd(data);
      return;
    case "status":
      handleStatusEvent(data);
      return;
    case "verdict":
      handleVerdictEvent(data);
      return;
    case "error":
      streamingHint.value = false;
      showToast(data.message || "比赛出现错误", "error");
      return;
    default:
      return;
  }
}

function handleFormalMessage(msg) {
  clearTempMessages();
  if (!debate.value || !msg || msg.id == null) return;
  if (knownIds.has(msg.id)) return;
  knownIds.add(msg.id);
  const near = isNearBottom();
  displayMessages.value.push({ ...msg, streaming: false });
  afterAppend(near);
}

function handleMessageStart(data) {
  if (!data || !data.id) return;
  const near = isNearBottom();
  displayMessages.value.push({
    ...data,
    created_at: data.created_at || new Date().toISOString(),
    streaming: true,
  });
  streamingHint.value = true;
  afterAppend(near);
}

function handleMessageDelta(data) {
  if (!data || !data.id) return;
  const temp = displayMessages.value.find((m) => String(m.id) === String(data.id));
  if (!temp) return;
  const near = isNearBottom();
  temp.content = (temp.content || "") + (data.content || "");
  afterAppend(near);
}

function handleMessageEnd(data) {
  if (!data || !data.id) return;
  const temp = displayMessages.value.find((m) => String(m.id) === String(data.id));
  if (temp) temp.streaming = false;
  streamingHint.value = false;
}

function handleStatusEvent(data) {
  const d = debate.value;
  if (!d) return;
  reconnectLabel.value = false;
  if (data.status) d.status = data.status;
  if (typeof data.stage === "string") d.stage = data.stage;
  if (TERMINAL_STATUSES.has(d.status)) {
    streamingHint.value = false;
    closeEvents();
    loadDebate({ silent: true });
  }
}

function handleVerdictEvent(verdict) {
  if (!debate.value || !verdict) return;
  debate.value.result = verdict;
}

function stageState(index) {
  const { activeIndex, allDone } = progress.value;
  if (allDone || (activeIndex >= 0 && index < activeIndex)) return "done";
  if (!allDone && index === activeIndex) return "active";
  return "";
}

async function handleStart() {
  const d = debate.value;
  if (!d || starting.value) return;
  if (!currentUser.value) {
    showToast("请先登录后再开始比赛", "error");
    return;
  }
  starting.value = true;
  try {
    await startCyberDebate(d.id);
    d.status = "running";
    d.stage = "准备开场";
    reconnectLabel.value = false;
    connectEvents(d.id);
    showToast("比赛开始，正反方蛐蛐入场");
  } catch (err) {
    showToast(err.message || "开始比赛失败", "error");
  } finally {
    starting.value = false;
  }
}

async function handleStop() {
  const d = debate.value;
  if (!d || d.status !== "running") return;
  if (!window.confirm("确定要停止本场辩论吗？已生成的发言仍会保留。")) return;
  try {
    await stopCyberDebate(d.id);
    showToast("正在停止比赛…");
  } catch (err) {
    showToast(err.message || "停止比赛失败", "error");
  }
}

async function handleDelete() {
  const d = debate.value;
  if (!d) return;
  const tip =
    d.status === "running"
      ? "比赛正在进行中，删除会同时停止比赛，确定删除吗？"
      : "确定删除这场比赛吗？删除后无法恢复。";
  if (!window.confirm(tip)) return;
  try {
    await deleteCyberDebate(d.id);
    router.push({ name: "arena" });
  } catch (err) {
    showToast(err.message || "删除比赛失败", "error");
  }
}

watch(debateId, (id, oldId) => {
  if (id && id !== oldId) loadDebate();
});

watchEffect(() => {
  document.title = pageTitle("赛博斗蛐蛐");
});

onMounted(() => {
  window.addEventListener("auth-changed", handleAuthChanged);
  loadDebate().then(() => {
    if (route.query.start_error) {
      showToast("开始比赛失败，已保存为草稿，可稍后重试", "error");
      router.replace({ name: "arena-debate", params: { id: debateId.value } });
    }
  });
});

onBeforeUnmount(() => {
  openToken++;
  closeEvents();
  clearTimeout(toastTimer);
  window.removeEventListener("auth-changed", handleAuthChanged);
});
</script>

<template>
  <main class="container arena-main">
    <div class="arena-top">
      <RouterLink class="ghost-button" :to="{ name: 'arena' }">← 返回斗蛐蛐大厅</RouterLink>
      <div class="arena-actions">
        <span v-if="debate" class="status-badge" :class="statusMeta.className">
          <i></i>{{ statusMeta.label }}
        </span>
        <button
          v-if="debate && debate.status === 'running' && canManage"
          class="btn btn-stop"
          type="button"
          @click="handleStop"
        >
          停止比赛
        </button>
        <button
          v-if="debate && canManage"
          class="btn btn-danger-ghost"
          type="button"
          @click="handleDelete"
        >
          删除
        </button>
        <RouterLink class="btn btn-secondary" :to="{ name: 'arena' }">新建辩论</RouterLink>
      </div>
    </div>

    <p v-if="loading" class="empty-tip">正在打开赛场…</p>

    <div v-else-if="errorMsg" class="error-box">
      <p>{{ errorMsg }}</p>
      <div class="error-actions">
        <button class="btn btn-secondary" type="button" @click="loadDebate()">重新加载</button>
        <RouterLink class="btn btn-primary" :to="{ name: 'arena' }">返回大厅</RouterLink>
      </div>
    </div>

    <template v-else-if="debate">
      <div class="motion-block">
        <span class="kicker">本场辩题</span>
        <h1>{{ debate.motion }}</h1>
        <p class="motion-meta">
          <span>{{ formatDebateLabel(debate.format) }}</span>
          · <span>{{ formatDebateArenaTime(debate.created_at) }}</span>
          · <span>AI 驱动</span>
        </p>
      </div>

      <div class="scoreboard">
        <div class="team team-pro">
          <span class="team-badge">正</span>
          <div class="team-info">
            <span class="team-name">正方 · <small>AFFIRMATIVE</small></span>
            <p class="team-stance">{{ debate.pro_stance }}</p>
          </div>
          <div class="team-score">{{ debate.result ? debate.result.pro_score : "—" }}</div>
        </div>
        <div class="scoreboard-mid">
          <strong>VS</strong>
          <span>{{ scoreLabel }}</span>
        </div>
        <div class="team team-con">
          <div class="team-score">{{ debate.result ? debate.result.con_score : "—" }}</div>
          <div class="team-info">
            <span class="team-name">反方 · <small>NEGATIVE</small></span>
            <p class="team-stance">{{ debate.con_stance }}</p>
          </div>
          <span class="team-badge">反</span>
        </div>
      </div>

      <div v-if="debate.status === 'draft'" class="panel draft-panel">
        <span class="draft-icon" aria-hidden="true">▶</span>
        <div class="draft-text">
          <h3>赛场已就绪</h3>
          <p>双方蛐蛐与中立评委已待命，开始后将实时流式输出整个辩论过程。</p>
        </div>
        <button
          v-if="canManage"
          class="btn btn-primary"
          type="button"
          :disabled="starting"
          @click="handleStart"
        >
          {{ starting ? "正在入场…" : "开始辩论 →" }}
        </button>
        <RouterLink
          v-else-if="!currentUser"
          class="btn btn-secondary"
          :to="{ name: 'login', query: { redirect: route.fullPath } }"
        >
          登录后操作
        </RouterLink>
        <span v-else class="draft-note">仅创建者或管理员可以开始</span>
      </div>

      <div v-if="debate.result" class="verdict-panel">
        <span class="verdict-star" aria-hidden="true">★</span>
        <div class="verdict-body">
          <span class="kicker">FINAL VERDICT</span>
          <h3>{{ verdictTitle }}</h3>
          <p>{{ debate.result.summary }}</p>
          <div class="best-debater">
            最佳辩手 <strong>{{ debate.result.best_debater || "—" }}</strong>
          </div>
        </div>
      </div>

      <div class="arena-layout">
        <section class="panel transcript-panel">
          <div class="transcript-head">
            <div class="transcript-title">
              <span class="live-dot" :class="{ active: debate.status === 'running' }"></span>
              <h3>比赛实况</h3>
            </div>
            <span class="message-count">{{ formalCount }} 条发言</span>
          </div>

          <div class="transcript-wrap">
            <div ref="transcriptEl" class="transcript" @scroll="onTranscriptScroll">
              <div v-if="displayMessages.length === 0" class="transcript-empty">
                <span class="empty-mark">辩</span>
                <strong>等待双方登场</strong>
                <p>比赛开始后，主持人、正反方辩手和评委的发言将在这里实时呈现。</p>
              </div>

              <template v-for="msg in displayMessages" :key="msg.id">
                <div v-if="msg.role === 'host'" class="msg msg-host">
                  <div class="host-pill">
                    <p>{{ msg.content }}</p>
                  </div>
                </div>

                <div v-else-if="msg.role === 'judge'" class="msg msg-judge">
                  <div class="judge-card">
                    <div class="judge-head">
                      <span class="judge-title">★ 评委点评</span>
                      <span class="msg-time">{{ formatDebateMessageTime(msg.created_at) }}</span>
                    </div>
                    <p class="judge-content">{{ msg.content }}</p>
                  </div>
                </div>

                <div
                  v-else
                  class="msg msg-debater"
                  :class="[
                    msg.side === 'con' ? 'msg-con' : 'msg-pro',
                    { streaming: msg.streaming },
                  ]"
                >
                  <div class="msg-avatar">{{ msg.speaker }}</div>
                  <div class="msg-body">
                    <div class="msg-meta">
                      <span class="msg-speaker">{{ sideName(msg.side) }}{{ msg.speaker }}</span>
                      <span class="msg-time">{{ formatDebateMessageTime(msg.created_at) }}</span>
                      <span v-if="msg.stage" class="msg-stage">{{ msg.stage }}</span>
                    </div>
                    <div class="msg-bubble">
                      <p class="msg-content">
                        {{ msg.content }}<span v-if="msg.streaming" class="cursor"></span>
                      </p>
                    </div>
                  </div>
                </div>
              </template>
            </div>

            <button
              v-if="showJumpLatest"
              class="jump-latest"
              type="button"
              @click="scrollToBottom(true)"
            >
              回到最新 ↓
            </button>
          </div>

          <div v-if="streamingHint" class="streaming-hint">
            <i></i>AI 正在组织语言
          </div>
        </section>

        <aside class="arena-side">
          <div class="panel side-card">
            <div class="side-head">
              <h3>赛程进度</h3>
              <span class="progress-percent">{{ progress.percent }}%</span>
            </div>
            <div class="progress-track">
              <div class="progress-bar" :style="{ width: `${progress.percent}%` }"></div>
            </div>
            <ol class="stage-list">
              <li
                v-for="(label, i) in stageList"
                :key="`${label}-${i}`"
                class="stage-item"
                :class="stageState(i)"
              >
                <span class="stage-marker">
                  {{ stageState(i) === "done" ? "✓" : stageState(i) === "active" ? "●" : i + 1 }}
                </span>
                <span class="stage-name">{{ label }}</span>
              </li>
            </ol>
          </div>

          <div class="panel side-card">
            <h3>赛场信息</h3>
            <dl class="info-list">
              <div>
                <dt>赛制</dt>
                <dd>{{ formatDebateLabel(debate.format) }}</dd>
              </div>
              <div>
                <dt>模型</dt>
                <dd>DeepSeek</dd>
              </div>
              <div>
                <dt>状态</dt>
                <dd>{{ statusMeta.label }}</dd>
              </div>
              <div>
                <dt>比赛编号</dt>
                <dd>{{ (debate.id || "").slice(0, 8) }}</dd>
              </div>
            </dl>
          </div>

          <div class="panel side-card host-tip-card">
            <h3>主持人提示</h3>
            <p>{{ hostTip }}</p>
          </div>
        </aside>
      </div>
    </template>

    <div v-if="toast.show" class="arena-toast" :class="toast.type">{{ toast.text }}</div>
  </main>
</template>

<style scoped>
.arena-main {
  padding-top: 20px;
  padding-bottom: 56px;
}

.arena-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.arena-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.ghost-button {
  display: inline-flex;
  align-items: center;
  padding: 7px 12px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: var(--text-secondary);
  font-size: 13px;
  font-weight: 600;
  text-decoration: none;
  transition: all 0.15s ease;
}

.ghost-button:hover {
  background: #fff;
  color: var(--accent-strong);
}

.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 8px 15px;
  border-radius: 10px;
  border: 1px solid transparent;
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  transition: all 0.15s ease;
}

.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-primary {
  background: linear-gradient(135deg, #2fbf8a, #16855f);
  color: #fff;
  box-shadow: 0 6px 14px rgba(18, 153, 106, 0.24);
}

.btn-primary:hover:not(:disabled) {
  filter: brightness(1.04);
}

.btn-secondary {
  background: #fff;
  border-color: var(--border-strong);
  color: var(--text-secondary);
}

.btn-secondary:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent-strong);
}

.btn-stop {
  background: #fff;
  border-color: #f0c4bd;
  color: #c0352c;
}

.btn-stop:hover:not(:disabled) {
  background: #fdf1ef;
}

.btn-danger-ghost {
  background: transparent;
  border-color: transparent;
  color: var(--text-tertiary);
}

.btn-danger-ghost:hover:not(:disabled) {
  background: #fdf1ef;
  color: var(--danger);
}

.status-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  background: #eef3f5;
  color: var(--text-secondary);
}

.status-badge i {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: currentColor;
}

.status-badge.running {
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.status-badge.completed {
  background: #eaf2ff;
  color: #3563b8;
}

.status-badge.failed {
  background: #fdecea;
  color: var(--danger);
}

.status-badge.stopped {
  background: #f2f0e8;
  color: #8a7a4a;
}

.kicker {
  display: inline-flex;
  align-items: center;
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--accent-strong);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.08em;
}

.motion-block {
  margin: 14px 0 6px;
}

.motion-block h1 {
  margin: 8px 0 6px;
  font-size: clamp(24px, 3.2vw, 34px);
  line-height: 1.3;
  color: #111c2b;
}

.motion-meta {
  margin: 0;
  color: var(--text-tertiary);
  font-size: 13px;
}

.scoreboard {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 110px minmax(0, 1fr);
  gap: 14px;
  align-items: stretch;
  margin: 18px 0;
}

.team {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 15px 16px;
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  background: #fff;
  box-shadow: var(--shadow-sm);
}

.team-pro {
  border-left: 4px solid var(--accent);
}

.team-con {
  border-right: 4px solid #de5d47;
}

.team-badge {
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  border-radius: 10px;
  color: #fff;
  font-size: 17px;
  font-weight: 800;
}

.team-pro .team-badge {
  background: linear-gradient(135deg, #34c08b, #16855f);
}

.team-con .team-badge {
  background: linear-gradient(135deg, #f08a6c, #cf4f3b);
}

.team-info {
  flex: 1;
  min-width: 0;
}

.team-con .team-info {
  text-align: right;
}

.team-name {
  font-size: 14px;
  font-weight: 700;
  color: #111c2b;
}

.team-name small {
  color: var(--text-tertiary);
  font-size: 10px;
  font-weight: 500;
  letter-spacing: 0.08em;
}

.team-stance {
  margin: 4px 0 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  color: var(--text-secondary);
  font-size: 12px;
}

.team-score {
  min-width: 42px;
  text-align: center;
  font-size: 30px;
  font-weight: 800;
  line-height: 1;
  color: #111c2b;
}

.team-pro .team-score {
  color: var(--accent-strong);
}

.team-con .team-score {
  color: #c24a36;
}

.scoreboard-mid {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  color: var(--text-secondary);
}

.scoreboard-mid strong {
  font-size: 20px;
  font-style: italic;
  color: #111c2b;
}

.scoreboard-mid span {
  font-size: 12px;
  text-align: center;
}

.panel {
  background: var(--card-bg);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-sm);
}

.draft-panel {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 16px 18px;
  margin: 14px 0;
}

.draft-icon {
  width: 38px;
  height: 38px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  border-radius: 12px;
  background: var(--accent-soft);
  color: var(--accent-strong);
  font-size: 15px;
}

.draft-text {
  flex: 1;
  min-width: 0;
}

.draft-text h3 {
  margin: 0 0 2px;
  font-size: 15px;
  color: #111c2b;
}

.draft-text p {
  margin: 0;
  color: var(--text-secondary);
  font-size: 13px;
}

.draft-note {
  color: var(--text-tertiary);
  font-size: 12px;
}

.verdict-panel {
  display: flex;
  gap: 14px;
  padding: 18px 20px;
  margin: 14px 0;
  border: 1px solid #f0deb4;
  border-radius: var(--radius-lg);
  background: linear-gradient(135deg, #fffdf5, #fff7e3);
  box-shadow: 0 10px 24px rgba(184, 134, 11, 0.1);
}

.verdict-star {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  border-radius: 12px;
  background: #f6e3ae;
  color: #9a6b00;
  font-size: 20px;
}

.verdict-body .kicker {
  background: #f8e9bd;
  color: #8a5f00;
}

.verdict-body h3 {
  margin: 6px 0;
  font-size: 20px;
  color: #5b4100;
}

.verdict-body p {
  margin: 0 0 8px;
  color: #6b5620;
  font-size: 14px;
}

.best-debater {
  color: #7a6326;
  font-size: 13px;
}

.best-debater strong {
  color: #5b4100;
}

.arena-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 300px;
  gap: 20px;
  align-items: start;
  margin-top: 16px;
}

.transcript-panel {
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.transcript-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 18px;
  border-bottom: 1px solid var(--border);
}

.transcript-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.transcript-title h3 {
  margin: 0;
  font-size: 16px;
  color: #111c2b;
}

.live-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: #cfd8dd;
}

.live-dot.active {
  background: #e0483a;
  box-shadow: 0 0 0 4px rgba(224, 72, 58, 0.14);
  animation: pulse 1.5s ease-in-out infinite;
}

.message-count {
  color: var(--text-tertiary);
  font-size: 12px;
}

.transcript-wrap {
  position: relative;
}

.transcript {
  height: 560px;
  max-height: 62vh;
  min-height: 360px;
  overflow-y: auto;
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  background: linear-gradient(180deg, #fbfdfd, #f7faf9);
}

.transcript-empty {
  margin: auto;
  padding: 24px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  text-align: center;
  color: var(--text-secondary);
}

.empty-mark {
  width: 48px;
  height: 48px;
  display: grid;
  place-items: center;
  margin-bottom: 4px;
  border-radius: 15px;
  background: var(--accent-soft);
  color: var(--accent-strong);
  font-size: 22px;
  font-weight: 800;
}

.transcript-empty strong {
  color: #111c2b;
  font-size: 15px;
}

.transcript-empty p {
  margin: 0;
  max-width: 340px;
  font-size: 13px;
}

.msg {
  width: 100%;
}

.msg-host {
  display: flex;
  justify-content: center;
}

.host-pill {
  max-width: 88%;
  padding: 8px 16px;
  border-radius: 999px;
  background: #edf2f4;
  color: var(--text-secondary);
  font-size: 13px;
  text-align: center;
}

.host-pill p {
  margin: 0;
}

.judge-card {
  padding: 16px 18px;
  border: 1px solid #f0deb4;
  border-radius: 14px;
  background: linear-gradient(135deg, #fffdf7, #fff8e8);
  box-shadow: 0 4px 14px rgba(184, 134, 11, 0.08);
}

.judge-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 8px;
}

.judge-title {
  color: #9a6b00;
  font-size: 14px;
  font-weight: 700;
}

.judge-content {
  margin: 0;
  white-space: pre-line;
  color: #4b3a15;
  font-size: 14px;
  line-height: 1.75;
}

.msg-debater {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.msg-debater.msg-con {
  flex-direction: row-reverse;
}

.msg-avatar {
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  border-radius: 11px;
  font-size: 12px;
  font-weight: 700;
}

.msg-pro .msg-avatar {
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.msg-con .msg-avatar {
  background: #fdf0ec;
  color: #b9442f;
}

.msg-body {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  max-width: calc(100% - 48px);
}

.msg-con .msg-body {
  align-items: flex-end;
}

.msg-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  font-size: 12px;
}

.msg-con .msg-meta {
  justify-content: flex-end;
}

.msg-speaker {
  font-weight: 700;
  color: #111c2b;
}

.msg-time {
  color: var(--text-tertiary);
}

.msg-stage {
  padding: 1px 6px;
  border-radius: 5px;
  background: #eef3f5;
  color: var(--text-secondary);
  font-size: 11px;
}

.msg-bubble {
  max-width: 100%;
  padding: 11px 14px;
  border-radius: 14px;
  background: #fff;
  box-shadow: var(--shadow-sm);
}

.msg-pro .msg-bubble {
  border: 1px solid #d7efe4;
  border-top-left-radius: 4px;
}

.msg-con .msg-bubble {
  border: 1px solid #f6d9d1;
  border-top-right-radius: 4px;
}

.msg-content {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  color: var(--text);
  font-size: 14px;
  line-height: 1.75;
}

.msg-debater.streaming .msg-content {
  color: var(--text-secondary);
}

.cursor {
  display: inline-block;
  width: 2px;
  height: 1em;
  margin-left: 2px;
  vertical-align: -2px;
  background: var(--accent);
  animation: blink 1s steps(2) infinite;
}

.msg-con .cursor {
  background: #de5d47;
}

.jump-latest {
  position: absolute;
  right: 16px;
  bottom: 14px;
  padding: 6px 12px;
  border: 1px solid var(--border-strong);
  border-radius: 999px;
  background: #fff;
  color: var(--text-secondary);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
  box-shadow: var(--shadow-sm);
}

.jump-latest:hover {
  border-color: var(--accent);
  color: var(--accent-strong);
}

.streaming-hint {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 18px;
  border-top: 1px solid var(--border);
  background: #fff;
  color: var(--text-secondary);
  font-size: 12px;
}

.streaming-hint i {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--accent);
  animation: pulse 1.2s ease-in-out infinite;
}

.arena-side {
  display: flex;
  flex-direction: column;
  gap: 14px;
  position: sticky;
  top: 84px;
}

.side-card {
  padding: 16px;
}

.side-card h3 {
  margin: 0 0 12px;
  font-size: 15px;
  color: #111c2b;
}

.side-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
}

.side-head h3 {
  margin: 0;
}

.progress-percent {
  color: var(--accent-strong);
  font-size: 13px;
  font-weight: 700;
}

.progress-track {
  height: 7px;
  margin-bottom: 12px;
  border-radius: 999px;
  background: #eaf0f2;
  overflow: hidden;
}

.progress-bar {
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, #34c08b, #16855f);
  transition: width 0.35s ease;
}

.stage-list {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.stage-item {
  display: flex;
  align-items: center;
  gap: 9px;
  color: var(--text-tertiary);
  font-size: 13px;
}

.stage-marker {
  width: 20px;
  height: 20px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  border-radius: 50%;
  background: #f0f4f6;
  color: var(--text-tertiary);
  font-size: 10px;
  font-weight: 700;
}

.stage-item.done {
  color: var(--text-secondary);
}

.stage-item.done .stage-marker {
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.stage-item.active {
  color: #111c2b;
  font-weight: 600;
}

.stage-item.active .stage-marker {
  background: var(--accent-soft);
  color: var(--accent-strong);
  box-shadow: 0 0 0 4px rgba(47, 174, 126, 0.12);
  animation: pulse 1.5s ease-in-out infinite;
}

.info-list {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.info-list > div {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  font-size: 13px;
}

.info-list dt {
  color: var(--text-tertiary);
}

.info-list dd {
  margin: 0;
  color: var(--text-secondary);
  text-align: right;
  word-break: break-all;
}

.host-tip-card p {
  margin: 0;
  color: var(--text-secondary);
  font-size: 13px;
  line-height: 1.7;
}

.empty-tip {
  margin: 24px 0;
  padding: 36px 18px;
  text-align: center;
  color: var(--text-secondary);
  font-size: 14px;
}

.error-box {
  margin: 28px 0;
  padding: 22px;
  border: 1px solid #f3c9c4;
  border-radius: var(--radius);
  background: #fff6f4;
  color: var(--danger);
  text-align: center;
}

.error-box p {
  margin: 0 0 12px;
}

.error-actions {
  display: flex;
  justify-content: center;
  gap: 8px;
}

.arena-toast {
  position: fixed;
  left: 50%;
  bottom: 28px;
  transform: translateX(-50%);
  z-index: 80;
  padding: 10px 18px;
  border-radius: 999px;
  background: #1f2933;
  color: #fff;
  font-size: 13px;
  box-shadow: var(--shadow-md);
}

.arena-toast.error {
  background: #b93a31;
}

@keyframes blink {
  50% {
    opacity: 0;
  }
}

@keyframes pulse {
  50% {
    opacity: 0.55;
  }
}

@media (max-width: 980px) {
  .arena-layout {
    grid-template-columns: 1fr;
  }

  .arena-side {
    position: static;
  }
}

@media (max-width: 720px) {
  .scoreboard {
    grid-template-columns: 1fr;
  }

  .team-con {
    flex-direction: row;
    border-right: 1px solid var(--border);
    border-left: 4px solid #de5d47;
  }

  .team-con .team-info {
    text-align: left;
  }

  .draft-panel {
    flex-direction: column;
    align-items: flex-start;
  }
}

@media (max-width: 560px) {
  .transcript {
    height: 460px;
    padding: 14px;
  }

  .msg-body {
    max-width: calc(100% - 46px);
  }
}

/* ---------- 樱粉像素主题覆盖 ---------- */

.arena-main {
  padding-top: 24px;
}

.arena-top {
  padding: 10px 14px;
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--card-bg);
  box-shadow: 4px 4px 0 var(--pixel-ink);
}

.ghost-button {
  border: 2px solid transparent;
  border-radius: 4px;
  color: var(--text-secondary);
  font-weight: 600;
}

.ghost-button:hover {
  border-color: var(--border-strong);
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.btn {
  border: 2px solid var(--pixel-line);
  border-radius: 6px;
  background: var(--card-bg);
  color: var(--text);
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.btn:hover:not(:disabled) {
  transform: translate(-1px, -1px);
  box-shadow: 3px 3px 0 var(--pixel-ink);
}

.btn-primary {
  background: var(--accent);
  color: #fff;
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.btn-primary:hover:not(:disabled) {
  background: var(--accent-strong);
  filter: none;
}

.btn-secondary {
  border-color: var(--pixel-line);
  background: var(--card-bg);
  color: var(--text-secondary);
}

.btn-secondary:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent-strong);
}

.btn-stop {
  border-color: var(--pixel-line);
  background: #ffe4ea;
  color: var(--danger);
}

.btn-stop:hover:not(:disabled) {
  background: var(--danger);
  color: #fff;
}

[data-theme="dark"] .btn-stop {
  background: rgba(255, 123, 150, 0.14);
}

.btn-danger-ghost {
  border-color: transparent;
  background: transparent;
  box-shadow: none;
  color: var(--text-tertiary);
}

.btn-danger-ghost:hover:not(:disabled) {
  border-color: var(--border-strong);
  background: rgba(217, 67, 107, 0.1);
  color: var(--danger);
  box-shadow: none;
  transform: none;
}

.status-badge {
  border: 2px solid var(--pixel-line);
  border-radius: 4px;
  background: var(--surface-2);
  color: var(--text-secondary);
  box-shadow: 2px 2px 0 var(--pixel-shadow-soft);
}

.status-badge.running {
  background: var(--accent);
  color: #fff;
}

.status-badge.completed {
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.status-badge.failed {
  background: #ffe0e6;
  color: var(--danger);
}

.status-badge.stopped {
  background: var(--surface-2);
  color: var(--text-tertiary);
}

.kicker {
  border: 2px solid var(--pixel-line);
  border-radius: 4px;
  background: var(--accent-soft);
  color: var(--accent-strong);
  font-family: var(--font-display);
  font-size: 12px;
  font-weight: 400;
  letter-spacing: 0.02em;
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.motion-block {
  margin: 20px 2px 8px;
}

.motion-block h1 {
  color: var(--text);
  font-family: var(--font-display);
  font-weight: 400;
  letter-spacing: 0.01em;
}

.motion-meta {
  color: var(--text-tertiary);
}

.scoreboard {
  gap: 16px;
}

.team {
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--card-bg);
  box-shadow: 4px 4px 0 var(--pixel-ink);
}

.team-pro {
  border-left: 2px solid var(--pixel-line);
}

.team-con {
  border-right: 2px solid var(--pixel-line);
}

.team-badge {
  border: 2px solid var(--pixel-line);
  border-radius: 6px;
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.team-pro .team-badge {
  background: var(--accent);
  color: #fff;
}

.team-con .team-badge {
  background: var(--con);
  color: var(--card-bg);
}

.team-name {
  color: var(--text);
  font-family: var(--font-display);
  font-size: 16px;
  font-weight: 400;
}

.team-name small {
  font-family: var(--font-pixel);
  font-size: 7px;
  color: var(--text-tertiary);
}

.team-stance {
  color: var(--text-secondary);
}

.team-score {
  font-family: var(--font-display);
  color: var(--text);
}

.team-pro .team-score {
  color: var(--accent-strong);
}

.team-con .team-score {
  color: var(--con-strong);
}

.scoreboard-mid strong {
  color: var(--accent-strong);
  font-family: var(--font-pixel);
  font-size: 13px;
  font-style: normal;
}

.scoreboard-mid span {
  color: var(--text-secondary);
}

.panel {
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--card-bg);
  box-shadow: 4px 4px 0 var(--pixel-ink);
}

.draft-panel {
  border-style: dashed;
  background: var(--surface-2);
}

.draft-icon {
  border: 2px solid var(--pixel-line);
  border-radius: 6px;
  background: var(--accent);
  color: #fff;
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.draft-text h3,
.verdict-body h3 {
  font-family: var(--font-display);
  font-weight: 400;
  color: var(--text);
}

.draft-text p,
.draft-note {
  color: var(--text-secondary);
}

.verdict-panel {
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background:
    linear-gradient(135deg, rgba(255, 246, 214, 0.9), rgba(255, 228, 240, 0.9)),
    var(--card-bg);
  box-shadow: 4px 4px 0 var(--pixel-ink);
}

[data-theme="dark"] .verdict-panel {
  background:
    linear-gradient(135deg, rgba(255, 224, 138, 0.12), rgba(255, 143, 189, 0.1)),
    var(--card-bg);
}

.verdict-star {
  border: 2px solid var(--pixel-line);
  border-radius: 6px;
  background: var(--star);
  color: #5d3a00;
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.verdict-body .kicker {
  border-color: var(--border-strong);
  background: var(--accent-soft);
  color: var(--accent-strong);
  box-shadow: none;
}

.verdict-body h3 {
  color: var(--text);
}

.verdict-body p,
.best-debater {
  color: var(--text-secondary);
}

.best-debater strong {
  color: var(--accent-strong);
}

.transcript-head {
  border-bottom: 2px dashed var(--border);
}

.transcript-title h3 {
  color: var(--text);
  font-family: var(--font-display);
  font-size: 19px;
  font-weight: 400;
}

.live-dot {
  background: var(--text-tertiary);
}

.live-dot.active {
  background: var(--accent);
  box-shadow: 0 0 0 4px var(--accent-soft);
}

.message-count {
  color: var(--text-tertiary);
}

.transcript {
  background:
    radial-gradient(circle at 12% 8%, rgba(255, 143, 189, 0.14), transparent 42%),
    var(--surface-2);
}

[data-theme="dark"] .transcript {
  background:
    radial-gradient(circle at 12% 8%, rgba(255, 143, 189, 0.1), transparent 42%),
    #15101c;
}

.transcript-empty {
  color: var(--text-secondary);
}

.empty-mark {
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--accent);
  color: #fff;
  box-shadow: 3px 3px 0 var(--pixel-ink);
  font-family: var(--font-display);
}

.transcript-empty strong {
  color: var(--text);
  font-family: var(--font-display);
  font-size: 18px;
  font-weight: 400;
}

.host-pill {
  border: 2px dashed var(--border-strong);
  border-radius: 4px;
  background: var(--card-bg);
  color: var(--text-secondary);
}

.judge-card {
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background:
    linear-gradient(135deg, rgba(255, 248, 224, 0.92), rgba(255, 233, 244, 0.92)),
    var(--card-bg);
  box-shadow: 4px 4px 0 var(--pixel-ink);
}

[data-theme="dark"] .judge-card {
  background:
    linear-gradient(135deg, rgba(255, 224, 138, 0.1), rgba(255, 143, 189, 0.08)),
    var(--card-bg);
}

.judge-title {
  color: #9a6b00;
}

[data-theme="dark"] .judge-title {
  color: var(--star);
}

.judge-content {
  color: var(--text);
}

.msg-avatar {
  border: 2px solid var(--pixel-line);
  border-radius: 6px;
  box-shadow: 2px 2px 0 var(--pixel-shadow-soft);
}

.msg-pro .msg-avatar {
  background: var(--accent);
  color: #fff;
}

.msg-con .msg-avatar {
  background: var(--con);
  color: var(--card-bg);
}

.msg-con .msg-body {
  align-items: flex-end;
}

.msg-con .msg-meta {
  justify-content: flex-end;
}

.msg-speaker {
  color: var(--text);
}

.msg-time {
  color: var(--text-tertiary);
}

.msg-stage {
  border-radius: 3px;
  background: var(--surface-2);
  color: var(--text-secondary);
}

.msg-bubble {
  border: 2px solid var(--border-strong);
  border-radius: 6px;
  background: var(--card-bg);
  box-shadow: 2px 2px 0 var(--pixel-shadow-soft);
}

.msg-pro .msg-bubble {
  border: 2px solid var(--accent-2);
  border-top-left-radius: 2px;
}

.msg-con .msg-bubble {
  border: 2px solid var(--pixel-line);
  border-top-right-radius: 2px;
  background: var(--con-soft);
}

.msg-content {
  color: var(--text);
}

.cursor {
  background: var(--accent);
}

.msg-con .cursor {
  background: var(--con-strong);
}

.jump-latest {
  border: 2px solid var(--pixel-line);
  border-radius: 4px;
  background: var(--card-bg);
  color: var(--accent-strong);
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.streaming-hint {
  border-top: 2px dashed var(--border);
  background: var(--card-bg);
  color: var(--text-secondary);
}

.streaming-hint i {
  background: var(--accent);
}

.side-card h3 {
  font-family: var(--font-display);
  font-size: 17px;
  font-weight: 400;
  color: var(--text);
}

.progress-percent {
  color: var(--accent-strong);
  font-family: var(--font-pixel);
  font-size: 8px;
}

.progress-track {
  border: 1px solid var(--border-strong);
  border-radius: 2px;
  background: var(--surface-2);
}

.progress-bar {
  border-radius: 1px;
  background: var(--accent);
}

.stage-item {
  color: var(--text-tertiary);
}

.stage-marker {
  border-radius: 4px;
  border: 1px solid var(--border-strong);
  background: var(--surface-2);
  color: var(--text-tertiary);
  font-family: var(--font-pixel);
  font-size: 7px;
}

.stage-item.done {
  color: var(--text-secondary);
}

.stage-item.done .stage-marker {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.stage-item.active {
  color: var(--text);
}

.stage-item.active .stage-marker {
  border-color: var(--pixel-line);
  background: var(--accent);
  color: #fff;
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.info-list dt {
  color: var(--text-tertiary);
}

.info-list dd {
  color: var(--text-secondary);
}

.host-tip-card p {
  color: var(--text-secondary);
}

.empty-tip {
  border: 2px dashed var(--border-strong);
  border-radius: 6px;
  background: var(--surface-2);
  color: var(--text-secondary);
}

.error-box {
  border: 2px solid var(--border-strong);
  border-radius: 8px;
  background: rgba(255, 226, 238, 0.55);
  color: var(--danger);
}

[data-theme="dark"] .error-box {
  background: rgba(255, 123, 150, 0.08);
}

.arena-toast {
  border: 2px solid var(--pixel-line);
  border-radius: 6px;
  background: var(--text);
  color: var(--card-bg);
  font-weight: 600;
}

.arena-toast.error {
  background: var(--danger);
  color: #fff;
}

@media (max-width: 720px) {
  .team-con {
    flex-direction: row;
  }

  .team-con .team-info {
    text-align: left;
  }

  .msg-con .msg-body {
    align-items: flex-end;
  }

  .msg-con .msg-meta {
    justify-content: flex-end;
  }
}
</style>
