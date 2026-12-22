<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watchEffect } from "vue";
import { RouterLink, useRouter } from "vue-router";
import {
  createCyberDebate,
  fetchCyberDebates,
  startCyberDebate,
} from "../../api/cyberDebate";
import PixelMascot from "../../components/PixelMascot.vue";
import {
  DEBATE_STATUS_META,
  formatDebateHistoryTime,
  formatDebateShortLabel,
  readStoredUser,
  runeLength,
} from "../../utils/cyberDebate";
import { pageTitle } from "../../utils/siteConfig";

const router = useRouter();
const user = ref(readStoredUser());
const list = ref([]);
const loading = ref(false);
const listError = ref("");

const motion = ref("");
const format = ref("standard");
const proStance = ref("");
const conStance = ref("");
const stanceOpen = ref(false);
const creating = ref(false);
const mascotSleeping = ref(false);
const toast = ref({ show: false, text: "", type: "success" });
let toastTimer = null;

const PRESETS = [
  "人工智能的发展利大于弊",
  "程序员应该写注释吗",
  "钱是省出来的还是赚出来的",
  "短视频让人更快乐还是更空虚",
  "大学应该取消期末考试吗",
  "先有鸡还是先有蛋",
];

const motionLength = computed(() => runeLength(motion.value));
const motionTooLong = computed(() => motionLength.value > 300);

function showToast(text, type = "success") {
  toast.value = { show: true, text, type };
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => {
    toast.value.show = false;
  }, 3600);
}

function cardSubtitle(d) {
  if (d.status === "completed" && d.result) {
    const r = d.result;
    if (r.winner === "平局") return `本场平局 · ${r.pro_score}:${r.con_score}`;
    return `${r.winner}获胜 · ${r.pro_score}:${r.con_score}`;
  }
  return formatDebateHistoryTime(d.created_at);
}

function handleAuthChanged() {
  user.value = readStoredUser();
}

async function loadList() {
  loading.value = true;
  listError.value = "";
  try {
    const data = await fetchCyberDebates(50);
    list.value = Array.isArray(data?.List) ? data.List : [];
  } catch (err) {
    listError.value = err.message || "读取比赛列表失败";
    list.value = [];
  } finally {
    loading.value = false;
  }
}

function pickPreset(text) {
  motion.value = text;
}

function validateMotion() {
  const value = motion.value.trim();
  if (!value) {
    showToast("请先输入一个辩题", "error");
    return false;
  }
  if (runeLength(value) > 300) {
    showToast("辩题不能超过 300 字", "error");
    return false;
  }
  return true;
}

async function handleCreate(andStart) {
  if (!user.value) {
    showToast("请先登录后再开新局", "error");
    return;
  }
  if (creating.value || !validateMotion()) return;
  creating.value = true;
  let startFailed = false;
  try {
    const debate = await createCyberDebate({
      motion: motion.value.trim(),
      pro_stance: proStance.value.trim(),
      con_stance: conStance.value.trim(),
      format: format.value,
    });
    if (andStart) {
      try {
        await startCyberDebate(debate.id);
      } catch (err) {
        startFailed = true;
        showToast(err.message || "开始比赛失败，已保存为草稿", "error");
      }
    }
    await router.push({
      name: "arena-debate",
      params: { id: debate.id },
      query: startFailed ? { start_error: "1" } : {},
    });
  } catch (err) {
    showToast(err.message || "创建比赛失败", "error");
  } finally {
    creating.value = false;
  }
}

watchEffect(() => {
  document.title = pageTitle("赛博斗蛐蛐");
});

onMounted(() => {
  loadList();
  window.addEventListener("auth-changed", handleAuthChanged);
});

onBeforeUnmount(() => {
  window.removeEventListener("auth-changed", handleAuthChanged);
  clearTimeout(toastTimer);
});
</script>

