<script setup>
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import {
  NAlert,
  NAvatar,
  NButton,
  NCard,
  NSpin,
  NTag,
  useMessage,
} from "naive-ui";
import { fetchProfile } from "../../api/profile";

const FRONT_URL = import.meta.env.VITE_FRONT_URL || "http://localhost:5173";

const router = useRouter();
const message = useMessage();

const profile = ref(null);
const loading = ref(false);
const error = ref("");

const initial = computed(() =>
  (profile.value?.nickname || "A").slice(0, 1).toUpperCase()
);

const githubUrl = computed(() => {
  const value = (profile.value?.github || "").trim();
  if (!value) {
    return "";
  }
  if (/^https?:\/\//i.test(value)) {
    return value;
  }
  return `https://github.com/${value.replace(/^@/, "")}`;
});

function formatDate(value) {
  if (!value) {
    return "-";
  }
  return new Date(value).toLocaleDateString("zh-CN");
}

async function loadProfile() {
  loading.value = true;
  error.value = "";
  try {
    profile.value = await fetchProfile();
  } catch (err) {
    error.value = err.message;
    message.error(err.message);
  } finally {
    loading.value = false;
  }
}

onMounted(loadProfile);
</script>

<template>
  <div class="profile-page">
    <n-spin :show="loading">
      <n-alert v-if="error" type="error" class="profile-alert">
        {{ error }}
        <n-button text type="primary" @click="loadProfile">重新加载</n-button>
      </n-alert>

      <template v-if="profile">
        <n-card class="profile-head">
          <div class="profile-head-inner">
            <n-avatar
              round
              :size="88"
              :src="profile.avatar || undefined"
              class="profile-avatar"
            >
              {{ initial }}
            </n-avatar>
            <div class="profile-head-info">
              <div class="profile-head-top">
                <h1 class="profile-head-name">{{ profile.nickname }}</h1>
                <n-button
                  type="primary"
                  @click="router.push({ name: 'profile-edit' })"
                >
                  编辑资料
                </n-button>
              </div>
              <p class="profile-meta">账号 ID：{{ profile.user_id }}</p>
              <p class="profile-meta">邮箱：{{ profile.email }}</p>
              <p class="profile-signature">
                {{ profile.signature || "还没有个性签名，点击“编辑资料”写一句吧。" }}
              </p>
              <p v-if="profile.address" class="profile-meta">
                现居 {{ profile.address }}
              </p>
            </div>
          </div>
        </n-card>

        <div class="profile-grid">
          <n-card title="个人履历 · 工作经历与就业情况" class="profile-grid-wide">
            <p v-if="profile.work_experience" class="profile-text">
              {{ profile.work_experience }}
            </p>
            <p v-else class="profile-empty">尚未填写工作经历与就业情况。</p>
          </n-card>

          <n-card title="毕业院校 · 求学经历" class="profile-grid-wide">
            <p v-if="profile.education" class="profile-text">
              {{ profile.education }}
            </p>
            <p v-else class="profile-empty">尚未填写毕业院校与求学经历。</p>
          </n-card>

          <n-card title="现居地址">
            <p v-if="profile.address" class="profile-text">{{ profile.address }}</p>
            <p v-else class="profile-empty">尚未填写现居地址。</p>
          </n-card>

          <n-card title="GitHub">
            <a
              v-if="profile.github"
              class="profile-link"
              :href="githubUrl"
              target="_blank"
              rel="noopener"
            >
              {{ profile.github }}
            </a>
            <p v-else class="profile-empty">尚未填写 GitHub 账号。</p>
          </n-card>

          <n-card title="社交账号" class="profile-grid-wide">
            <div v-if="profile.social_accounts.length > 0" class="profile-socials">
              <a
                v-for="(item, index) in profile.social_accounts"
                :key="index"
                class="profile-social"
                :href="item.url"
                target="_blank"
                rel="noopener"
              >
                <span class="profile-social-name">{{ item.name }}</span>
                <span class="profile-social-url">{{ item.url }}</span>
              </a>
            </div>
            <p v-else class="profile-empty">尚未填写社交账号。</p>
          </n-card>

          <n-card title="技术领域">
            <div v-if="profile.tech_fields.length > 0" class="profile-tags">
              <n-tag
                v-for="item in profile.tech_fields"
                :key="item"
                type="success"
                round
                :bordered="false"
              >
                {{ item }}
              </n-tag>
            </div>
            <p v-else class="profile-empty">尚未填写技术领域。</p>
          </n-card>

          <n-card title="兴趣爱好">
            <div v-if="profile.hobbies.length > 0" class="profile-tags">
              <n-tag
                v-for="item in profile.hobbies"
                :key="item"
                type="success"
                round
                :bordered="false"
              >
                {{ item }}
              </n-tag>
            </div>
            <p v-else class="profile-empty">尚未填写兴趣爱好。</p>
          </n-card>

          <n-card title="个人置顶" class="profile-grid-wide">
            <div v-if="profile.pinned_articles.length > 0" class="profile-pinned">
              <a
                v-for="(item, index) in profile.pinned_articles"
                :key="item.id"
                class="profile-pinned-item"
                :href="`${FRONT_URL}/article/${item.id}`"
                target="_blank"
                rel="noopener"
              >
                <span class="profile-pinned-no">{{ index + 1 }}</span>
                <span class="profile-pinned-title">{{ item.title }}</span>
                <span class="profile-pinned-meta">
                  浏览 {{ item.view_count }} · {{ formatDate(item.created_at) }}
                </span>
              </a>
            </div>
            <p v-else class="profile-empty">尚未设置置顶文章。</p>
          </n-card>
        </div>
      </template>
    </n-spin>
  </div>
