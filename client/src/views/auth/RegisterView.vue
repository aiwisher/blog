<script setup>
import { onBeforeUnmount, onMounted, ref, watchEffect } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { fetchCaptcha, register, sendEmailCode } from "../../api/auth";
import PixelIcon from "../../components/PixelIcon.vue";
import { pageTitle, siteConfig } from "../../utils/siteConfig";

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const CODE_COOLDOWN = 60;

const route = useRoute();
const router = useRouter();

const nickname = ref("");
const email = ref("");
const emailCode = ref("");
const captchaId = ref("");
const captchaCode = ref("");
const captchaImg = ref("");
const captchaLoading = ref(false);
const captchaTip = ref("");
const captchaError = ref("");
const sendingCode = ref(false);
const countdown = ref(0);
const codeTip = ref("");
const password = ref("");
const confirmPassword = ref("");
const ageConfirmed = ref(false);
const agreed = ref(false);
const submitting = ref(false);
const error = ref("");
const registered = ref(null);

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
  const captchaValue = captchaCode.value.trim();
  if (!EMAIL_PATTERN.test(emailValue)) {
    error.value = "请输入正确的邮箱地址";
    return;
  }
  if (!captchaId.value) {
    error.value = "验证码已失效，请点击图片刷新";
    await loadCaptcha();
    return;
  }
  if (!captchaValue) {
    error.value = "请先输入图形验证码";
    return;
  }

  sendingCode.value = true;
  error.value = "";
  codeTip.value = "";
  try {
    const data = await sendEmailCode({
      email: emailValue,
      captchaId: captchaId.value,
      captchaCode: captchaValue,
    });
    codeTip.value = data.dev_code
      ? `验证码已发送（开发模式下验证码：${data.dev_code}）`
      : "验证码已发送，请查收邮件";
    startCountdown();
    // 图形验证码已一次性消费，刷新一张供下次发送使用。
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
  const name = nickname.value.trim();
  const emailValue = email.value.trim();
  const codeValue = emailCode.value.trim();
  if (!name) {
    error.value = "请输入昵称";
    return;
  }
  if (!EMAIL_PATTERN.test(emailValue)) {
    error.value = "请输入正确的邮箱地址";
    return;
  }
  if (!/^\d{6}$/.test(codeValue)) {
    error.value = "请输入 6 位邮箱验证码";
    return;
  }
  if (!password.value) {
    error.value = "请输入密码";
    return;
  }
  if ([...password.value].length < 6) {
    error.value = "密码长度不能少于 6 位";
    return;
  }
  if (password.value !== confirmPassword.value) {
    error.value = "两次输入的密码不一致";
    return;
  }
  if (!ageConfirmed.value) {
    error.value = "请确认年龄信息；未满 14 周岁需取得监护人同意";
    return;
  }
  if (!agreed.value) {
    error.value = "请先阅读并同意用户协议、隐私政策和社区公约";
    return;
  }

  submitting.value = true;
  error.value = "";
  try {
    registered.value = await register({
      nickname: name,
      password: password.value,
      email: emailValue,
      emailCode: codeValue,
    });
  } catch (err) {
    error.value = err.message;
  } finally {
    submitting.value = false;
  }
}

function goLogin() {
  const query = { email: registered.value.email };
  if (typeof route.query.redirect === "string") {
    query.redirect = route.query.redirect;
  }
  router.push({ name: "login", query });
}

watchEffect(() => {
  document.title = pageTitle("注册");
});

onMounted(() => {
  loadCaptcha();
});

onBeforeUnmount(() => {
  if (countdownTimer) {
    clearInterval(countdownTimer);
  }
});
</script>

<template>
  <main class="container login-wrap register-wrap">
    <div v-if="registered" class="login-card register-success">
      <div class="login-brand">
        <span class="brand-mark"><PixelIcon name="cat" :size="20" /></span>
        <span class="brand-name">{{ siteConfig.title }}</span>
      </div>
      <h2>注册成功</h2>
      <p class="login-sub">请牢记你的账号 ID，后续使用邮箱 + 密码登录</p>
      <p class="register-success-id">{{ registered.id }}</p>
      <p class="register-success-note">
        昵称：{{ registered.nickname }}
      </p>
      <p class="register-success-note">
        登录邮箱：{{ registered.email }}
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
      <h2>注册</h2>
      <p class="login-sub">使用邮箱注册，注册后系统会自动生成十位数字账号 ID</p>

      <label class="field">
        <span>昵称</span>
        <input
          v-model="nickname"
          type="text"
          maxlength="30"
          autocomplete="nickname"
          placeholder="登录后展示的昵称"
        />
      </label>

      <label class="field">
        <span>邮箱</span>
        <input
          v-model="email"
          type="email"
          maxlength="128"
          autocomplete="email"
          placeholder="用于登录和接收邮箱验证码"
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
        <p v-else class="field-hint">验证码 2 分钟内有效，用于证明邮箱属于本人</p>
      </div>

      <label class="field">
        <span>密码</span>
        <input
          v-model="password"
          type="password"
          autocomplete="new-password"
          placeholder="至少 6 位"
        />
      </label>

      <label class="field">
        <span>确认密码</span>
        <input
          v-model="confirmPassword"
          type="password"
          autocomplete="new-password"
        />
      </label>

      <div class="agree-box">
        <label class="check-row">
          <input v-model="ageConfirmed" type="checkbox" />
          <span>我已年满 14 周岁；如未满 14 周岁，已取得父母或其他监护人同意</span>
        </label>
        <label class="check-row">
          <input v-model="agreed" type="checkbox" />
          <span>
            我已阅读并同意
            <RouterLink to="/legal/user-agreement" target="_blank">
              《用户协议》
            </RouterLink>
            <RouterLink to="/legal/privacy-policy" target="_blank">
              《隐私政策》
            </RouterLink>
            <RouterLink to="/legal/community-convention" target="_blank">
              《社区公约》
            </RouterLink>
          </span>
        </label>
        <p class="field-hint">
          聊天室等互动功能面向完成注册的用户开放，请勿在聊天中透露个人隐私信息。
        </p>
      </div>

      <p v-if="error" class="login-error">{{ error }}</p>

      <button class="btn login-btn" type="submit" :disabled="submitting">
        {{ submitting ? "注册中…" : "注册" }}
      </button>

      <p class="login-switch">
        已有账号？
        <RouterLink
          :to="{
            name: 'login',
            query:
              typeof route.query.redirect === 'string'
                ? { redirect: route.query.redirect }
                : {},
          }"
        >
          返回登录
        </RouterLink>
      </p>
    </form>
  </main>
</template>
