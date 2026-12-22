<script setup>
import { onMounted, ref, watchEffect } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import { fetchCaptcha, login, createAdminHandoffTicket } from "../../api/auth";
import PixelIcon from "../../components/PixelIcon.vue";
import PixelMascot from "../../components/PixelMascot.vue";
import { pageTitle, siteConfig } from "../../utils/siteConfig";

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const ACCOUNT_PATTERN = /^\d+$/;

function isEmailOrAccount(value) {
  return EMAIL_PATTERN.test(value) || ACCOUNT_PATTERN.test(value);
}
const adminUrl =
  (import.meta.env.VITE_ADMIN_URL || "/admin").replace(/\/+$/, "");

const router = useRouter();
const route = useRoute();

const email = ref(
  typeof route.query.email === "string" ? route.query.email : ""
);
const mascotSleeping = ref(false);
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
  <main class="container login-wrap pixel-login">
    <section class="login-scene" aria-label="像素小屋欢迎场景">
      <div class="login-scene-window">
        <div class="login-scene-hud">
          <span class="login-hud-status"><i></i> LOGIN TERMINAL</span>
          <span>SAVE SLOT · 01</span>
        </div>
        <div class="login-scene-sky">
          <span class="login-scene-sun" aria-hidden="true"></span>
          <span class="login-scene-cloud lc-a" aria-hidden="true"></span>
          <span class="login-scene-cloud lc-b" aria-hidden="true"></span>
          <span class="login-spark ls-1" aria-hidden="true"></span>
          <span class="login-spark ls-2" aria-hidden="true"></span>
          <span class="login-spark ls-3" aria-hidden="true"></span>
          <span class="pixel-meteor pm-1" aria-hidden="true"></span>
          <span class="pixel-meteor pm-2" aria-hidden="true"></span>
          <span class="pixel-meteor pm-3" aria-hidden="true"></span>
          <span class="pixel-cross pc-1" aria-hidden="true"></span>
          <span class="pixel-cross pc-2" aria-hidden="true"></span>
          <span class="pixel-cross pc-3" aria-hidden="true"></span>
          <span class="pixel-cross pc-4" aria-hidden="true"></span>
          <span class="pixel-dust pd-1" aria-hidden="true"></span>
          <span class="pixel-dust pd-2" aria-hidden="true"></span>
          <span class="pixel-dust pd-3" aria-hidden="true"></span>
          <span class="pixel-dust pd-4" aria-hidden="true"></span>
          <div class="login-mascot">
            <PixelMascot :size="210" @sleep-change="mascotSleeping = $event" />
          </div>
          <div class="login-bubble">
            <template v-if="mascotSleeping">
              呼噜呼噜…恶魔叮睡着了，<br />摸摸头叫醒它继续冒险吧。
            </template>
            <template v-else>
              欢迎回来，冒险者！<br />恶魔叮在等你继续今天的像素冒险。
            </template>
          </div>
          <div class="login-ground" aria-hidden="true"></div>
        </div>
      </div>
      <p class="login-scene-caption">PIXEL SAKURA HOUSE · 我的像素小屋</p>
    </section>

    <form class="login-card pixel-login-card" @submit.prevent="onSubmit">
      <div class="login-brand">
        <span class="brand-mark"><PixelIcon name="cat" :size="20" /></span>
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

<style scoped>
.pixel-login {
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) minmax(0, 0.95fr);
  align-items: center;
  gap: 34px;
  max-width: 980px;
  padding-top: 42px;
  padding-bottom: 72px;
}

.login-scene {
  min-width: 0;
}

.login-scene-window {
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--card-bg);
  box-shadow: 8px 8px 0 var(--pixel-ink);
  overflow: hidden;
}

.login-scene-hud {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 12px;
  border-bottom: 2px solid var(--pixel-line);
  background: var(--accent);
  color: #fff;
  font-family: var(--font-pixel);
  font-size: 7px;
  letter-spacing: 0.04em;
}

