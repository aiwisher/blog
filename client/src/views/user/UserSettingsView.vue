<script setup>
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import {
  fetchMyProfile,
  updateMyProfile,
  uploadMyAvatar,
} from "../../api/article";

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

onMounted(loadProfile);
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
          <span>邮箱</span>
          <input :value="email" type="text" disabled />
        </label>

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
  border-radius: 50%;
}

.settings-avatar-img {
  object-fit: cover;
  border: 3px solid #fff;
  box-shadow: 0 0 0 1px var(--border), 0 8px 20px rgba(15, 23, 42, 0.12);
}

.settings-avatar-initial {
  display: grid;
  place-items: center;
  background: linear-gradient(160deg, #e8f7f0, #c9ecdd);
  color: var(--accent-strong);
  font-size: 30px;
  font-weight: 700;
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
