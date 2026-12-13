<script setup>
import { computed, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";

const route = useRoute();
const router = useRouter();

function readUser() {
  try {
    return JSON.parse(localStorage.getItem("user") || "null");
  } catch {
    return null;
  }
}

const user = ref(readUser());
const userInitial = computed(() =>
  (user.value?.username || "U").slice(0, 1).toUpperCase()
);
const isAdminRoute = computed(() => route.path.startsWith("/admin"));

// 登录/退出后路由会变化，这里同步头部展示的用户信息。
watch(
  () => route.fullPath,
  () => {
    user.value = readUser();
  }
);

function logout() {
  localStorage.removeItem("token");
  localStorage.removeItem("user");
  user.value = null;
  router.push("/");
}
</script>

<template>
  <header v-if="!isAdminRoute" class="site-header">
    <div class="container header-inner">
      <RouterLink class="brand" to="/">
        <span class="brand-mark">G</span>
        <span class="brand-text">
          <span class="brand-name">我的博客</span>
          <span class="brand-sub">SHARE &amp; LEARN</span>
        </span>
      </RouterLink>

      <nav class="header-nav">
        <RouterLink class="nav-link" to="/" aria-label="首页">
          <svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M3 10.5 12 3l9 7.5" />
            <path d="M5.5 9.5V21h13V9.5" />
            <path d="M9.5 21v-6h5v6" />
          </svg>
          <span class="nav-text">首页</span>
        </RouterLink>
        <RouterLink class="nav-link" to="/ranking" aria-label="排行榜">
          <svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M4 20h16" />
            <rect x="5" y="11" width="3.6" height="6" rx="1" />
            <rect x="10.2" y="7" width="3.6" height="10" rx="1" />
            <rect x="15.4" y="4" width="3.6" height="13" rx="1" />
          </svg>
          <span class="nav-text">排行榜</span>
        </RouterLink>
      </nav>

      <div class="header-user">
        <template v-if="user">
          <RouterLink
            v-if="user.role === 1"
            class="header-admin"
            to="/admin/articles"
          >
            后台管理
          </RouterLink>
          <span class="user-avatar">{{ userInitial }}</span>
          <span class="header-username">{{ user.username }}</span>
          <button class="header-logout" type="button" @click="logout">
            退出
          </button>
        </template>
        <RouterLink v-else class="header-login" to="/login">
          <svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true">
            <circle cx="12" cy="8" r="3.6" />
            <path d="M4.5 20c1.2-3.4 4-5.2 7.5-5.2s6.3 1.8 7.5 5.2" />
          </svg>
          登录
        </RouterLink>
      </div>
    </div>
  </header>

  <RouterView />

  <footer v-if="!isAdminRoute" class="site-footer">
    <div class="container footer-inner">
      <span>© 2026 我的博客 · 分享代码学习经验</span>
      <span class="footer-dim">Vue · Gin · GORM</span>
    </div>
  </footer>
</template>
