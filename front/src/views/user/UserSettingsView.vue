<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import {
  changeEmail,
  changePassword,
  deleteAccount,
  fetchMyProfile,
  sendChangeEmailCode,
  updateMyProfile,
  uploadMyAvatar,
} from "../../api/article";
import { fetchCaptcha } from "../../api/auth";

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const EMAIL_CODE_COOLDOWN = 60;

const router = useRouter();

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
const savingPassword = ref(false);
const passwordError = ref("");
const passwordSuccess = ref("");
let passwordRedirectTimer = null;

const newEmail = ref("");
const emailCaptchaId = ref("");
const emailCaptchaImg = ref("");
const emailCaptchaCode = ref("");
const emailCaptchaLoading = ref(false);
const emailCode = ref("");
const emailSending = ref(false);
const emailCountdown = ref(0);
const emailCodeTip = ref("");
const emailCurrentPassword = ref("");
const emailSaving = ref(false);
const emailError = ref("");
const emailSuccess = ref("");
let emailCountdownTimer = null;

const deletePassword = ref("");
const deleteConfirmed = ref(false);
const deleting = ref(false);
const deleteError = ref("");
const deleteSuccess = ref("");
let deleteRedirectTimer = null;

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
  if (file.size > 5 * 1024 * 1024) {
    error.value = "头像大小不能超过 5MB";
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
  savingPassword.value = true;
  try {
    await changePassword({
      old_password: oldPassword.value,
      new_password: newPassword.value,
    });
    passwordSuccess.value = "密码修改成功，请使用新密码重新登录";
    oldPassword.value = "";
    newPassword.value = "";
    confirmPassword.value = "";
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

async function loadEmailCaptcha() {
  if (emailCaptchaLoading.value) {
    return;
  }
  emailCaptchaLoading.value = true;
  try {
    const data = await fetchCaptcha();
    emailCaptchaId.value = data.captcha_id;
    emailCaptchaImg.value = data.image;
    emailCaptchaCode.value = "";
  } catch (err) {
    emailError.value = err.message;
  } finally {
    emailCaptchaLoading.value = false;
  }
}

function startEmailCountdown() {
  emailCountdown.value = EMAIL_CODE_COOLDOWN;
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
  if (value.toLowerCase() === (email.value || "").toLowerCase()) {
    emailError.value = "新邮箱不能与当前邮箱相同";
    return;
  }
  if (!emailCaptchaId.value) {
    emailError.value = "图形验证码已失效，请点击图片刷新";
    await loadEmailCaptcha();
    return;
  }
  if (!emailCaptchaCode.value.trim()) {
    emailError.value = "请先输入图形验证码";
    return;
  }

  emailSending.value = true;
  try {
    const data = await sendChangeEmailCode({
      email: value,
      captchaId: emailCaptchaId.value,
      captchaCode: emailCaptchaCode.value.trim(),
    });
    emailCodeTip.value = data.dev_code
      ? `验证码已发送（开发模式下验证码：${data.dev_code}）`
      : "验证码已发送，请查收邮件";
    startEmailCountdown();
    await loadEmailCaptcha();
  } catch (err) {
    emailError.value = err.message;
    await loadEmailCaptcha();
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
  if (value.toLowerCase() === (email.value || "").toLowerCase()) {
    emailError.value = "新邮箱不能与当前邮箱相同";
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
    email.value = data.email || value;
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
    await loadEmailCaptcha();
  } catch (err) {
    emailError.value = err.message;
  } finally {
    emailSaving.value = false;
  }
}

async function submitDeleteAccount() {
  if (deleting.value) {
    return;
  }
  deleteError.value = "";
  deleteSuccess.value = "";
  if (!deletePassword.value) {
    deleteError.value = "请输入当前密码";
    return;
  }
  if (!deleteConfirmed.value) {
    deleteError.value = "请勾选确认已了解注销后果";
    return;
  }
  if (
    !window.confirm(
      "注销后账号无法恢复，个人资料与头像将被清除，评论与聊天记录会匿名保留，确定继续注销吗？"
    )
  ) {
    return;
  }

  deleting.value = true;
  try {
    await deleteAccount({ password: deletePassword.value });
    deleteSuccess.value = "账号已注销，即将返回首页";
    deletePassword.value = "";
    deleteConfirmed.value = false;
    localStorage.removeItem("token");
    localStorage.removeItem("user");
    localStorage.removeItem("chat_blocked_users");
    localStorage.removeItem("chat_shield");
    window.dispatchEvent(new Event("auth-changed"));
    deleteRedirectTimer = setTimeout(() => {
      router.replace("/");
    }, 1000);
  } catch (err) {
    deleteError.value = err.message;
  } finally {
    deleting.value = false;
  }
}

onMounted(() => {
  loadProfile();
  loadEmailCaptcha();
});
onBeforeUnmount(() => {
  if (passwordRedirectTimer) {
    clearTimeout(passwordRedirectTimer);
  }
  if (emailCountdownTimer) {
    clearInterval(emailCountdownTimer);
  }
  if (deleteRedirectTimer) {
    clearTimeout(deleteRedirectTimer);
  }
});
</script>

<template>
  <main class="container settings-main">
    <section class="panel settings-card">
      <h2 class="settings-title">账号设置</h2>
      <p class="settings-sub">
        管理你的头像和昵称，保存后顶栏与评论区会同步更新。
      </p>

      <p v-if="error" class="settings-message is-error">{{ error }}</p>
      <p v-if="loading" class="empty">加载中…</p>

      <template v-else>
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
              支持 png、jpg、jpeg、webp、gif，大小不超过 5MB。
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
          <span>当前邮箱</span>
          <input :value="email" type="text" disabled />
        </label>
        <p class="field-hint">如需更换登录邮箱，请使用下方“换绑邮箱”功能。</p>

        <div class="settings-actions">
          <button
            class="btn btn-primary"
            type="button"
            :disabled="saving"
            @click="onSubmit"
          >
            {{ saving ? "保存中…" : "保存昵称" }}
          </button>
          <button class="btn" type="button" @click="router.push('/')">
            返回首页
          </button>
        </div>

        <p v-if="success" class="settings-message is-success">{{ success }}</p>

        <div class="settings-divider"></div>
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

        <div class="settings-divider"></div>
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
          <span>图形验证码</span>
          <div class="captcha-row">
            <input
              v-model="emailCaptchaCode"
              type="text"
              maxlength="4"
              autocomplete="off"
              placeholder="请输入右侧图中 4 位字符"
            />
            <button
              class="captcha-img-btn"
              type="button"
              :disabled="emailCaptchaLoading"
              title="看不清？点击刷新"
              @click="loadEmailCaptcha"
            >
              <img
                v-if="emailCaptchaImg"
                :src="emailCaptchaImg"
                alt="图形验证码，点击刷新"
              />
              <span v-else>{{ emailCaptchaLoading ? "加载中…" : "点击加载" }}</span>
            </button>
          </div>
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

        <div class="settings-divider"></div>
        <h3 class="settings-section-title">注销账号</h3>
        <p class="field-hint">
          注销后账号无法恢复，个人资料与头像将被清除，评论与聊天记录会匿名保留为“已注销用户”。
        </p>

        <label class="field">
          <span>当前密码</span>
          <input
            v-model="deletePassword"
            type="password"
            autocomplete="current-password"
            placeholder="请输入当前密码"
          />
        </label>
        <label class="check-row settings-delete-check">
          <input v-model="deleteConfirmed" type="checkbox" />
          <span>我已了解注销后果，确认永久注销当前账号</span>
        </label>

        <p v-if="deleteError" class="settings-message is-error">{{ deleteError }}</p>
        <p v-if="deleteSuccess" class="settings-message is-success">
          {{ deleteSuccess }}
        </p>

        <div class="settings-actions">
          <button
            class="btn delete-btn"
            type="button"
            :disabled="deleting"
            @click="submitDeleteAccount"
          >
            {{ deleting ? "注销中…" : "注销账号" }}
          </button>
        </div>
      </template>
    </section>
  </main>
</template>

<style scoped>
.settings-main {
  max-width: 620px;
  padding-top: 32px;
  padding-bottom: 48px;
}

.settings-card {
  padding: 28px 30px 32px;
}

.settings-divider {
  height: 1px;
  margin: 28px 0 22px;
  background: var(--border);
}

.settings-section-title {
  margin: 0 0 6px;
  font-size: 16px;
}

.settings-delete-check {
  margin: 12px 0 4px;
}

.delete-btn {
  background: var(--danger);
  border-color: var(--pixel-line);
  color: #fff;
}

.delete-btn:hover:not(:disabled) {
  background: #b91c1c;
  border-color: var(--pixel-line);
}

.settings-title {
  margin: 0 0 6px;
  font-size: 22px;
}

.settings-sub {
  margin: 0 0 22px;
  color: var(--text-secondary);
  font-size: 13px;
}

.settings-avatar-row {
  display: flex;
  align-items: center;
  gap: 18px;
  margin-bottom: 20px;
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
</style>
