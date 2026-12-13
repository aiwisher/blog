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
  (user.value?.username || "A").slice(0, 1).toUpperCase()
);
const pageTitle = computed(() => route.meta.title || "后台管理");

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
  router.push("/login");
}
</script>

<template>
  <div class="admin-shell">
    <aside class="admin-sidebar">
      <RouterLink class="admin-brand" to="/admin/articles">
        <span class="brand-mark">G</span>
        <span class="admin-brand-text">
          <span class="admin-brand-name">我的博客</span>
          <span class="admin-brand-sub">ADMIN CONSOLE</span>
        </span>
      </RouterLink>

      <nav class="admin-nav">
        <RouterLink class="admin-nav-link" to="/admin/articles">
          <svg class="admin-nav-icon" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M6 3h9l3 3v15H6z" />
            <path d="M9 9h6M9 13h6M9 17h4" />
          </svg>
          文章管理
        </RouterLink>
        <RouterLink class="admin-nav-link" to="/admin/categories">
          <svg class="admin-nav-icon" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M4 6h16M4 12h16M4 18h10" />
            <circle cx="18.5" cy="18" r="1.6" />
          </svg>
          分类管理
        </RouterLink>
        <RouterLink class="admin-nav-link" to="/admin/tags">
          <svg class="admin-nav-icon" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M4 5.5V11l9 9 7-7-9-9H5.5A1.5 1.5 0 0 0 4 5.5z" />
            <circle cx="8.5" cy="9" r="1.2" />
          </svg>
          标签管理
        </RouterLink>
      </nav>

      <div class="admin-sidebar-foot">
        <div class="admin-user">
          <span class="user-avatar">{{ userInitial }}</span>
          <span class="admin-user-info">
            <span class="admin-user-name">{{ user?.username || "未登录" }}</span>
            <span class="admin-user-role">
              {{ user?.role === 1 ? "管理员" : "读者" }}
            </span>
          </span>
        </div>
        <div class="admin-foot-actions">
          <RouterLink class="admin-foot-btn" to="/">查看前台</RouterLink>
          <button class="admin-foot-btn" type="button" @click="logout">
            退出登录
          </button>
        </div>
      </div>
    </aside>

    <div class="admin-main">
      <header class="admin-topbar">
        <div>
          <h1 class="admin-page-title">{{ pageTitle }}</h1>
          <p class="admin-page-sub">博客后台 · 内容与站点管理</p>
        </div>
        <span class="admin-topbar-user">{{ user?.username }}</span>
      </header>

      <div class="admin-content">
        <RouterView />
      </div>
    </div>
  </div>
</template>