<template>
  <main class="container arena-home">
    <section class="hero-grid">
      <div class="hero-copy">
        <span class="eyebrow">AI VS AI · 赛博斗蛐蛐</span>
        <h1>让观点，<br />正面交锋。</h1>
        <p class="hero-desc">
          输入一个辩题，两只 AI 蛐蛐即刻登场。从立论、质询到自由辩论，看它们如何拆解逻辑、构建论证，再由中立评委给出裁决。一边看热闹，一边捡点启发。
        </p>
        <ul class="hero-points">
          <li>4v4 / 2v2 赛制</li>
          <li>实时流式发言</li>
          <li>中立 AI 评委</li>
        </ul>
        <div class="versus">
          <div class="versus-card versus-pro">
            <span class="versus-badge">正</span>
            <div class="versus-text">
              <small>AFFIRMATIVE</small>
              <strong>正方蛐蛐</strong>
            </div>
          </div>
          <span class="versus-vs">VS</span>
          <div class="versus-card versus-con">
            <div class="versus-text">
              <small>NEGATIVE</small>
              <strong>反方蛐蛐</strong>
            </div>
            <span class="versus-badge">反</span>
          </div>
        </div>

        <div class="arena-cheer">
          <PixelMascot
            :size="108"
            :magic-enabled="false"
            @sleep-change="mascotSleeping = $event"
          />
          <div class="arena-cheer-bubble">
            <template v-if="mascotSleeping">
              呼噜呼噜…本叮先眯一会儿，<br />摸摸头叫我起来督战。
            </template>
            <template v-else>
              本叮来督战！<br />今天想看哪两只蛐蛐吵架？
            </template>
          </div>
        </div>
      </div>

      <section class="panel composer">
        <div class="composer-head">
          <div>
            <span class="kicker">NEW MATCH</span>
            <h2>新建一局</h2>
          </div>
          <span class="composer-index">01</span>
        </div>

        <div v-if="!user" class="login-hint">
          <p>登录后即可发起 AI 辩论，围观不需要登录。</p>
          <RouterLink class="btn btn-primary" :to="{ name: 'login', query: { redirect: '/arena' } }">
            去登录
          </RouterLink>
        </div>

        <form v-else class="composer-form" novalidate @submit.prevent="handleCreate(false)">
          <label class="field">
            <span class="field-head">
              <span>辩题</span>
              <span class="field-count" :class="{ over: motionTooLong }">{{ motionLength }} / 300</span>
            </span>
            <textarea
              v-model="motion"
              rows="3"
              placeholder="例如：人工智能的发展利大于弊"
              maxlength="300"
            ></textarea>
          </label>

          <div class="preset-row">
            <span class="preset-label">没灵感？试试：</span>
            <button
              v-for="preset in PRESETS"
              :key="preset"
              type="button"
              class="preset-chip"
              @click="pickPreset(preset)"
            >
              {{ preset }}
            </button>
          </div>

          <div class="field">
            <span class="field-head"><span>赛制</span></span>
            <div class="format-grid">
              <button
                type="button"
                class="format-card"
                :class="{ active: format === 'standard' }"
                @click="format = 'standard'"
              >
                <span class="format-badge">4v4</span>
                <strong>经典赛制</strong>
                <small>完整立论 · 质询 · 自由辩论</small>
              </button>
              <button
                type="button"
                class="format-card"
                :class="{ active: format === 'quick' }"
                @click="format = 'quick'"
              >
                <span class="format-badge">2v2</span>
                <strong>快速赛制</strong>
                <small>精简流程 · 更快出结果</small>
              </button>
            </div>
          </div>

          <details class="stance-details" :open="stanceOpen" @toggle="stanceOpen = $event.target.open">
            <summary>自定义双方立场 <em>可选</em></summary>
            <div class="stance-fields">
              <label class="field">
                <span class="field-head"><span>正方立场</span></span>
                <input v-model="proStance" type="text" maxlength="300" placeholder="留空则默认支持辩题" />
              </label>
              <label class="field">
                <span class="field-head"><span>反方立场</span></span>
                <input v-model="conStance" type="text" maxlength="300" placeholder="留空则默认反对辩题" />
              </label>
            </div>
          </details>

          <div class="composer-actions">
            <button class="btn btn-secondary" type="submit" :disabled="creating">保存草稿</button>
            <button
              class="btn btn-primary"
              type="button"
              :disabled="creating"
              @click="handleCreate(true)"
            >
              {{ creating ? "准备中…" : "创建并开斗 ↗" }}
            </button>
          </div>
        </form>
      </section>
    </section>

    <section class="recent">
      <div class="section-head">
        <div>
          <span class="kicker">MATCH HISTORY</span>
          <h2>最近的战局</h2>
        </div>
        <button class="link-button" type="button" @click="loadList">刷新列表</button>
      </div>

      <p v-if="loading" class="empty-tip">正在加载战局…</p>
      <div v-else-if="listError" class="error-box">
        <p>{{ listError }}</p>
        <button class="btn btn-secondary" type="button" @click="loadList">重新加载</button>
      </div>
      <div v-else-if="list.length === 0" class="history-empty">
        <p>还没有战局。</p>
        <p>在上方写个辩题，放两只 AI 蛐蛐出来斗一斗。</p>
      </div>

      <div v-else class="debate-grid">
        <RouterLink
          v-for="d in list"
          :key="d.id"
          class="debate-card"
          :to="{ name: 'arena-debate', params: { id: d.id } }"
        >
          <span class="debate-card-top">
            <span class="status-badge" :class="(DEBATE_STATUS_META[d.status] || DEBATE_STATUS_META.draft).className">
              <i></i>{{ (DEBATE_STATUS_META[d.status] || DEBATE_STATUS_META.draft).label }}
            </span>
            <span class="debate-format">{{ formatDebateShortLabel(d.format) }}</span>
          </span>
          <span class="debate-motion">{{ d.motion }}</span>
          <span class="debate-card-foot">
            <span class="debate-sub">{{ cardSubtitle(d) }}</span>
            <span class="debate-enter">进入赛场 →</span>
          </span>
        </RouterLink>
      </div>
    </section>

    <div v-if="toast.show" class="arena-toast" :class="toast.type">{{ toast.text }}</div>
  </main>
