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
        <span class="meta-item">
          <svg class="meta-icon" viewBox="0 0 24 24" aria-hidden="true">
            <circle cx="12" cy="8" r="3.4" />
            <path d="M4.8 19.6c1.1-3.1 3.8-4.8 7.2-4.8s6.1 1.7 7.2 4.8" />
          </svg>
          {{ article.author }}
        </span>
        <span class="meta-item">
          <svg class="meta-icon" viewBox="0 0 24 24" aria-hidden="true">
            <rect x="3.5" y="5" width="17" height="15.5" rx="2.5" />
            <path d="M8 3v4M16 3v4M3.5 10.5h17" />
          </svg>
          {{ formatDate(article.created_at) }}
        </span>
        <span class="meta-item">
          <svg class="meta-icon" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M2.8 12S6.2 5.8 12 5.8 21.2 12 21.2 12 17.8 18.2 12 18.2 2.8 12 2.8 12Z" />
            <circle cx="12" cy="12" r="2.8" />
          </svg>
          {{ article.view_count }} 次阅读
        </span>
      </div>
      <div class="rich-content" v-html="article.content"></div>
    </article>
  </main>
</template>
