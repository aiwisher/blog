<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import {
  changeEmail,
  changePassword,
  fetchMyProfile,
  sendChangeEmailCode,
  sendChangePasswordCode,
  updateMyProfile,
  uploadMyAvatar,
} from "../../api/article";
import { siteConfig } from "../../utils/siteConfig";

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

const router = useRouter();

const activeSection = ref("profile");
const loading = ref(false);
const saving = ref(false);
const uploading = ref(false);
const error = ref("");
const success = ref("");
const nickname = ref("");
const email = ref("");
const avatar = ref("");
const avatarInput = ref(null);
const oldPassword = ref("");
const newPassword = ref("");
const confirmPassword = ref("");
const passwordEmailCode = ref("");
const passwordEmailSending = ref(false);
const passwordEmailCountdown = ref(0);
const passwordEmailCodeTip = ref("");
const savingPassword = ref(false);
const passwordError = ref("");
const passwordSuccess = ref("");
let passwordRedirectTimer = null;
let passwordEmailCountdownTimer = null;

const newEmail = ref("");
const emailCode = ref("");
const emailSending = ref(false);
const emailCountdown = ref(0);
const emailCodeTip = ref("");
const emailCurrentPassword = ref("");
const emailSaving = ref(false);
const emailError = ref("");
const emailSuccess = ref("");
let emailCountdownTimer = null;

const initial = computed(() => (nickname.value || "U").slice(0, 1).toUpperCase());

async function loadProfile() {
  loading.value = true;
  error.value = "";
  try {
    const data = await fetchMyProfile();
    nickname.value = data.nickname || "";
    email.value = data.email || "";
    avatar.value = data.avatar || "";
  } catch (err) {
    error.value = err.message;
  } finally {
    loading.value = false;
  }
}

function onAvatarClick() {
  if (!uploading.value) {
    avatarInput.value?.click();
  }
}

async function onAvatarChange(event) {
  const file = event.target.files?.[0];
  event.target.value = "";
  if (!file) {
    return;
  }
  if (file.size > siteConfig.avatar_max_size_mb * 1024 * 1024) {
    error.value = `头像大小不能超过 ${siteConfig.avatar_max_size_mb}MB`;
    return;
  }
  uploading.value = true;
  error.value = "";
  success.value = "";
  try {
    const data = await uploadMyAvatar(file);
    avatar.value = data.avatar;
    success.value = "头像上传成功";
    window.dispatchEvent(new CustomEvent("my-profile-updated"));
  } catch (err) {
    error.value = err.message;
  } finally {
    uploading.value = false;
  }
}

async function onSubmit() {
  if (saving.value) {
    return;
  }
  const value = nickname.value.trim();
  if (!value) {
    error.value = "昵称不能为空";
    return;
  }
  saving.value = true;
  error.value = "";
  success.value = "";
  try {
    await updateMyProfile({ nickname: value });
    const storedUser = JSON.parse(localStorage.getItem("user") || "{}");
    storedUser.nickname = value;
    localStorage.setItem("user", JSON.stringify(storedUser));
    nickname.value = value;
    success.value = "昵称已保存";
    window.dispatchEvent(new CustomEvent("my-profile-updated"));
  } catch (err) {
    error.value = err.message;
  } finally {
    saving.value = false;
  }
}

async function submitPassword() {
  if (savingPassword.value) {
    return;
  }
  passwordError.value = "";
  passwordSuccess.value = "";
  if (!oldPassword.value) {
    passwordError.value = "请输入原密码";
    return;
  }
  if ([...newPassword.value].length < 6) {
    passwordError.value = "新密码长度不能少于 6 位";
    return;
  }
  if (passwordConfirmMismatch()) {
    return;
  }
  if (!/^\d{6}$/.test(passwordEmailCode.value.trim())) {
    passwordError.value = "请输入 6 位邮箱验证码";
    return;
  }
  savingPassword.value = true;
  try {
    await changePassword({
      old_password: oldPassword.value,
      new_password: newPassword.value,
      email_code: passwordEmailCode.value.trim(),
    });
    passwordSuccess.value = "密码修改成功，请使用新密码重新登录";
    oldPassword.value = "";
    newPassword.value = "";
    confirmPassword.value = "";
    passwordEmailCode.value = "";
    passwordEmailCodeTip.value = "";
    localStorage.removeItem("token");
    localStorage.removeItem("user");
    localStorage.removeItem("chat_blocked_users");
    localStorage.removeItem("chat_shield");
    window.dispatchEvent(new Event("auth-changed"));
    passwordRedirectTimer = setTimeout(() => {
      router.replace({ name: "login", query: { redirect: "/settings" } });
    }, 800);
  } catch (err) {
    passwordError.value = err.message;
  } finally {
    savingPassword.value = false;
  }
}