</template>

<style scoped>
.profile-page {
  max-width: 960px;
}

.profile-alert {
  margin-bottom: 16px;
}

.profile-head-inner {
  display: flex;
  align-items: center;
  gap: 24px;
}

.profile-avatar {
  flex-shrink: 0;
  border: 3px solid #fff;
  box-shadow: 0 0 0 1px #e5e7eb, 0 10px 24px rgba(15, 23, 42, 0.12);
}

.profile-head-info {
  flex: 1;
  min-width: 0;
}

.profile-head-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.profile-head-name {
  margin: 0;
  font-size: 26px;
  line-height: 1.3;
}

.profile-meta {
  margin: 4px 0 0;
  color: #6b7280;
  font-size: 13px;
}

.profile-signature {
  margin: 8px 0 0;
  color: #374151;
  font-size: 14px;
  line-height: 1.7;
}

.profile-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  margin-top: 16px;
}

.profile-grid-wide {
  grid-column: 1 / -1;
}

.profile-text {
  margin: 0;
  color: #374151;
  font-size: 14px;
  line-height: 1.85;
  white-space: pre-line;
}

.profile-empty {
  margin: 0;
  color: #9ca3af;
  font-size: 13px;
}

.profile-link {
  color: #0e7f5a;
  font-size: 14px;
  text-decoration: none;
  word-break: break-all;
}

.profile-link:hover {
  text-decoration: underline;
}

.profile-socials {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.profile-social {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 10px 14px;
  border: 1px solid #e5e7eb;
  border-radius: 10px;
  color: inherit;
  text-decoration: none;
}

.profile-social:hover {
  border-color: #cdece0;
  background: #f0faf5;
}

.profile-social-name {
  font-size: 14px;
  font-weight: 600;
}

.profile-social-url {
  max-width: 62%;
  overflow: hidden;
  color: #6b7280;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.profile-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.profile-pinned {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.profile-pinned-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 12px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  color: inherit;
  text-decoration: none;
}

.profile-pinned-item:hover {
  border-color: #cdece0;
  background: #f0faf5;
}

.profile-pinned-no {
  width: 24px;
  height: 24px;
  display: grid;
  place-items: center;
  border-radius: 6px;
  background: #e8f7f0;
  color: #0e7f5a;
  font-size: 12px;
  font-weight: 700;
}

.profile-pinned-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.profile-pinned-meta {
  color: #6b7280;
  font-size: 12px;
}

@media (max-width: 768px) {
  .profile-head-inner {
    flex-direction: column;
    text-align: center;
  }

  .profile-head-top {
    justify-content: center;
  }

  .profile-grid {
    grid-template-columns: 1fr;
  }
}
</style>
