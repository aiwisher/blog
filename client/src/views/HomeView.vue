<script setup>
import { computed, onMounted, ref } from "vue";
import ArticleCard from "../components/ArticleCard.vue";
import CategoryList from "../components/CategoryList.vue";
import TagList from "../components/TagList.vue";
import { fetchArticles, fetchCategories, fetchTags } from "../api/blog";

const PAGE_SIZE = 10;

const articles = ref([]);
const total = ref(0);
const page = ref(1);
const loading = ref(false);
const listError = ref("");

const selectedCategoryId = ref(0);

const categories = ref([]);
const categoriesError = ref("");
const tags = ref([]);
const tagsError = ref("");

const totalPages = computed(() =>
  Math.max(1, Math.ceil(total.value / PAGE_SIZE))
);

async function loadArticles(targetPage) {
  page.value = targetPage;
  loading.value = true;
  listError.value = "";
  try {
    const data = await fetchArticles(
      targetPage,
      PAGE_SIZE,
      selectedCategoryId.value
    );
    articles.value = data.List ?? [];
    total.value = data.Total ?? 0;
  } catch (err) {
    listError.value = `${err.message}。请确认服务端已在 127.0.0.1:8008 启动。`;
    articles.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

async function loadSidebar() {
  const [tagResult, categoryResult] = await Promise.allSettled([
    fetchTags(),
    fetchCategories(),
  ]);

  if (tagResult.status === "fulfilled") {
    tags.value = tagResult.value.List ?? [];
    tagsError.value = "";
  } else {
    tagsError.value = "标签加载失败";
  }

  if (categoryResult.status === "fulfilled") {
    categories.value = categoryResult.value.List ?? [];
    categoriesError.value = "";
  } else {
    categoriesError.value = "分类加载失败";
  }
}

function selectCategory(categoryId) {
  if (categoryId === selectedCategoryId.value) {
    return;
  }
  selectedCategoryId.value = categoryId;
  loadArticles(1);
  window.scrollTo({ top: 0, behavior: "smooth" });
}

function goPage(target) {
  if (target < 1 || target > totalPages.value || target === page.value) {
    return;
  }
  loadArticles(target);
  window.scrollTo({ top: 0, behavior: "smooth" });
}

onMounted(() => {
  document.title = "我的博客 · 分享代码学习经验";
  loadArticles(1);
  loadSidebar();
});
</script>

<template>
  <section class="hero">
    <span class="hero-glyph hero-glyph-a" aria-hidden="true">{ }</span>
    <span class="hero-glyph hero-glyph-b" aria-hidden="true">&lt;/&gt;</span>
    <div class="container hero-inner">
      <p class="hero-eyebrow">KEEP LEARNING · KEEP SHARING</p>
      <h1 class="hero-title">分享代码学习经验</h1>
      <p class="hero-sub">
        记录 Go 后端开发中的实践与踩坑，把每一次进步写下来。
      </p>
      <div class="hero-chips">
        <span>Go</span>
        <span>Gin</span>
        <span>GORM</span>
        <span>Vue</span>
      </div>
    </div>
  </section>

  <main class="container layout">
    <section class="content">
      <div class="list-meta">
        <span v-if="total > 0">共 {{ total }} 篇文章</span>
        <span v-else-if="loading">加载中…</span>
        <span v-if="listError" class="status error">加载失败</span>
      </div>

      <div v-if="listError" class="error-box">
        <p>{{ listError }}</p>
        <button class="btn" type="button" @click="loadArticles(page)">
          重新加载
        </button>
      </div>

      <template v-else>
        <p v-if="loading" class="empty">加载中…</p>
        <p v-else-if="articles.length === 0" class="empty">
          {{ selectedCategoryId > 0 ? "该分类下暂无文章" : "暂无文章" }}
        </p>
        <div v-else class="article-list">
          <ArticleCard
            v-for="item in articles"
            :key="item.id"
            :item="item"
          />
        </div>

        <nav v-if="!loading && total > 0" class="pager">
          <button
            class="btn"
            type="button"
            :disabled="page <= 1"
            @click="goPage(page - 1)"
          >
            上一页
          </button>
          <span>第 {{ page }} / {{ totalPages }} 页</span>
          <button
            class="btn"
            type="button"
            :disabled="page >= totalPages"
            @click="goPage(page + 1)"
          >
            下一页
          </button>
        </nav>
      </template>
    </section>

    <aside class="sidebar">
      <section class="panel profile-card">
        <div class="profile-avatar">博</div>
        <h2 class="profile-name">我的博客</h2>
        <p class="profile-bio">分享代码学习经验，记录技术成长</p>
        <div class="profile-stats">
          <div class="profile-stat">
            <strong>{{ total }}</strong>
            <span>文章</span>
          </div>
          <div class="profile-stat">
            <strong>{{ categories.length }}</strong>
            <span>分类</span>
          </div>
          <div class="profile-stat">
            <strong>{{ tags.length }}</strong>
            <span>标签</span>
          </div>
        </div>
      </section>
      <CategoryList
        :items="categories"
        :error="categoriesError"
        :active-id="selectedCategoryId"
        @select="selectCategory"
      />
      <TagList :items="tags" :error="tagsError" />
    </aside>
  </main>
</template>