function passwordConfirmMismatch() {
  if (newPassword.value !== confirmPassword.value) {
    passwordError.value = "两次输入的新密码不一致";
    return true;
  }
  if (newPassword.value === oldPassword.value) {
    passwordError.value = "新密码不能与原密码相同";
    return true;
  }
  return false;
}

function startPasswordCountdown() {
  passwordEmailCountdown.value = siteConfig.email_code_cooldown_seconds;
  if (passwordEmailCountdownTimer) {
    clearInterval(passwordEmailCountdownTimer);
  }
  passwordEmailCountdownTimer = setInterval(() => {
    passwordEmailCountdown.value -= 1;
    if (passwordEmailCountdown.value <= 0) {
      clearInterval(passwordEmailCountdownTimer);
      passwordEmailCountdownTimer = null;
      passwordEmailCountdown.value = 0;
    }
  }, 1000);
}

async function onSendPasswordCode() {
  if (passwordEmailSending.value || passwordEmailCountdown.value > 0) {
    return;
  }
  passwordError.value = "";
  passwordSuccess.value = "";
  passwordEmailCodeTip.value = "";
  passwordEmailSending.value = true;
  try {
    const data = await sendChangePasswordCode();
    passwordEmailCodeTip.value = data.dev_code
      ? `验证码已发送（开发模式下验证码：${data.dev_code}）`
      : "验证码已发送，请查收绑定邮箱";
    startPasswordCountdown();
  } catch (err) {
    passwordError.value = err.message;
  } finally {
    passwordEmailSending.value = false;
  }
}

function startEmailCountdown() {
  emailCountdown.value = siteConfig.email_code_cooldown_seconds;
  if (emailCountdownTimer) {
    clearInterval(emailCountdownTimer);
  }
  emailCountdownTimer = setInterval(() => {
    emailCountdown.value -= 1;
    if (emailCountdown.value <= 0) {
      clearInterval(emailCountdownTimer);
      emailCountdownTimer = null;
      emailCountdown.value = 0;
    }
  }, 1000);
}

async function onSendChangeEmailCode() {
  if (emailSending.value || emailCountdown.value > 0) {
    return;
  }
  emailError.value = "";
  emailSuccess.value = "";
  emailCodeTip.value = "";
  const value = newEmail.value.trim();
  if (!EMAIL_PATTERN.test(value)) {
    emailError.value = "请输入正确的新邮箱地址";
    return;
  }

  emailSending.value = true;
  try {
    const data = await sendChangeEmailCode({
      email: value,
    });
    emailCodeTip.value = data.dev_code
      ? `验证码已发送（开发模式下验证码：${data.dev_code}）`
      : "验证码已发送，请查收邮件";
    startEmailCountdown();
  } catch (err) {
    emailError.value = err.message;
  } finally {
    emailSending.value = false;
  }
}

async function submitChangeEmail() {
  if (emailSaving.value) {
    return;
  }
  emailError.value = "";
  emailSuccess.value = "";
  const value = newEmail.value.trim();
  if (!EMAIL_PATTERN.test(value)) {
    emailError.value = "请输入正确的新邮箱地址";
    return;
  }
  if (!/^\d{6}$/.test(emailCode.value.trim())) {
    emailError.value = "请输入 6 位邮箱验证码";
    return;
  }
  if (!emailCurrentPassword.value) {
    emailError.value = "请输入当前密码";
    return;
  }

  emailSaving.value = true;
  try {
    const data = await changeEmail({
      new_email: value,
      email_code: emailCode.value.trim(),
      current_password: emailCurrentPassword.value,
    });
    email.value = data.email || email.value;
    try {
      const storedUser = JSON.parse(localStorage.getItem("user") || "{}");
      if (storedUser && storedUser.email !== undefined) {
        storedUser.email = email.value;
        localStorage.setItem("user", JSON.stringify(storedUser));
      }
    } catch {
      // 本地用户信息解析失败不影响换绑结果
    }
    newEmail.value = "";
    emailCode.value = "";
    emailCurrentPassword.value = "";
    emailCodeTip.value = "";
    emailSuccess.value = "邮箱已更新，下次请使用新邮箱登录";
  } catch (err) {
    emailError.value = err.message;
  } finally {
    emailSaving.value = false;
  }
}

onMounted(() => {
  loadProfile();
});
onBeforeUnmount(() => {
  if (passwordRedirectTimer) {
    clearTimeout(passwordRedirectTimer);
  }
  if (passwordEmailCountdownTimer) {
    clearInterval(passwordEmailCountdownTimer);
  }
  if (emailCountdownTimer) {
    clearInterval(emailCountdownTimer);
  }
});
</script>

