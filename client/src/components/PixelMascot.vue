<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { fetchRandomArticle } from "../api/article";
import PixelIcon from "./PixelIcon.vue";

const props = defineProps({
  size: { type: [Number, String], default: 160 },
  magicEnabled: { type: Boolean, default: true },
});

const emit = defineEmits(["sleep-change"]);

const IDLE_SLEEP_MS = 30000;
const BLINK_CLOSE_MS = 150;
const BLINK_MIN_MS = 2800;
const BLINK_RANGE_MS = 3200;
const POKE_MS = 420;

const router = useRouter();
const mascotSize = computed(() => `${Number(props.size) || 160}px`);
const mascotTitle = computed(() =>
  props.magicEnabled ? "摸摸恶魔叮的头" : "点一点恶魔叮"
);
const sleeping = ref(false);
const blinking = ref(false);
const poked = ref(false);
const happy = ref(false);
const dialogOpen = ref(false);
const magicLoading = ref(false);
const magicError = ref("");

let idleTimer = null;
let blinkTimer = null;
let blinkCloseTimer = null;
let pokeTimer = null;
let pokeFrame = null;
let disposed = false;

function clearBlinkTimers() {
  clearTimeout(blinkTimer);
  clearTimeout(blinkCloseTimer);
  blinkTimer = null;
  blinkCloseTimer = null;
}

function scheduleBlink() {
  clearTimeout(blinkTimer);
  if (disposed || sleeping.value) return;
  const delay = BLINK_MIN_MS + Math.random() * BLINK_RANGE_MS;
  blinkTimer = setTimeout(() => {
    if (disposed || sleeping.value) return;
    blinking.value = true;
    blinkCloseTimer = setTimeout(() => {
      if (disposed) return;
      blinking.value = false;
      if (!sleeping.value) scheduleBlink();
    }, BLINK_CLOSE_MS);
  }, delay);
}

function goSleep() {
  if (disposed) return;
  sleeping.value = true;
  blinking.value = false;
  happy.value = false;
  dialogOpen.value = false;
  clearBlinkTimers();
}

function scheduleSleep() {
  clearTimeout(idleTimer);
  idleTimer = setTimeout(goSleep, IDLE_SLEEP_MS);
}

function resetIdleOnly() {
  scheduleSleep();
  if (!sleeping.value) scheduleBlink();
}

function triggerPoke() {
  poked.value = false;
  if (pokeFrame) cancelAnimationFrame(pokeFrame);
  if (pokeTimer) clearTimeout(pokeTimer);
  pokeFrame = requestAnimationFrame(() => {
    if (disposed) return;
    poked.value = true;
    pokeTimer = setTimeout(() => {
      poked.value = false;
      pokeTimer = null;
    }, POKE_MS);
  });
}

function onInteract() {
  if (disposed) return;
  if (sleeping.value) {
    sleeping.value = false;
    blinking.value = false;
    scheduleBlink();
  } else {
    scheduleBlink();
  }
  scheduleSleep();
  triggerPoke();
}

function openMagicDialog() {
  if (!props.magicEnabled || disposed) return;
  if (sleeping.value) {
    sleeping.value = false;
    blinking.value = false;
    scheduleBlink();
  }
  magicError.value = "";
  magicLoading.value = false;
  dialogOpen.value = true;
  happy.value = true;
  resetIdleOnly();
}

function closeMagicDialog() {
  dialogOpen.value = false;
  happy.value = false;
  magicError.value = "";
  magicLoading.value = false;
  resetIdleOnly();
}

function onHeadClick() {
  if (dialogOpen.value) {
    closeMagicDialog();
  } else {
    openMagicDialog();
  }
}

function onDialogPointerDown() {
  if (sleeping.value) {
    sleeping.value = false;
    scheduleBlink();
  }
  resetIdleOnly();
}

async function acceptMagic() {
  if (!props.magicEnabled || magicLoading.value) return;
  magicLoading.value = true;
  magicError.value = "";
  resetIdleOnly();
  try {
    const article = await fetchRandomArticle();
    if (!article?.id) {
      throw new Error("魔法没有找到合适的文章，请再试一次");
    }
    dialogOpen.value = false;
    happy.value = false;
    await router.push({ name: "article", params: { id: article.id } });
  } catch (err) {
    magicError.value = err.message || "魔法失效了，请稍后再试";
  } finally {
    magicLoading.value = false;
  }
}

onMounted(() => {
  scheduleSleep();
  scheduleBlink();
  emit("sleep-change", sleeping.value);
});

watch(sleeping, (value) => {
  emit("sleep-change", value);
});

onBeforeUnmount(() => {
  disposed = true;
  clearTimeout(idleTimer);
  clearBlinkTimers();
  clearTimeout(pokeTimer);
  if (pokeFrame) cancelAnimationFrame(pokeFrame);
});
</script>

