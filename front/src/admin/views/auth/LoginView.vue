<script setup>
import { onMounted, ref, watchEffect } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  NAlert,
  NButton,
  NCard,
  NForm,
  NFormItem,
  NInput,
  NText,
} from "naive-ui";
import { exchangeHandoffTicket, fetchCaptcha, login } from "../../api/auth";
import { setAuth } from "../../utils/auth";
import { loadSiteConfig, siteConfig } from "../../utils/siteConfig";

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const ACCOUNT_PATTERN = /^\d+$/;

function isEmailOrAccount(value) {
  return EMAIL_PATTERN.test(value) || ACCOUNT_PATTERN.test(value);
}

const router = useRouter();
const route = useRoute();

const form = ref({ email: "", password: "", captchaCode: "" });
const captchaId = ref("");
const captchaImg = ref("");
const captchaLoading = ref(false);
const loading = ref(false);
const handoffLoading = ref(false);
const error = ref("");
const initialTicket =
  typeof route.query.ticket === "string" ? route.query.ticket : "";

async function loadCaptcha() {
  if (captchaLoading.value) {
    return;
  }
  captchaLoading.value = true;
  try {
    const data = await fetchCaptcha();
    captchaId.value = data.captcha_id;
    captchaImg.value = data.image;
    form.value.captchaCode = "";
  } catch (err) {
    error.value = err.message;
  } finally {
    captchaLoading.value = false;
  }
}

function onCaptchaClick() {
  if (!captchaLoading.value) {
    loadCaptcha();
  }
}

// 前台用管理员账号登录后会携带一次性票据跳到后台登录页，这里兑换登录态并进入后台首页。
async function consumeHandoff() {
  if (!initialTicket) {
    return false;
  }
  handoffLoading.value = true;
  try {
    const data = await exchangeHandoffTicket(initialTicket);
    if (data.role !== 1 || !data.token) {
      throw new Error("该账号没有后台管理权限");
    }
    setAuth(data);
    const redirect = typeof route.query.redirect === "string" ? route.query.redirect : "/admin";
    router.replace(redirect);
    return true;
  } catch (err) {
    error.value = err.message || "登录票据无效或已过期，请重新登录";
    return false;
  } finally {
    handoffLoading.value = false;
  }
}

onMounted(async () => {
  loadSiteConfig();
  if (initialTicket && (await consumeHandoff())) {
    return;
  }
  loadCaptcha();
});

watchEffect(() => {
  document.title = `${siteConfig.title} · 后台`;
});

async function onSubmit() {
  if (loading.value) {
    return;
  }
  const email = form.value.email.trim();
  const captchaCode = form.value.captchaCode.trim();
  if (!isEmailOrAccount(email)) {
    error.value = "请输入正确的邮箱或账号";
    return;
  }
  if (!form.value.password) {
    error.value = "请输入密码";
    return;
  }
  if (!captchaId.value) {
    error.value = "验证码已失效，请点击图片刷新";
    await loadCaptcha();
    return;
  }
  if (!captchaCode) {
    error.value = "请输入图形验证码";
    return;
  }

  loading.value = true;
  error.value = "";
  try {
    const data = await login(email, form.value.password, captchaId.value, captchaCode);
    if (data.role !== 1) {
      error.value = "该账号没有后台管理权限";
      await loadCaptcha();
      return;
    }
    setAuth(data);
    const redirect =
      typeof route.query.redirect === "string" ? route.query.redirect : "/admin";
    router.replace(redirect);
  } catch (err) {
    error.value = err.message;
    await loadCaptcha();
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <div class="login-page">
    <n-card
      v-if="handoffLoading"
      class="login-card"
      :title="`${siteConfig.title} · 后台`"
    >
      <n-text depth="3">正在进入后台…</n-text>
    </n-card>
    <n-card v-else class="login-card" :title="`${siteConfig.title} · 后台`">
      <n-text depth="3">管理员使用邮箱或账号、密码和图形验证码登录</n-text>

      <n-form
        label-placement="top"
        :show-feedback="false"
        style="margin-top: 16px"
      >
        <n-form-item label="邮箱或账号">
          <n-input
            v-model:value="form.email"
            placeholder="请输入管理员邮箱或账号 ID"
            :input-props="{ autocomplete: 'username' }"
          />
        </n-form-item>
        <n-form-item label="密码">
          <n-input
            v-model:value="form.password"
            type="password"
            show-password-on="click"
            placeholder="请输入密码"
            :input-props="{ autocomplete: 'current-password' }"
            @keyup.enter="onSubmit"
          />
        </n-form-item>
        <n-form-item label="图形验证码">
          <div class="captcha-row">
            <n-input
              v-model:value="form.captchaCode"
              placeholder="请输入图中 4 位字符"
              :input-props="{ autocomplete: 'off', maxlength: 4 }"
              @keyup.enter="onSubmit"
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
        </n-form-item>
      </n-form>

      <n-alert
        v-if="error"
        type="error"
        style="margin-bottom: 14px"
      >
        {{ error }}
      </n-alert>

      <n-button type="primary" block :loading="loading" @click="onSubmit">
        登 录
      </n-button>
    </n-card>
  </div>
</template>