<template>
  <main class="container settings-main">
    <div class="settings-layout">
      <aside class="panel settings-nav">
        <div>
          <h2 class="settings-title">账号设置</h2>
          <p class="settings-sub">管理个人资料、登录密码与绑定邮箱。</p>
        </div>

        <nav class="settings-nav-list" aria-label="设置分类">
          <button
            type="button"
            class="settings-nav-item"
            :class="{ active: activeSection === 'profile' }"
            @click="activeSection = 'profile'"
          >
            个人资料
          </button>
          <button
            type="button"
            class="settings-nav-item"
            :class="{ active: activeSection === 'password' }"
            @click="activeSection = 'password'"
          >
            修改密码
          </button>
          <button
            type="button"
            class="settings-nav-item"
            :class="{ active: activeSection === 'email' }"
            @click="activeSection = 'email'"
          >
            换绑邮箱
          </button>
        </nav>

        <button class="btn settings-back-btn" type="button" @click="router.push('/')">
          返回首页
        </button>
      </aside>

      <section class="panel settings-card">
        <p v-if="error" class="settings-message is-error">{{ error }}</p>
        <p v-if="loading" class="empty">加载中…</p>

        <template v-else>
          <template v-if="activeSection === 'profile'">
            <h3 class="settings-section-title">个人资料</h3>
            <p class="field-hint">修改头像和昵称，保存后顶栏与评论区会同步更新。</p>

            <div class="settings-avatar-row">
              <img
                v-if="avatar"
                :src="avatar"
                class="settings-avatar-img"
                alt="头像"
              />
              <span v-else class="settings-avatar-initial">{{ initial }}</span>
              <div class="settings-avatar-actions">
                <button
                  class="btn"
                  type="button"
                  :disabled="uploading"
                  @click="onAvatarClick"
                >
                  {{ uploading ? "上传中…" : "上传头像" }}
                </button>
                <input
                  ref="avatarInput"
                  class="file-input-hidden"
                  type="file"
                  accept="image/png,image/jpeg,image/webp,image/gif"
                  :disabled="uploading"
                  @change="onAvatarChange"
                />
                <p class="field-hint">
                  支持 {{ siteConfig.allowed_extensions.join("、") }}，大小不超过
                  {{ siteConfig.avatar_max_size_mb }}MB。
                </p>
              </div>
            </div>

            <label class="field">
              <span>昵称</span>
              <input
                v-model="nickname"
                type="text"
                maxlength="30"
                placeholder="请输入昵称"
              />
            </label>
            <p class="field-hint">昵称最多 30 个字，评论区会显示新昵称。</p>

            <label class="field">
              <span>当前邮箱（已脱敏）</span>
              <input :value="email" type="text" disabled />
            </label>
            <p class="field-hint">如需更换登录邮箱，请切换到左侧“换绑邮箱”。</p>

            <div class="settings-actions">
              <button
                class="btn btn-primary"
                type="button"
                :disabled="saving"
                @click="onSubmit"
              >
                {{ saving ? "保存中…" : "保存昵称" }}
              </button>
            </div>

            <p v-if="success" class="settings-message is-success">{{ success }}</p>
          </template>

          <template v-else-if="activeSection === 'password'">
            <h3 class="settings-section-title">修改密码</h3>
            <p class="field-hint">
              修改成功后当前登录态会失效，需要使用新密码重新登录。
            </p>

            <label class="field">
              <span>原密码</span>
              <input
                v-model="oldPassword"
                type="password"
                autocomplete="current-password"
                placeholder="请输入原密码"
              />
            </label>

            <div class="field">
              <span>邮箱验证码</span>
              <div class="code-row">
                <input
                  v-model="passwordEmailCode"
                  type="text"
                  inputmode="numeric"
                  maxlength="6"
                  autocomplete="one-time-code"
                  placeholder="发送到绑定邮箱的 6 位验证码"
                />
                <button
                  class="btn code-btn"
                  type="button"
                  :disabled="passwordEmailSending || passwordEmailCountdown > 0"
                  @click="onSendPasswordCode"
                >
                  {{
                    passwordEmailSending
                      ? "发送中…"
                      : passwordEmailCountdown > 0
                        ? `${passwordEmailCountdown} 秒后重发`
                        : "获取验证码"
                  }}
                </button>
              </div>
              <p v-if="passwordEmailCodeTip" class="field-hint code-tip">
                {{ passwordEmailCodeTip }}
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

            <p v-if="passwordError" class="settings-message is-error">
              {{ passwordError }}
            </p>
            <p v-if="passwordSuccess" class="settings-message is-success">
              {{ passwordSuccess }}
            </p>

            <div class="settings-actions">
              <button
                class="btn btn-primary"
                type="button"
                :disabled="savingPassword"
                @click="submitPassword"
              >
                {{ savingPassword ? "提交中…" : "修改密码" }}
              </button>
            </div>
          </template>

          <template v-else>
            <h3 class="settings-section-title">换绑邮箱</h3>
            <p class="field-hint">
              换绑后请使用新邮箱登录；需要验证新邮箱并输入当前密码。
            </p>

            <label class="field">
              <span>新邮箱</span>
              <input
                v-model="newEmail"
                type="email"
                maxlength="128"
                autocomplete="email"
                placeholder="请输入新邮箱地址"
              />
            </label>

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
                  :disabled="emailSending || emailCountdown > 0"
                  @click="onSendChangeEmailCode"
                >
                  {{
                    emailSending
                      ? "发送中…"
                      : emailCountdown > 0
                        ? `${emailCountdown} 秒后重发`
                        : "获取验证码"
                  }}
                </button>
              </div>
              <p v-if="emailCodeTip" class="field-hint code-tip">{{ emailCodeTip }}</p>
            </div>

            <label class="field">
              <span>当前密码</span>
              <input
                v-model="emailCurrentPassword"
                type="password"
                autocomplete="current-password"
                placeholder="请输入当前登录密码"
              />
            </label>

            <p v-if="emailError" class="settings-message is-error">{{ emailError }}</p>
            <p v-if="emailSuccess" class="settings-message is-success">
              {{ emailSuccess }}
            </p>

            <div class="settings-actions">
              <button
                class="btn btn-primary"
                type="button"
                :disabled="emailSaving"
                @click="submitChangeEmail"
              >
                {{ emailSaving ? "提交中…" : "确认换绑" }}
              </button>
            </div>
          </template>
        </template>
      </section>
    </div>
  </main>
