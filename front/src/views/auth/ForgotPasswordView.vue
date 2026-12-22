<script setup>
import { onBeforeUnmount, onMounted, ref, watchEffect } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import {
  fetchCaptcha,
  resetPassword,
  sendResetPasswordCode,
} from "../../api/auth";
import PixelIcon from "../../components/PixelIcon.vue";
import { pageTitle, siteConfig } from "../../utils/siteConfig";

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const CODE_COOLDOWN = 60;

const route = useRoute();
const router = useRouter();

const email = ref(typeof route.query.email === "string" ? route.query.email : "");
const captchaId = ref("");
const captchaImg = ref("");
const captchaCode = ref("");
const captchaLoading = ref(false);
const captchaTip = ref("");
const captchaError = ref("");
const emailCode = ref("");
const sendingCode = ref(false);
const countdown = ref(0);
const codeTip = ref("");
const newPassword = ref("");
const confirmPassword = ref("");
const submitting = ref(false);
const error = ref("");
const resetDone = ref(false);

let countdownTimer = null;

async function loadCaptcha() {
  if (captchaLoading.value) {
    return;
  }
  captchaLoading.value = true;
  captchaTip.value = "";
  captchaError.value = "";
  try {
    const data = await fetchCaptcha();
    captchaId.value = data.captcha_id;
    captchaImg.value = data.image;
    captchaCode.value = "";
  } catch (err) {
    captchaError.value = err.message;
  } finally {
    captchaLoading.value = false;
  }
}

function onCaptchaClick() {
  if (!captchaLoading.value) {
    captchaTip.value = "看不清？点击图片可刷新";
    loadCaptcha();
  }
}

function startCountdown() {
  countdown.value = CODE_COOLDOWN;
  if (countdownTimer) {
    clearInterval(countdownTimer);
  }
  countdownTimer = setInterval(() => {
    countdown.value -= 1;
    if (countdown.value <= 0) {
      clearInterval(countdownTimer);
      countdownTimer = null;
      countdown.value = 0;
    }
  }, 1000);
}

async function onSendEmailCode() {
  if (sendingCode.value || countdown.value > 0) {
    return;
  }
  const emailValue = email.value.trim();
  if (!EMAIL_PATTERN.test(emailValue)) {
    error.value = "请输入正确的邮箱地址";
    return;
  }
  if (!captchaId.value) {
    error.value = "验证码已失效，请点击图片刷新";
    await loadCaptcha();
    return;
  }
  if (!captchaCode.value.trim()) {
    error.value = "请先输入图形验证码";
    return;
  }

  sendingCode.value = true;
  error.value = "";
  codeTip.value = "";
  try {
    const data = await sendResetPasswordCode({
      email: emailValue,
      captchaId: captchaId.value,
      captchaCode: captchaCode.value.trim(),
    });
    codeTip.value = data.dev_code
      ? `验证码已发送（开发模式下验证码：${data.dev_code}）`
      : "验证码已发送，请查收邮件";
    startCountdown();
    await loadCaptcha();
  } catch (err) {
    error.value = err.message;
    await loadCaptcha();
  } finally {
    sendingCode.value = false;
  }
}

async function onSubmit() {
  if (submitting.value) {
    return;
  }
  const emailValue = email.value.trim();
  const codeValue = emailCode.value.trim();
  if (!EMAIL_PATTERN.test(emailValue)) {
    error.value = "请输入正确的邮箱地址";
    return;
  }
  if (!/^\d{6}$/.test(codeValue)) {
    error.value = "请输入 6 位邮箱验证码";
    return;
  }
  if ([...newPassword.value].length < 6) {
    error.value = "新密码长度不能少于 6 位";
    return;
  }
  if (newPassword.value !== confirmPassword.value) {
    error.value = "两次输入的新密码不一致";
    return;
  }

  submitting.value = true;
  error.value = "";
  try {
    await resetPassword({
      email: emailValue,
      emailCode: codeValue,
      newPassword: newPassword.value,
    });
    resetDone.value = true;
  } catch (err) {
    error.value = err.message;
  } finally {
    submitting.value = false;
  }
}

function goLogin() {
  router.push({ name: "login", query: { email: email.value.trim() } });
}

