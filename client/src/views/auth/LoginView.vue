<script setup>
import { onMounted, ref, watchEffect } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { fetchCaptcha, login, createAdminHandoffTicket } from "../../api/auth";
import { pageTitle, siteConfig } from "../../utils/siteConfig";

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const ACCOUNT_PATTERN = /^\d+$/;

function isEmailOrAccount(value) {
  return EMAIL_PATTERN.test(value) || ACCOUNT_PATTERN.test(value);
}
const adminUrl = import.meta.env.VITE_ADMIN_URL || "http://localhost:5174";

const router = useRouter();
const route = useRoute();

const email = ref(
  typeof route.query.email === "string" ? route.query.email : ""
);
const password = ref("");
const submitting = ref(false);
const error = ref("");

const captchaId = ref("");
const captchaImg = ref("");
const captchaCode = ref("");
const captchaLoading = ref(false);
const captchaTip = ref("");
const captchaError = ref("");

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

async function onSubmit() {
  if (submitting.value) {
    return;
  }
  const emailValue = email.value.trim();
  if (!isEmailOrAccount(emailValue)) {
    error.value = "请输入正确的邮箱或账号";
    return;
  }
  if (!password.value) {
    error.value = "请输入密码";
    return;
  }
  if (!captchaId.value) {
    error.value = "验证码已失效，请点击图片刷新";
    await loadCaptcha();
    return;
  }
  if (!captchaCode.value.trim()) {
    error.value = "请输入图形验证码";
    return;
  }

  submitting.value = true;
  error.value = "";
  try {
    const data = await login(
      emailValue,
      password.value,
      captchaId.value,
      captchaCode.value.trim()
    );
    // token 存 localStorage，请求时会由 api 层自动放进 Authorization 头。
    localStorage.setItem("token", data.token);
    localStorage.setItem(
      "user",
      JSON.stringify({
        id: data.id,
        nickname: data.nickname,
        email: data.email,
        role: data.role,
      })
    );
    if (data.role === 1) {
      // 管理员登录后通过一次性票据交接到独立部署的后台应用，避免 JWT 出现在 URL 中。
      try {
        const { ticket } = await createAdminHandoffTicket();
        window.location.href = `${adminUrl}/login?ticket=${encodeURIComponent(ticket)}`;
      } catch {
        window.location.href = `${adminUrl}/login`;
      }
      return;
    }
    // 读者留在前台页面，头部会展示当前登录的昵称与头像入口。
    const redirect =
      typeof route.query.redirect === "string" ? route.query.redirect : "/";
    router.push(redirect);
  } catch (err) {
    error.value = err.message;
    // 图形验证码一次性使用，失败后换一张新的。
    await loadCaptcha();
  } finally {
    submitting.value = false;
  }
}

watchEffect(() => {
  document.title = pageTitle("登录");
});

onMounted(() => {
  loadCaptcha();
});
</script>

<template>
  <main class="container login-wrap">
    <form class="login-card" @submit.prevent="onSubmit">
      <div class="login-brand">
        <span class="brand-mark">G</span>
        <span class="brand-name">{{ siteConfig.title }}</span>
      </div>
      <h2>登录</h2>
      <p class="login-sub">使用邮箱或账号和密码登录，需先完成图形验证码校验</p>

      <label class="field">
        <span>邮箱或账号</span>
        <input
          v-model="email"
          type="text"
          maxlength="128"
          autocomplete="username"
          placeholder="请输入注册邮箱或账号 ID"
        />
      </label>

      <label class="field">
        <span>密码</span>
        <input
          v-model="password"
          type="password"
          autocomplete="current-password"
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
        <p v-else class="field-hint">不区分大小写，看不清可点击图片刷新</p>
      </div>

      <p v-if="error" class="login-error">{{ error }}</p>

      <button class="btn login-btn" type="submit" :disabled="submitting">
        {{ submitting ? "登录中…" : "登录" }}
      </button>

      <p class="login-switch">
        <RouterLink
          :to="{
            name: 'forgot-password',
            query: email.trim() ? { email: email.trim() } : {},
          }"
        >
          忘记密码？
        </RouterLink>
      </p>

      <p class="login-switch">
        还没有账号？
        <RouterLink
          :to="{
            name: 'register',
            query:
              typeof route.query.redirect === 'string'
                ? { redirect: route.query.redirect }
                : {},
          }"
        >
          立即注册
        </RouterLink>
      </p>

      <p class="login-legal">
        登录即表示你已阅读并同意
        <RouterLink to="/legal/user-agreement" target="_blank">
          《用户协议》
        </RouterLink>
        和
        <RouterLink to="/legal/privacy-policy" target="_blank">
          《隐私政策》
        </RouterLink>
      </p>
    </form>
  </main>
</template>