<template>
  <span
    class="pixel-mascot"
    :class="{
      'is-sleeping': sleeping,
      'is-blinking': blinking,
      'is-poked': poked,
      'is-happy': happy,
    }"
    :style="{ '--mascot-size': mascotSize }"
    role="img"
    :aria-label="sleeping ? '像素恶魔叮，正在睡觉' : '像素恶魔叮'"
    :title="mascotTitle"
    @pointerdown="onInteract"
  >
    <img
      class="mascot-layer wing wing-left"
      src="/images/demon-ding-wing-left.png"
      alt=""
      aria-hidden="true"
      draggable="false"
    />
    <img
      class="mascot-layer wing wing-right"
      src="/images/demon-ding-wing-right.png"
      alt=""
      aria-hidden="true"
      draggable="false"
    />
    <img
      class="mascot-layer body body-normal"
      src="/images/demon-ding-body.png"
      alt="像素恶魔叮"
      draggable="false"
    />
    <img
      class="mascot-layer body body-happy"
      src="/images/demon-ding-happy-body.png?v=2"
      alt="开心的像素恶魔叮"
      draggable="false"
    />
    <img
      class="mascot-layer eyes-closed"
      src="/images/demon-ding-sleep-eyes.png"
      alt=""
      aria-hidden="true"
      draggable="false"
    />
    <button
      v-if="magicEnabled"
      class="head-hit"
      type="button"
      aria-label="摸摸恶魔叮的头，触发随机阅读魔法"
      @click.stop="onHeadClick"
    ></button>
  </span>

  <Teleport to="body">
    <div
      v-if="magicEnabled && dialogOpen"
      class="magic-dialog-layer"
      role="dialog"
      aria-modal="false"
      aria-label="随机阅读魔法"
      @pointerdown="onDialogPointerDown"
    >
      <div class="magic-dialog">
        <button
          class="magic-dialog-close"
          type="button"
          aria-label="关闭对话框"
          :disabled="magicLoading"
          @click="closeMagicDialog"
        >
          ×
        </button>
        <img
          class="magic-dialog-avatar"
          src="/images/demon-ding-happy-full.png"
          alt=""
          aria-hidden="true"
          draggable="false"
        />
        <div class="magic-dialog-body">
          <h3 class="magic-dialog-title">
            <PixelIcon name="sparkle" :size="16" />
            随机阅读魔法
          </h3>
          <p class="magic-dialog-text">
            恶魔叮开心地扇了扇翅膀，想对你施展「随机阅读魔法」：让我从博客里随机挑一篇文章，带你去未知的文字世界冒个险吧！
          </p>
          <p v-if="magicError" class="magic-dialog-error">{{ magicError }}</p>
          <div class="magic-dialog-actions">
            <button
              class="magic-btn magic-btn-primary"
              type="button"
              :disabled="magicLoading"
              @click="acceptMagic"
            >
              {{ magicLoading ? "魔法抽取中…" : "好呀，抽一篇！" }}
            </button>
            <button
              class="magic-btn magic-btn-ghost"
              type="button"
              :disabled="magicLoading"
              @click="closeMagicDialog"
            >
              下次再说
            </button>
          </div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.pixel-mascot {
  position: relative;
  display: block;
  width: var(--mascot-size);
  height: var(--mascot-size);
  flex-shrink: 0;
  background: transparent;
  border: 0;
  box-shadow: none;
  overflow: visible;
  filter: drop-shadow(2px 3px 0 rgba(38, 24, 41, 0.22));
  cursor: var(--cursor-pointer) !important;
  user-select: none;
  touch-action: manipulation;
}

[data-theme="dark"] .pixel-mascot {
  filter: drop-shadow(2px 3px 0 rgba(0, 0, 0, 0.45));
}

.mascot-layer {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: contain;
  image-rendering: pixelated;
  pointer-events: none;
  user-select: none;
}

.wing {
  z-index: 1;
  animation-duration: 2.8s;
  animation-timing-function: ease-in-out;
  animation-iteration-count: infinite;
  animation-direction: alternate;
  transition: transform 0.45s ease;
  will-change: transform;
}

.wing-left {
  transform-origin: 19% 47%;
  animation-name: flap-left;
}

.wing-right {
  transform-origin: 81% 47%;
  animation-name: flap-right;
}

.body {
  z-index: 2;
}

.body-happy {
  z-index: 3;
  opacity: 0;
  transition: opacity 0.08s steps(2, end);
}

.is-happy .body-happy {
  opacity: 1;
}

.eyes-closed {
  z-index: 4;
  opacity: 0;
  transition: opacity 0.08s steps(2, end);
}

.is-blinking .eyes-closed,
.is-sleeping .eyes-closed {
  opacity: 1;
}

.is-sleeping .wing {
  animation: none;
  transform: rotate(0deg);
}

