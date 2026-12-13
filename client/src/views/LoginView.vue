<script setup>
import { onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { login } from "../api/blog";

const router = useRouter();
const route = useRoute();

const username = ref("");
const password = ref("");
const submitting = ref(false);
const error = ref("");

async function onSubmit() {
  if (submitting.value) {
    return;
  }
  if (!username.value.trim() || !password.value) {
    error.value = "请输入用户名和密码";
    return;
  }

  submitting.value = true;
  error.value = "";
  try {
    const data = await login(username.value.trim(), password.value);
    // token 存 localStorage，请求时会由 api 层自动放进 Authorization 头。
    localStorage.setItem("token", data.token);
    localStorage.setItem(
      "user",
      JSON.stringify({ username: data.username, role: data.role })
    );
    const redirect = typeof route.query.redirect === "string" ? route.query.redirect : "/";
    router.push(redirect);
  } catch (err) {
    error.value = err.message;
  } finally {
    submitting.value = false;
  }
}

onMounted(() => {
  document.title = "登录 - 我的博客";
});
</script>

<template>
  <main class="container login-wrap">
    <form class="login-card" @submit.prevent="onSubmit">
      <div class="login-brand">
        <span class="brand-mark">G</span>
        <span class="brand-name">我的博客</span>
      </div>
      <h2>登录</h2>
      <p class="login-sub">分享代码学习经验，记录技术成长</p>

      <label class="field">
        <span>用户名</span>
        <input v-model="username" type="text" autocomplete="username" />
      </label>

      <label class="field">
        <span>密码</span>
        <input
          v-model="password"
          type="password"
          autocomplete="current-password"
        />
      </label>

      <p v-if="error" class="login-error">{{ error }}</p>

      <button class="btn login-btn" type="submit" :disabled="submitting">
        {{ submitting ? "登录中…" : "登录" }}
      </button>
    </form>
  </main>
</template>