.login-hud-status {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.login-hud-status i {
  width: 6px;
  height: 6px;
  background: #fff;
  animation: login-blink 1.4s steps(2) infinite;
}

.login-scene-sky {
  position: relative;
  height: 330px;
  background: linear-gradient(180deg, #ffd3e8 0%, #ffebf5 58%, #fff8fc 100%);
  overflow: hidden;
}

[data-theme="dark"] .login-scene-sky {
  background: linear-gradient(180deg, #2b1839 0%, #402249 50%, #261930 100%);
}

.login-scene-sun {
  position: absolute;
  top: 28px;
  right: 38px;
  width: 38px;
  height: 38px;
  background: var(--star);
  box-shadow:
    0 -7px 0 -2px var(--star),
    0 7px 0 -2px var(--star),
    -7px 0 0 -2px var(--star),
    7px 0 0 -2px var(--star);
}

.login-scene-cloud {
  position: absolute;
  height: 12px;
  background: #fff;
  opacity: 0.9;
  box-shadow:
    12px -8px 0 0 #fff,
    24px -4px 0 0 #fff,
    36px 0 0 0 #fff,
    12px 4px 0 0 #fff,
    24px 4px 0 0 #fff;
}

[data-theme="dark"] .login-scene-cloud {
  background: #4c3262;
  box-shadow:
    12px -8px 0 0 #4c3262,
    24px -4px 0 0 #4c3262,
    36px 0 0 0 #4c3262,
    12px 4px 0 0 #4c3262,
    24px 4px 0 0 #4c3262;
}

.lc-a { top: 42px; left: 36px; }
.lc-b { top: 78px; left: 180px; transform: scale(0.72); opacity: 0.75; }

.login-spark {
  position: absolute;
  width: 6px;
  height: 6px;
  background: var(--star);
  animation: login-blink 2.4s steps(2) infinite;
}

.ls-1 { top: 22px; left: 230px; }
.ls-2 { top: 110px; left: 46px; animation-delay: 0.7s; width: 4px; height: 4px; }
.ls-3 { top: 68px; right: 94px; animation-delay: 1.3s; width: 4px; height: 4px; }

.login-mascot {
  position: absolute;
  left: 34%;
  bottom: 16px;
  transform: translateX(-50%);
  z-index: 2;
}

.login-bubble {
  position: absolute;
  top: 82px;
  right: 12px;
  z-index: 3;
  max-width: 148px;
  padding: 10px 12px;
  border: 2px solid var(--pixel-line);
  border-radius: 6px;
  background: var(--card-bg);
  color: var(--text);
  font-size: 11.5px;
  line-height: 1.7;
  box-shadow: 3px 3px 0 var(--pixel-ink);
}

.login-bubble::before {
  content: "";
  position: absolute;
  left: -8px;
  bottom: 14px;
  width: 8px;
  height: 8px;
  background: var(--card-bg);
  border-left: 2px solid var(--pixel-line);
  border-bottom: 2px solid var(--pixel-line);
}

.login-ground {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 38px;
  border-top: 2px solid var(--pixel-line);
  background: var(--accent-soft);
}

.login-scene-caption {
  margin: 16px 0 0;
  color: var(--text-tertiary);
  font-family: var(--font-pixel);
  font-size: 8px;
  letter-spacing: 0.08em;
  text-align: center;
}

.pixel-login-card {
  max-width: none;
  width: 100%;
}

@keyframes login-blink {
  50% {
    opacity: 0.3;
  }
}

@media (max-width: 820px) {
  .pixel-login {
    grid-template-columns: 1fr;
    gap: 22px;
    max-width: 460px;
    padding-top: 26px;
  }

  .login-scene-sky {
    height: 268px;
  }

  .login-mascot {
    left: 32%;
    transform: translateX(-50%) scale(0.72);
    transform-origin: bottom center;
  }

  .login-bubble {
    top: 12px;
    right: 8px;
    max-width: 176px;
    font-size: 10.5px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .login-hud-status i,
  .login-spark {
    animation: none;
  }
}
</style>