watchEffect(() => {
  document.title = pageTitle("找回密码");
});

onMounted(loadCaptcha);
onBeforeUnmount(() => {
  if (countdownTimer) {
    clearInterval(countdownTimer);
  }
});
</script>

<template>
  <main class="container login-wrap">
    <div v-if="resetDone" class="login-card register-success">
      <div class="login-brand">
        <span class="brand-mark"><PixelIcon name="cat" :size="20" /></span>
        <span class="brand-name">{{ siteConfig.title }}</span>
      </div>
      <h2>密码已重置</h2>
      <p class="login-sub">
        账号 {{ email.trim() }} 的密码已更新，请使用新密码登录。
      </p>
      <p class="register-success-note">
        所有旧的登录状态均已失效，需要重新登录。
      </p>
      <button class="btn login-btn" type="button" @click="goLogin">
        去登录
      </button>
    </div>

    <form v-else class="login-card" @submit.prevent="onSubmit">
      <div class="login-brand">
        <span class="brand-mark"><PixelIcon name="cat" :size="20" /></span>
        <span class="brand-name">{{ siteConfig.title }}</span>
      </div>
      <h2>找回密码</h2>
      <p class="login-sub">
        通过注册邮箱验证码重置密码；验证码 2 分钟内有效，每 60 秒可发送一次
      </p>

      <label class="field">
        <span>注册邮箱</span>
        <input
          v-model="email"
          type="email"
          maxlength="128"
          autocomplete="email"
          placeholder="请输入注册时绑定的邮箱"
        />
      </label>

      <div class="field">
        <span>图形验证码</span>
        <div class="captcha-row">
          <input
            v-model="captchaCode"
            type="text"
            maxlength="4"
            autocomplete="off"
            placeholder="请输入右侧图中 4 位字符"
          />
          <button
            class="captcha-img-btn"
            type="button"
            :disabled="captchaLoading"
            title="看不清？点击刷新"
            @click="onCaptchaClick"
          >
            <img
              v-if="captchaImg"
              :src="captchaImg"
              alt="图形验证码，点击刷新"
            />
            <span v-else>{{ captchaLoading ? "加载中…" : "点击加载" }}</span>
          </button>
        </div>
        <p v-if="captchaError" class="field-hint error-text">
          {{ captchaError }}
        </p>
        <p v-else-if="captchaTip" class="field-hint code-tip">
          {{ captchaTip }}
        </p>
        <p v-else class="field-hint">
          不区分大小写；发送邮箱验证码前需先完成人机校验
        </p>
      </div>

      <div class="field">
        <span>邮箱验证码</span>
        <div class="code-row">
          <input
            v-model="emailCode"
            type="text"
            inputmode="numeric"
            maxlength="6"
            autocomplete="one-time-code"
            placeholder="6 位邮箱验证码"
          />
          <button
            class="btn code-btn"
            type="button"
            :disabled="sendingCode || countdown > 0"
            @click="onSendEmailCode"
          >
            {{
              sendingCode
                ? "发送中…"
                : countdown > 0
                  ? `${countdown} 秒后重发`
                  : "获取验证码"
            }}
          </button>
        </div>
        <p v-if="codeTip" class="field-hint code-tip">{{ codeTip }}</p>
        <p v-else class="field-hint">
          验证码会发送到该邮箱绑定的地址；若邮箱未注册，不会收到邮件
        </p>
      </div>

      <label class="field">
        <span>新密码</span>
        <input
          v-model="newPassword"
          type="password"
          autocomplete="new-password"
          placeholder="至少 6 位"
        />
      </label>

      <label class="field">
        <span>确认新密码</span>
        <input
          v-model="confirmPassword"
          type="password"
          autocomplete="new-password"
          placeholder="再次输入新密码"
        />
      </label>

      <p v-if="error" class="login-error">{{ error }}</p>

      <button class="btn login-btn" type="submit" :disabled="submitting">
        {{ submitting ? "提交中…" : "重置密码" }}
      </button>

      <p class="login-switch">
        想起密码了？
        <RouterLink :to="{ name: 'login' }">返回登录</RouterLink>
      </p>
    </form>
  </main>
</template>