</template>

<style scoped>
.arena-home {
  padding-top: 30px;
  padding-bottom: 56px;
}

.hero-grid {
  display: grid;
  grid-template-columns: 1.08fr 0.92fr;
  gap: 28px;
  align-items: stretch;
}

.eyebrow,
.kicker {
  display: inline-flex;
  align-items: center;
  padding: 4px 11px;
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--accent-strong);
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.08em;
}

.hero-copy h1 {
  margin: 16px 0 14px;
  font-size: clamp(34px, 4.6vw, 52px);
  line-height: 1.16;
  letter-spacing: -0.02em;
  color: #111c2b;
}

.hero-desc {
  margin: 0 0 18px;
  max-width: 560px;
  color: var(--text-secondary);
  font-size: 15px;
}

.hero-points {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 0 0 24px;
  padding: 0;
  list-style: none;
}

.hero-points li {
  padding: 5px 12px;
  border-radius: 999px;
  border: 1px solid var(--border-strong);
  background: #fff;
  color: var(--text-secondary);
  font-size: 13px;
}

.versus {
  display: flex;
  align-items: center;
  gap: 12px;
  max-width: 520px;
}

.versus-card {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 14px 16px;
  border-radius: var(--radius);
  border: 1px solid var(--border);
  background: #fff;
  box-shadow: var(--shadow-sm);
}

.versus-con {
  justify-content: space-between;
}

.versus-badge {
  width: 38px;
  height: 38px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  border-radius: 11px;
  color: #fff;
  font-size: 18px;
  font-weight: 800;
}

.versus-pro .versus-badge {
  background: linear-gradient(135deg, #34c08b, #16855f);
}

.versus-con .versus-badge {
  background: linear-gradient(135deg, #f08a6c, #cf4f3b);
}

.versus-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.versus-text small {
  color: var(--text-tertiary);
  font-size: 10px;
  letter-spacing: 0.12em;
}

.versus-text strong {
  font-size: 15px;
  color: #111c2b;
}

.versus-vs {
  font-size: 17px;
  font-weight: 800;
  font-style: italic;
  color: var(--text-tertiary);
}

.panel {
  background: var(--card-bg);
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-md);
}

.composer {
  padding: 22px;
}

.composer-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: 16px;
}

.composer-head h2 {
  margin: 8px 0 0;
  font-size: 22px;
  color: #111c2b;
}

.composer-index {
  font-size: 32px;
  font-weight: 800;
  line-height: 1;
  color: #e6ecf0;
}

.login-hint {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 18px;
  border-radius: var(--radius);
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.login-hint p {
  margin: 0;
  font-size: 14px;
}

.composer-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: var(--text-secondary);
  font-size: 13px;
  font-weight: 600;
}

.field-count {
  font-weight: 400;
  color: var(--text-tertiary);
}

.field-count.over {
  color: var(--danger);
}

.field textarea,
.field input {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid var(--border-strong);
  border-radius: 10px;
  background: #f9fbfb;
  font: inherit;
  font-size: 14px;
  color: var(--text);
  outline: none;
  resize: vertical;
  transition: border-color 0.15s ease, box-shadow 0.15s ease, background-color 0.15s ease;
}

