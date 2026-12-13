<script setup>
import { onMounted, ref, watch } from "vue";
import { RouterLink } from "vue-router";
import { fetchArticleDetail } from "../api/blog";

const props = defineProps({
  id: { type: String, required: true },
});

const article = ref(null);
const loading = ref(false);
const error = ref("");

const dateFmt = new Intl.DateTimeFormat("zh-CN", {
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

function formatDate(value) {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "" : dateFmt.format(date);
}

async function loadDetail() {
  loading.value = true;
  error.value = "";
  article.value = null;
  try {
    const data = await fetchArticleDetail(props.id);
    article.value = data.Article;
    document.title = `${data.Article.title} - 我的博客`;
  } catch (err) {
    error.value = `${err.message}。请确认服务端已在 127.0.0.1:8008 启动。`;
  } finally {
    loading.value = false;
  }
}

onMounted(loadDetail);
watch(() => props.id, loadDetail);
</script>

<template>
  <main class="container detail-main">
    <RouterLink class="back-link" to="/">返回首页</RouterLink>

    <div v-if="error" class="error-box">
      <p>{{ error }}</p>
      <button class="btn" type="button" @click="loadDetail">重新加载</button>
    </div>

    <p v-else-if="loading" class="empty">加载中…</p>

    <article v-else-if="article" class="detail-card">
      <h1 class="detail-title">{{ article.title }}</h1>
      <div class="article-meta detail-meta">
        <span>作者：{{ article.author }}</span>
        <span>{{ formatDate(article.created_at) }}</span>
        <span>阅读 {{ article.view_count }}</span>
      </div>
      <div class="rich-content" v-html="article.content"></div>
    </article>
  </main>
</template>
