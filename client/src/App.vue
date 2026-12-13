<script setup>
import { ref, watch } from "vue";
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
  <header class="site-header">
    <div class="container header-inner">
      <div>
        <RouterLink class="logo-link" to="/">
          <h1 class="logo">我的博客</h1>
        </RouterLink>
        <p class="tagline">记录 Go 后端学习之路</p>
      </div>

      <nav class="header-nav">
        <RouterLink class="nav-link" to="/">首页</RouterLink>
        <RouterLink class="nav-link" to="/ranking">排行榜</RouterLink>
      </nav>

      <div class="header-user">
        <template v-if="user">
          <span class="header-username">{{ user.username }}</span>
          <button class="header-logout" type="button" @click="logout">
            退出
          </button>
        </template>
        <RouterLink v-else class="header-login" to="/login">登录</RouterLink>
      </div>
    </div>
  </header>

  <RouterView />

  <footer class="site-footer">
    <div class="container">© 2026 我的博客 · Vue + Gin + GORM</div>
  </footer>
</template>