.field textarea:focus,
.field input:focus {
  border-color: var(--accent);
  background: #fff;
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.preset-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.preset-label {
  color: var(--text-tertiary);
  font-size: 12px;
}

.preset-chip {
  padding: 3px 9px;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: #fff;
  color: var(--text-secondary);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.preset-chip:hover {
  border-color: var(--accent);
  color: var(--accent-strong);
  background: var(--accent-soft);
}

.format-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.format-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 3px;
  padding: 12px;
  border: 1px solid var(--border-strong);
  border-radius: 12px;
  background: #fff;
  text-align: left;
  cursor: pointer;
  font: inherit;
  transition: all 0.15s ease;
}

.format-card.active {
  border-color: var(--accent);
  background: var(--accent-soft);
  box-shadow: 0 0 0 2px rgba(47, 174, 126, 0.12);
}

.format-badge {
  padding: 1px 7px;
  border-radius: 6px;
  background: #eef3f5;
  color: var(--text-secondary);
  font-size: 11px;
  font-weight: 700;
}

.format-card.active .format-badge {
  background: var(--accent);
  color: #fff;
}

.format-card strong {
  font-size: 14px;
  color: #111c2b;
}

.format-card small {
  color: var(--text-tertiary);
  font-size: 12px;
}

.stance-details summary {
  color: var(--text-secondary);
  font-size: 13px;
  cursor: pointer;
  user-select: none;
}

.stance-details summary em {
  margin-left: 4px;
  color: var(--text-tertiary);
  font-style: normal;
}

.stance-fields {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
  margin-top: 10px;
}

.composer-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 4px;
}

.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 9px 16px;
  border-radius: 10px;
  border: 1px solid transparent;
  font: inherit;
  font-size: 14px;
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

.recent {
  margin-top: 38px;
}

.section-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 16px;
}

.section-head h2 {
  margin: 8px 0 0;
  font-size: 22px;
  color: #111c2b;
}

.link-button {
  border: 0;
  background: transparent;
  color: var(--accent-strong);
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.link-button:hover {
  text-decoration: underline;
}

.debate-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(270px, 1fr));
  gap: 14px;
}

.debate-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 16px;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: #fff;
  color: inherit;
  text-decoration: none;
  box-shadow: var(--shadow-sm);
  transition: transform 0.15s ease, box-shadow 0.15s ease, border-color 0.15s ease;
}

.debate-card:hover {
  transform: translateY(-2px);
  border-color: rgba(47, 174, 126, 0.45);
  box-shadow: var(--shadow-md);
}

.debate-card-top,
.debate-card-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.status-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 9px;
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

.debate-format {
  color: var(--text-tertiary);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.06em;
}

.debate-motion {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  min-height: 44px;
  font-size: 15px;
  font-weight: 600;
  color: #111c2b;
}

.debate-sub {
  color: var(--text-secondary);
  font-size: 12px;
}