.is-poked {
  animation: mascot-poke 0.42s steps(3, end);
}

.head-hit {
  position: absolute;
  left: 18%;
  top: 10%;
  width: 64%;
  height: 63%;
  z-index: 5;
  padding: 0;
  border: 0;
  background: transparent;
  cursor: var(--cursor-pointer) !important;
}

.head-hit:focus-visible {
  outline: 3px solid var(--accent);
  outline-offset: 2px;
  border-radius: 10px;
}

/* ---------- 随机阅读魔法对话框 ---------- */

.magic-dialog-layer {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 26px;
  z-index: 120;
  display: flex;
  justify-content: center;
  padding: 0 16px;
  pointer-events: none;
}

.magic-dialog {
  position: relative;
  pointer-events: auto;
  display: flex;
  align-items: flex-start;
  gap: 14px;
  width: min(520px, 100%);
  padding: 18px 20px 16px;
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--card-bg);
  color: var(--text);
  box-shadow: 5px 5px 0 var(--pixel-ink);
  animation: magic-pop 0.22s steps(3, end);
}

.magic-dialog-close {
  position: absolute;
  top: 8px;
  right: 10px;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 2px solid transparent;
  border-radius: 4px;
  background: transparent;
  color: var(--text-tertiary);
  font-size: 22px;
  line-height: 1;
  cursor: var(--cursor-pointer) !important;
}

.magic-dialog-close:hover:not(:disabled) {
  border-color: var(--border-strong);
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.magic-dialog-close:disabled {
  opacity: 0.5;
  cursor: var(--cursor-not-allowed) !important;
}

.magic-dialog-avatar {
  width: 78px;
  height: 78px;
  flex-shrink: 0;
  object-fit: contain;
  image-rendering: pixelated;
  filter: drop-shadow(2px 2px 0 rgba(38, 24, 41, 0.18));
}

.magic-dialog-body {
  flex: 1;
  min-width: 0;
  padding-right: 18px;
}

.magic-dialog-title {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0 0 6px;
  color: var(--text);
  font-family: var(--font-display);
  font-size: 19px;
  font-weight: 400;
}

.magic-dialog-title .pixel-icon {
  color: var(--star);
}

.magic-dialog-text {
  margin: 0 0 12px;
  color: var(--text-secondary);
  font-size: 13.5px;
  line-height: 1.75;
}

.magic-dialog-error {
  margin: 0 0 10px;
  color: var(--danger);
  font-size: 12.5px;
}

.magic-dialog-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.magic-btn {
  padding: 7px 14px;
  border: 2px solid var(--pixel-line);
  border-radius: 6px;
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: var(--cursor-pointer) !important;
  transition: transform 0.12s ease, box-shadow 0.12s ease, background-color 0.12s ease;
}

.magic-btn-primary {
  background: var(--accent);
  color: #fff;
  box-shadow: 2px 2px 0 var(--pixel-ink);
}

.magic-btn-primary:hover:not(:disabled) {
  background: var(--accent-strong);
  transform: translate(-1px, -1px);
  box-shadow: 3px 3px 0 var(--pixel-ink);
}

.magic-btn-ghost {
  background: var(--card-bg);
  color: var(--text-secondary);
  box-shadow: 2px 2px 0 var(--pixel-shadow-soft);
}

.magic-btn-ghost:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent-strong);
  transform: translate(-1px, -1px);
}

.magic-btn:disabled {
  opacity: 0.6;
  cursor: var(--cursor-not-allowed) !important;
}

@keyframes flap-left {
  0% {
    transform: rotate(-4deg);
  }
  100% {
    transform: rotate(7deg);
  }
}

@keyframes flap-right {
  0% {
    transform: rotate(4deg);
  }
  100% {
    transform: rotate(-7deg);
  }
}

@keyframes mascot-poke {
  0% {
    transform: scale(1) rotate(0deg);
  }
  35% {
    transform: scale(1.07) rotate(-2deg);
  }
  70% {
    transform: scale(0.98) rotate(1.5deg);
  }
  100% {
    transform: scale(1) rotate(0deg);
  }
}

@keyframes magic-pop {
  0% {
    opacity: 0;
    transform: translateY(10px) scale(0.96);
  }
  100% {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

@media (max-width: 560px) {
  .magic-dialog-layer {
    bottom: 14px;
  }

  .magic-dialog {
    padding: 14px 14px 13px;
    gap: 10px;
  }

  .magic-dialog-avatar {
    width: 58px;
    height: 58px;
  }

  .magic-dialog-body {
    padding-right: 14px;
  }

  .magic-dialog-title {
    font-size: 17px;
  }

  .magic-dialog-text {
    font-size: 12.5px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .wing,
  .is-poked,
  .magic-dialog {
    animation: none;
  }
}
</style>
