<script setup>
import { computed, inject, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import ArticleCard from "../../components/ArticleCard.vue";
import { fetchArticles, fetchPinnedArticles } from "../../api/article";

const PAGE_SIZE = 10;

const route = useRoute();
const router = useRouter();
const site = inject("site", { categories: [], tags: [] });
const account = inject("account", { profile: null });

const articles = ref([]);
const total = ref(0);
const page = ref(1);
const loading = ref(false);
const listError = ref("");
const pinnedArticles = ref([]);
const pinnedLoading = ref(false);
const pinnedError = ref("");

const dateFmt = new Intl.DateTimeFormat("zh-CN", {
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

function formatDate(value) {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "" : dateFmt.format(date);
}

const categoryId = computed(() => Number(route.query.categoryId) || 0);
const tagId = computed(() => Number(route.query.tagId) || 0);
const keyword = computed(() =>
  typeof route.query.keyword === "string" ? route.query.keyword.trim() : ""
);

const activeCategory = computed(() =>
  site.categories.find((item) => item.id === categoryId.value)
);
const activeTag = computed(() =>
  site.tags.find((item) => item.id === tagId.value)
);
const hasFilter = computed(
  () => categoryId.value > 0 || tagId.value > 0 || keyword.value !== ""
);

const avatarInitial = computed(() =>
  (account.profile?.nickname || "我").slice(0, 1).toUpperCase()
);

const githubUrl = computed(() => {
  const value = (account.profile?.github || "").trim();
  if (!value) {
    return "";
  }
  if (/^https?:\/\//i.test(value)) {
    return value;
  }
  return `https://github.com/${value.replace(/^@/, "")}`;
});

// 优先使用资料接口返回的站点统计，接口未返回时退回到当前列表数据。
const profileStats = computed(() => ({
  articles: account.profile?.stats?.article_count ?? total.value,
  tags: account.profile?.stats?.tag_count ?? site.tags.length,
}));

const totalPages = computed(() =>
  Math.max(1, Math.ceil(total.value / PAGE_SIZE))
);

const emptyText = computed(() => {
  if (keyword.value) {
    return "未找到相关文章";
  }
  if (tagId.value > 0) {
    return "该标签下暂无文章";
  }
  if (categoryId.value > 0) {
    return "该分类下暂无文章";
  }
  return "暂无文章";
});

async function loadArticles(targetPage) {
  page.value = targetPage;
  loading.value = true;
  listError.value = "";
  try {
    const data = await fetchArticles(
      targetPage,
      PAGE_SIZE,
      categoryId.value,
      tagId.value,
      keyword.value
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

async function loadPinnedArticles() {
  pinnedLoading.value = true;
  pinnedError.value = "";
  try {
    const data = await fetchPinnedArticles();
    pinnedArticles.value = data.List ?? [];
  } catch (err) {
    pinnedArticles.value = [];
    pinnedError.value = err.message || "置顶文章加载失败";
  } finally {
    pinnedLoading.value = false;
  }
}

function clearFilter(key) {
  const query = { ...route.query };
  delete query[key];
  router.push({ name: "home", query });
}

function goPage(target) {
  if (target < 1 || target > totalPages.value || target === page.value) {
    return;
  }
  loadArticles(target);
  window.scrollTo({ top: 0, behavior: "smooth" });
}

watch([categoryId, tagId, keyword], () => {
  loadArticles(1);
  window.scrollTo({ top: 0, behavior: "smooth" });
});

onMounted(() => {
  document.title = "我的博客 · 分享代码学习经验";
  loadArticles(1);
  loadPinnedArticles();
});
</script>

<template>
  <main class="container layout">
    <section class="content">
      <div v-if="hasFilter" class="filter-bar">
        <span class="filter-label">当前筛选：</span>
        <span v-if="keyword" class="filter-chip">
          搜索「{{ keyword }}」
          <button type="button" aria-label="清除搜索" @click="clearFilter('keyword')">×</button>
        </span>
        <span v-if="categoryId" class="filter-chip">
          分类：{{ activeCategory?.name || `#${categoryId}` }}
          <button type="button" aria-label="清除分类筛选" @click="clearFilter('categoryId')">×</button>
        </span>
        <span v-if="tagId" class="filter-chip">
          标签：{{ activeTag?.name || `#${tagId}` }}
          <button type="button" aria-label="清除标签筛选" @click="clearFilter('tagId')">×</button>
        </span>
        <RouterLink class="filter-clear" to="/">清除全部</RouterLink>
      </div>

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
          {{ emptyText }}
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
        <div class="profile-avatar-link" aria-label="个人信息">
          <img
            v-if="account.profile?.avatar"
            class="profile-avatar-img"
            :src="account.profile.avatar"
            alt="头像"
          />
          <div v-else class="profile-avatar" aria-hidden="true">
            {{ avatarInitial }}
          </div>
        </div>
        <h2 class="profile-name">{{ account.profile?.nickname || "我的博客" }}</h2>
        <p v-if="account.profile?.signature" class="profile-bio">
          {{ account.profile.signature }}
        </p>

        <div v-if="account.profile" class="profile-details">
          <p v-if="account.profile.address" class="profile-detail">
            <span>现居</span>{{ account.profile.address }}
          </p>
          <p v-if="account.profile.github" class="profile-detail">
            <span>GitHub</span>
            <a :href="githubUrl" target="_blank" rel="noopener">
              {{ account.profile.github }}
            </a>
          </p>
          <p v-if="account.profile.email" class="profile-detail">
            <span>邮箱</span>
            <a :href="`mailto:${account.profile.email}`">
              {{ account.profile.email }}
            </a>
          </p>
        </div>

        <div class="profile-stats">
          <div class="profile-stat">
            <strong>{{ profileStats.articles }}</strong>
            <span>文章</span>
          </div>
          <div class="profile-stat">
            <strong>{{ profileStats.tags }}</strong>
            <span>标签</span>
          </div>
        </div>

        <div v-if="account.profile" class="profile-sections">
          <section v-if="account.profile.work_experience" class="profile-block">
            <h3 class="profile-block-title">工作经历</h3>
            <p
              class="profile-block-text"
              :title="account.profile.work_experience"
            >
              {{ account.profile.work_experience }}
            </p>
          </section>

          <section v-if="account.profile.education" class="profile-block">
            <h3 class="profile-block-title">求学经历</h3>
            <p
              class="profile-block-text"
              :title="account.profile.education"
            >
              {{ account.profile.education }}
            </p>
          </section>

          <section
            v-if="account.profile.tech_fields?.length"
            class="profile-block"
          >
            <h3 class="profile-block-title">技术领域</h3>
            <div class="profile-card-tags">
              <span
                v-for="item in account.profile.tech_fields"
                :key="item"
                class="profile-card-tag"
              >
                {{ item }}
              </span>
            </div>
          </section>

          <section
            v-if="account.profile.hobbies?.length"
            class="profile-block"
          >
            <h3 class="profile-block-title">兴趣爱好</h3>
            <div class="profile-card-tags">
              <span
                v-for="item in account.profile.hobbies"
                :key="item"
                class="profile-card-tag"
              >
                {{ item }}
              </span>
            </div>
          </section>

          <section
            v-if="account.profile.social_accounts?.length"
            class="profile-block"
          >
            <h3 class="profile-block-title">社交账号</h3>
            <div class="profile-card-socials">
              <a
                v-for="(item, index) in account.profile.social_accounts"
                :key="index"
                class="profile-card-social"
                :href="item.url"
                target="_blank"
                rel="noopener"
              >
                <span class="profile-card-social-name">{{ item.name }}</span>
                <span class="profile-card-social-url">{{ item.url }}</span>
              </a>
            </div>
          </section>
        </div>
      </section>

      <section class="panel pinned-card">
        <h3 class="section-title">个人置顶</h3>
        <p v-if="pinnedError" class="profile-empty">
          {{ pinnedError }}
          <button class="pinned-retry" type="button" @click="loadPinnedArticles">
            重试
          </button>
        </p>
        <p v-else-if="pinnedLoading" class="profile-empty">加载中…</p>
        <ol v-else-if="pinnedArticles.length > 0" class="pinned-list">
          <li v-for="(item, index) in pinnedArticles" :key="item.id">
            <RouterLink
              class="pinned-item"
              :to="{ name: 'article', params: { id: item.id } }"
            >
              <span class="pinned-no" :class="{ 'is-top': index < 3 }">
                {{ index + 1 }}
              </span>
              <span class="pinned-body">
                <span class="pinned-title">{{ item.title }}</span>
                <span v-if="item.summary" class="pinned-summary">
                  {{ item.summary }}
                </span>
                <span class="pinned-meta">
                  <span v-if="item.category_name" class="pinned-meta-item">
                    {{ item.category_name }}
                  </span>
                  <span class="pinned-meta-item">
                    {{ formatDate(item.created_at) }}
                  </span>
                  <span class="pinned-meta-item">
                    {{ item.view_count }} 浏览
                  </span>
                </span>
                <span v-if="item.tags?.length" class="pinned-tags">
                  <span
                    v-for="tag in item.tags"
                    :key="tag.id"
                    class="pinned-tag"
                  >
                    #{{ tag.name }}
                  </span>
                </span>
              </span>
            </RouterLink>
          </li>
        </ol>
        <template v-else>
          <p class="profile-empty">还没有置顶文章。</p>
        </template>
      </section>
    </aside>
  </main>
</template>