.debate-enter {
  color: var(--accent-strong);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.history-empty,
.empty-tip {
  margin: 0;
  padding: 28px 18px;
  border: 1px dashed var(--border-strong);
  border-radius: var(--radius);
  background: #fbfcfd;
  color: var(--text-secondary);
  text-align: center;
  font-size: 14px;
}

.history-empty p {
  margin: 4px 0;
}

.error-box {
  padding: 18px;
  border: 1px solid #f3c9c4;
  border-radius: var(--radius);
  background: #fff6f4;
  color: var(--danger);
  text-align: center;
}

.error-box p {
  margin: 0 0 10px;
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

@media (max-width: 920px) {
  .hero-grid {
    grid-template-columns: 1fr;
  }

  .versus {
    max-width: none;
  }
}

@media (max-width: 560px) {
  .format-grid,
  .stance-fields {
    grid-template-columns: 1fr;
  }

  .versus {
    flex-direction: column;
    align-items: stretch;
  }

  .versus-vs {
    text-align: center;
  }
}

/* ---------- 樱粉像素主题覆盖 ---------- */

.arena-home {
  padding-top: 26px;
}

.eyebrow,
.kicker {
  padding: 4px 10px;
  border: 2px solid var(--pixel-line);
  border-radius: 4px;
  background: var(--accent-soft);
  color: var(--accent-strong);
  font-family: var(--font-display);
  font-size: 13px;
  font-weight: 400;
  letter-spacing: 0.02em;
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.hero-copy h1 {
  margin: 14px 0 12px;
  color: var(--text);
  font-family: var(--font-display);
  font-weight: 400;
  letter-spacing: 0.01em;
}

.hero-desc {
  color: var(--text-secondary);
}

.hero-points li {
  border: 2px solid var(--border-strong);
  border-radius: 4px;
  background: var(--card-bg);
  color: var(--text-secondary);
  box-shadow: 2px 2px 0 var(--pixel-shadow-soft);
}

.versus-card {
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--card-bg);
  box-shadow: 4px 4px 0 var(--pixel-ink);
}

.versus-badge {
  border-radius: 6px;
  border: 2px solid var(--pixel-line);
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.versus-pro .versus-badge {
  background: var(--accent);
  color: #fff;
}

.versus-con .versus-badge {
  background: var(--con);
  color: var(--card-bg);
}

.versus-text small {
  color: var(--text-tertiary);
}

.versus-text strong {
  color: var(--text);
}

.versus-vs {
  color: var(--accent-strong);
  font-family: var(--font-pixel);
  font-size: 12px;
  font-style: normal;
}

.panel {
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--card-bg);
  box-shadow: 6px 6px 0 var(--pixel-ink);
}

.composer-head h2,
.section-head h2 {
  font-family: var(--font-display);
  font-weight: 400;
  color: var(--text);
}

.composer-index {
  color: var(--accent-2);
  font-family: var(--font-pixel);
  font-size: 18px;
  opacity: 0.9;
}

.login-hint {
  border: 2px dashed var(--border-strong);
  border-radius: 6px;
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.field-head {
  color: var(--text-secondary);
}

.field-count {
  color: var(--text-tertiary);
}

.field textarea,
.field input {
  border: 2px solid var(--border-strong);
  border-radius: 6px;
  background: var(--input-bg);
  color: var(--text);
}

.field textarea::placeholder,
.field input::placeholder {
  color: var(--text-tertiary);
}

.field textarea:focus,
.field input:focus {
  border-color: var(--accent);
  background: var(--card-bg);
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.preset-label {
  color: var(--text-tertiary);
}

.preset-chip {
  border: 1px solid var(--border-strong);
  border-radius: 4px;
  background: var(--surface-2);
  color: var(--text-secondary);
}

.preset-chip:hover {
  border-color: var(--accent);
  background: var(--accent);
  color: #fff;
}

.format-card {
  border: 2px solid var(--border-strong);
  border-radius: 6px;
  background: var(--card-bg);
}

.format-card.active {
  border-color: var(--accent);
  background: var(--accent-soft);
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.format-badge {
  border-radius: 3px;
  background: var(--surface-2);
  color: var(--text-secondary);
}

.format-card.active .format-badge {
  background: var(--accent);
  color: #fff;
}

.format-card strong {
  color: var(--text);
}

.format-card small {
  color: var(--text-tertiary);
}

.stance-details summary {
  color: var(--text-secondary);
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
  background: var(--card-bg);
  border-color: var(--pixel-line);
  color: var(--text-secondary);
}

.btn-secondary:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent-strong);
}

.link-button {
  color: var(--accent-strong);
}

.debate-card {
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--card-bg);
  box-shadow: 4px 4px 0 var(--pixel-ink);
}

.debate-card:hover {
  transform: translate(-2px, -2px);
  border-color: var(--accent);
  box-shadow: 6px 6px 0 var(--pixel-ink);
}

.status-badge {
  border: 1px solid var(--border-strong);
  border-radius: 4px;
  background: var(--surface-2);
  color: var(--text-secondary);
}

.status-badge.running {
  border-color: var(--accent);
  background: var(--accent);
  color: #fff;
}

.status-badge.completed {
  border-color: transparent;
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

.debate-format {
  color: var(--text-tertiary);
  font-family: var(--font-pixel);
  font-size: 7px;
  letter-spacing: 0.03em;
}

.debate-motion {
  color: var(--text);
  font-family: var(--font-display);
  font-weight: 400;
  font-size: 17px;
}

.debate-sub {
  color: var(--text-tertiary);
}

.debate-enter {
  color: var(--accent-strong);
}

.history-empty,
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

.arena-cheer {
  display: flex;
  align-items: flex-end;
  gap: 12px;
  margin-top: 22px;
}

.arena-cheer :deep(.pixel-mascot) {
  flex-shrink: 0;
}

.arena-cheer-bubble {
  position: relative;
  margin-bottom: 12px;
  padding: 8px 12px;
  border: 2px solid var(--pixel-line);
  border-radius: 6px;
  background: var(--card-bg);
  color: var(--text-secondary);
  font-size: 12.5px;
  line-height: 1.65;
  box-shadow: 3px 3px 0 var(--pixel-ink);
}

.arena-cheer-bubble::before {
  content: "";
  position: absolute;
  left: -8px;
  bottom: 10px;
  width: 8px;
  height: 8px;
  background: var(--card-bg);
  border-left: 2px solid var(--pixel-line);
  border-bottom: 2px solid var(--pixel-line);
}

@media (max-width: 560px) {
  .arena-cheer :deep(.pixel-mascot) {
    width: 86px;
    height: 86px;
  }

  .arena-cheer-bubble {
    font-size: 12px;
  }
}
</style>
