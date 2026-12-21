<script setup>
import { onMounted, ref, watchEffect } from "vue";
import { RouterLink } from "vue-router";
import { fetchRankings } from "../../api/article";
import { pageTitle } from "../../utils/siteConfig";

const list = ref([]);
const loading = ref(false);
const error = ref("");

const viewFmt = new Intl.NumberFormat("zh-CN");

async function loadRankings() {
  loading.value = true;
  error.value = "";
  try {
    const data = await fetchRankings();
    list.value = data.List ?? [];
  } catch (err) {
    error.value = err.message || "排行榜加载失败，请稍后重试";
    list.value = [];
  } finally {
    loading.value = false;
  }
}

watchEffect(() => {
  document.title = pageTitle("浏览量排行榜");
});

onMounted(() => {
  loadRankings();
});
</script>

<template>
  <main class="container ranking-main">
    <div class="ranking-header">
      <div>
        <h2 class="ranking-title">
          <svg class="title-icon" viewBox="0 0 24 24" aria-hidden="true">
            <circle cx="12" cy="9" r="5" />
            <path d="m8.6 13.4-1.6 7.6 5-2.6 5 2.6-1.6-7.6" />
          </svg>
          浏览量排行榜
        </h2>
        <p class="ranking-sub">按阅读次数统计的前十篇文章</p>
      </div>
      <RouterLink class="back-link" to="/">← 返回首页</RouterLink>
    </div>

    <div v-if="error" class="error-box">
      <p>{{ error }}</p>
      <button class="btn" type="button" @click="loadRankings">重新加载</button>
    </div>

    <p v-else-if="loading" class="empty">加载中…</p>
    <p v-else-if="list.length === 0" class="empty">暂无排行数据</p>

    <ol v-else class="ranking-list">
      <li
        v-for="item in list"
        :key="item.rank"
        class="ranking-item"
        :class="{ 'is-top': item.rank <= 3 }"
      >
        <span class="ranking-no" :class="`no-${item.rank}`">
          {{ item.rank }}
        </span>
        <RouterLink
          class="ranking-name"
          :title="item.title"
          :to="{ name: 'article', params: { id: item.id } }"
        >
          {{ item.title }}
        </RouterLink>
        <span class="ranking-views">{{ viewFmt.format(item.view_count) }} 次阅读</span>
      </li>
    </ol>
  </main>
</template>