</template>

<style scoped>
.settings-main {
  max-width: 960px;
  padding-top: 32px;
  padding-bottom: 48px;
}

.settings-layout {
  display: grid;
  grid-template-columns: 220px minmax(0, 1fr);
  gap: 20px;
  align-items: start;
}

.settings-nav {
  position: sticky;
  top: 24px;
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding: 22px 18px;
}

.settings-nav-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.settings-nav-item {
  padding: 10px 12px;
  border: 2px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--text-secondary);
  font-size: 14px;
  text-align: left;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.settings-nav-item:hover {
  background: var(--accent-soft);
  color: var(--text);
}

.settings-nav-item.active {
  border-color: var(--pixel-line);
  background: var(--accent-soft);
  color: var(--accent-strong);
  font-weight: 600;
}

.settings-back-btn {
  width: 100%;
}

.settings-card {
  min-width: 0;
  padding: 26px 28px 30px;
}

.settings-section-title {
  margin: 0 0 8px;
  font-size: 18px;
}

.settings-title {
  margin: 0 0 6px;
  font-size: 22px;
}

.settings-sub {
  margin: 0;
  color: var(--text-secondary);
  font-size: 13px;
}

.settings-avatar-row {
  display: flex;
  align-items: center;
  gap: 18px;
  margin: 18px 0 20px;
}

.settings-avatar-img,
.settings-avatar-initial {
  width: 84px;
  height: 84px;
  flex-shrink: 0;
  border-radius: 8px;
}

.settings-avatar-img {
  object-fit: cover;
  border: 3px solid var(--pixel-line);
  box-shadow: 3px 3px 0 var(--pixel-ink);
}

.settings-avatar-initial {
  display: grid;
  place-items: center;
  border: 2px solid var(--pixel-line);
  background: var(--accent-soft);
  color: var(--accent-strong);
  font-family: var(--font-display);
  font-size: 32px;
  font-weight: 400;
  box-shadow: 3px 3px 0 var(--pixel-ink);
}

.settings-avatar-actions {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
}

.file-input-hidden {
  display: none;
}

.settings-actions {
  display: flex;
  gap: 10px;
  margin-top: 22px;
}

.settings-message {
  margin: 14px 0 0;
  font-size: 13px;
}

.settings-message.is-error {
  color: var(--danger);
}

.settings-message.is-success {
  color: var(--accent-strong);
}

@media (max-width: 760px) {
  .settings-main {
    max-width: 620px;
  }

  .settings-layout {
    grid-template-columns: 1fr;
  }

  .settings-nav {
    position: static;
  }

  .settings-nav-list {
    flex-direction: row;
    flex-wrap: wrap;
  }

  .settings-nav-item {
    flex: 1;
    text-align: center;
    white-space: nowrap;
  }
}
</style>
