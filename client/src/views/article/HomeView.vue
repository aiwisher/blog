<script setup>
import { computed, inject, onMounted, ref, watch, watchEffect } from "vue";
import { useRoute, useRouter } from "vue-router";
import ArticleCard from "../../components/ArticleCard.vue";
import PixelIcon from "../../components/PixelIcon.vue";
import PixelMascot from "../../components/PixelMascot.vue";
import { fetchArticles, fetchPinnedArticles } from "../../api/article";
import { pageTitle, siteConfig } from "../../utils/siteConfig";

const PAGE_SIZE = 10;

const route = useRoute();
const router = useRouter();
const site = inject("site", { categories: [], tags: [] });
const account = inject("account", { profile: null });

const articles = ref([]);
const mascotSleeping = ref(false);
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
    listError.value = err.message || "文章加载失败，请稍后重试";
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

watchEffect(() => {
  document.title = pageTitle();
});

onMounted(() => {
  loadArticles(1);
  loadPinnedArticles();
});
</script>

<template>
  <main class="container home-main">
    <section class="pixel-hero" aria-label="像素小屋欢迎区">
      <div class="hero-copy">
        <h1 class="hero-title">
          <span>{{ siteConfig.title }}</span>
          <PixelIcon class="hero-sparkle" name="sparkle" :size="30" />
        </h1>
        <p class="hero-tagline">{{ siteConfig.subtitle }}</p>
        <p class="hero-desc">
          这里收集代码、踩坑记录和一些中二幻想。把热可可放在桌边，在像素小屋里慢慢逛，顺便逗一逗 AI 蛐蛐。
        </p>
        <div class="hero-actions">
          <a class="btn btn-primary hero-btn" href="#article-list">开始阅读</a>
          <RouterLink class="btn hero-btn" :to="{ name: 'arena' }">赛博斗蛐蛐</RouterLink>
          <RouterLink class="btn hero-btn" :to="{ name: 'chat' }">聊天室</RouterLink>
        </div>
        <div class="hero-stats" aria-label="站点数据">
          <span class="hero-stat"><strong>{{ profileStats.articles }}</strong> 篇文章</span>
          <span class="hero-stat"><strong>{{ profileStats.tags }}</strong> 个标签</span>
          <span class="hero-stat hero-stat-live"><i></i> 今日营业中</span>
        </div>
      </div>

      <div class="hero-scene">
        <div class="scene-window">
          <div class="scene-hud">
            <span class="scene-hud-status"><i></i> PLAYER ONLINE</span>
            <span>SAKURA ROOM · 01</span>
          </div>
          <div class="scene-sky">
            <span class="scene-sun" aria-hidden="true"></span>
            <span class="scene-cloud scene-cloud-a" aria-hidden="true"></span>
            <span class="scene-cloud scene-cloud-b" aria-hidden="true"></span>
            <span class="scene-stars" aria-hidden="true"><i></i><i></i><i></i><i></i></span>
            <span class="pixel-meteor pm-1" aria-hidden="true"></span>
            <span class="pixel-meteor pm-2" aria-hidden="true"></span>
            <span class="pixel-meteor pm-3" aria-hidden="true"></span>
            <span class="pixel-cross pc-1" aria-hidden="true"></span>
            <span class="pixel-cross pc-2" aria-hidden="true"></span>
            <span class="pixel-cross pc-3" aria-hidden="true"></span>
            <span class="pixel-cross pc-4" aria-hidden="true"></span>
            <span class="pixel-dust pd-1" aria-hidden="true"></span>
            <span class="pixel-dust pd-2" aria-hidden="true"></span>
            <span class="pixel-dust pd-3" aria-hidden="true"></span>
            <span class="pixel-dust pd-4" aria-hidden="true"></span>
            <span class="scene-blossom sb-1" aria-hidden="true"></span>
            <span class="scene-blossom sb-2" aria-hidden="true"></span>
            <span class="scene-blossom sb-3" aria-hidden="true"></span>
            <div class="scene-mascot">
              <PixelMascot :size="164" @sleep-change="mascotSleeping = $event" />
            </div>
            <div class="scene-bubble">
              <template v-if="mascotSleeping">
                呼噜呼噜…恶魔叮睡着啦！<br />摸摸头叫醒它吧。
              </template>
              <template v-else>
                恶魔叮来守店啦！<br />今天也要元气满满地写代码呀！
              </template>
            </div>
            <div class="scene-ground" aria-hidden="true"></div>
          </div>
        </div>
      </div>
    </section>

    <div id="article-list" class="layout">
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
        <h2 class="profile-name">{{ account.profile?.nickname || siteConfig.title }}</h2>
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
              <div
                v-for="(item, index) in account.profile.social_accounts"
                :key="index"
                class="profile-card-social"
              >
                <span class="profile-card-social-name">{{ item.name }}</span>
                <span class="profile-card-social-url">{{ item.url }}</span>
              </div>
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
    </div>
  </main>
</template>

<style scoped>
.home-main {
  padding-top: 26px;
}

.pixel-hero {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1.02fr) minmax(0, 0.98fr);
  gap: 28px;
  align-items: center;
  padding: 34px 34px 32px;
  border: 2px solid var(--pixel-line);
  border-radius: 10px;
  background:
    linear-gradient(135deg, rgba(255, 255, 255, 0.85), rgba(255, 236, 246, 0.9)),
    var(--card-bg);
  box-shadow: 8px 8px 0 var(--pixel-ink);
  overflow: hidden;
}

[data-theme="dark"] .pixel-hero {
  background:
    linear-gradient(135deg, rgba(38, 28, 52, 0.92), rgba(26, 20, 34, 0.95)),
    var(--card-bg);
}

.pixel-hero::before,
.pixel-hero::after {
  content: "";
  position: absolute;
  width: 12px;
  height: 12px;
  background: var(--accent-2);
  pointer-events: none;
}

.pixel-hero::before {
  top: 10px;
  left: 10px;
  box-shadow: 14px 0 var(--accent-2), 0 14px var(--accent-2);
}

.pixel-hero::after {
  right: 10px;
  bottom: 10px;
  box-shadow: -14px 0 var(--accent-2), 0 -14px var(--accent-2);
}

.hero-copy {
  position: relative;
  z-index: 1;
}

.hero-title {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 0 0 8px;
  color: var(--text);
  font-family: var(--font-display);
  font-size: clamp(38px, 5vw, 56px);
  line-height: 1.15;
}

.hero-sparkle {
  color: var(--star);
  filter: drop-shadow(2px 2px 0 var(--pixel-ink));
  animation: twinkle 2.8s steps(2) infinite;
}

.hero-tagline {
  margin: 0 0 12px;
  color: var(--accent-strong);
  font-family: var(--font-display);
  font-size: clamp(18px, 2vw, 23px);
}

.hero-desc {
  max-width: 48ch;
  margin: 0 0 20px;
  color: var(--text-secondary);
  font-size: 14.5px;
  line-height: 1.85;
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 20px;
}

.hero-btn {
  text-decoration: none;
  padding: 9px 18px;
}

.hero-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.hero-stat {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 10px;
  border: 1px solid var(--border-strong);
  border-radius: 4px;
  background: var(--card-bg);
  color: var(--text-secondary);
  font-size: 12px;
}

.hero-stat strong {
  color: var(--accent-strong);
  font-family: var(--font-display);
  font-size: 15px;
}

.hero-stat-live i {
  width: 6px;
  height: 6px;
  background: var(--accent);
  box-shadow: 2px 0 0 var(--accent-2);
  animation: twinkle 1.6s steps(2) infinite;
}

.hero-scene {
  position: relative;
  z-index: 1;
  display: flex;
  justify-content: center;
}

.scene-window {
  width: 100%;
  max-width: 460px;
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  background: var(--card-bg);
  box-shadow: 6px 6px 0 var(--pixel-ink);
  overflow: hidden;
}

.scene-hud {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 7px 12px;
  border-bottom: 2px solid var(--pixel-line);
  background: var(--accent);
  color: #fff;
  font-family: var(--font-pixel);
  font-size: 7px;
  letter-spacing: 0.04em;
}

.scene-hud-status {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.scene-hud-status i {
  width: 6px;
  height: 6px;
  background: #fff;
  animation: twinkle 1.4s steps(2) infinite;
}

.scene-sky {
  position: relative;
  height: 270px;
  background:
    linear-gradient(180deg, #ffd6ea 0%, #ffeaf4 58%, #fff7fb 100%);
  overflow: hidden;
}

[data-theme="dark"] .scene-sky {
  background: linear-gradient(180deg, #2a1838 0%, #3d2147 48%, #24172f 100%);
}

.scene-sun {
  position: absolute;
  top: 26px;
  right: 34px;
  width: 34px;
  height: 34px;
  background: var(--star);
  box-shadow:
    0 -6px 0 -2px var(--star),
    0 6px 0 -2px var(--star),
    -6px 0 0 -2px var(--star),
    6px 0 0 -2px var(--star),
    4px 4px 0 rgba(38, 24, 41, 0.16);
}

[data-theme="dark"] .scene-sun {
  background: #fff0c2;
  box-shadow:
    0 -6px 0 -2px #fff0c2,
    0 6px 0 -2px #fff0c2,
    -6px 0 0 -2px #fff0c2,
    6px 0 0 -2px #fff0c2,
    0 0 18px rgba(255, 240, 194, 0.55);
}

.scene-cloud {
  position: absolute;
  height: 12px;
  background: #fff;
  opacity: 0.9;
  box-shadow:
    12px -8px 0 0 #fff,
    24px -4px 0 0 #fff,
    36px 0 0 0 #fff,
    12px 4px 0 0 #fff,
    24px 4px 0 0 #fff;
}

[data-theme="dark"] .scene-cloud {
  background: #4a3060;
  opacity: 0.65;
  box-shadow:
    12px -8px 0 0 #4a3060,
    24px -4px 0 0 #4a3060,
    36px 0 0 0 #4a3060,
    12px 4px 0 0 #4a3060,
    24px 4px 0 0 #4a3060;
}

.scene-cloud-a {
  top: 34px;
  left: 34px;
}

.scene-cloud-b {
  top: 66px;
  left: 150px;
  transform: scale(0.7);
  opacity: 0.75;
}

.scene-stars {
  position: absolute;
  inset: 0;
}

.scene-stars i {
  position: absolute;
  width: 4px;
  height: 4px;
  background: var(--star);
  animation: twinkle 2.6s steps(2) infinite;
}

.scene-stars i:nth-child(1) { top: 18px; left: 120px; }
.scene-stars i:nth-child(2) { top: 46px; left: 210px; animation-delay: 0.6s; }
.scene-stars i:nth-child(3) { top: 92px; left: 46px; animation-delay: 1.2s; width: 3px; height: 3px; }
.scene-stars i:nth-child(4) { top: 110px; right: 84px; animation-delay: 0.3s; width: 3px; height: 3px; }

.scene-blossom {
  position: absolute;
  width: 8px;
  height: 8px;
  background: var(--accent);
  clip-path: polygon(50% 0, 62% 36%, 100% 36%, 70% 58%, 82% 100%, 50% 76%, 18% 100%, 30% 58%, 0 36%, 38% 36%);
  animation: twinkle 3s steps(2) infinite;
}

.sb-1 { top: 20px; left: 34px; }
.sb-2 { top: 42px; left: 66px; animation-delay: 0.8s; transform: scale(0.85); }
.sb-3 { top: 12px; left: 88px; animation-delay: 1.5s; transform: scale(1.1); }

.scene-mascot {
  position: absolute;
  left: 33%;
  bottom: 18px;
  transform: translateX(-50%);
  z-index: 2;
}

.scene-bubble {
  position: absolute;
  right: 10px;
  top: 82px;
  z-index: 3;
  max-width: 142px;
  padding: 8px 10px;
  border: 2px solid var(--pixel-line);
  border-radius: 6px;
  background: var(--card-bg);
  color: var(--text);
  font-size: 11px;
  line-height: 1.65;
  box-shadow: 3px 3px 0 var(--pixel-ink);
}

.scene-bubble::before {
  content: "";
  position: absolute;
  left: -8px;
  bottom: 12px;
  width: 8px;
  height: 8px;
  background: var(--card-bg);
  border-left: 2px solid var(--pixel-line);
  border-bottom: 2px solid var(--pixel-line);
}

.scene-ground {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 34px;
  background: var(--accent-soft);
  border-top: 2px solid var(--pixel-line);
}

[data-theme="dark"] .scene-ground {
  background: #24172f;
}

#article-list {
  scroll-margin-top: 92px;
}

@keyframes twinkle {
  50% {
    opacity: 0.35;
  }
}

@media (max-width: 980px) {
  .pixel-hero {
    grid-template-columns: 1fr;
    padding: 26px 22px 24px;
  }

  .hero-scene {
    margin-top: 4px;
  }

  .scene-window {
    max-width: 430px;
  }
}

@media (max-width: 560px) {
  .pixel-hero {
    padding: 22px 16px 20px;
    box-shadow: 5px 5px 0 var(--pixel-ink);
  }

  .hero-actions .hero-btn {
    flex: 1 1 auto;
    text-align: center;
  }

  .scene-sky {
    height: 268px;
  }

  .scene-mascot {
    left: 31%;
    transform: translateX(-50%) scale(0.82);
    transform-origin: bottom center;
  }

  .scene-bubble {
    top: 12px;
    right: 8px;
    max-width: 176px;
    font-size: 10.5px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .hero-sparkle,
  .hero-stat-live i,
  .scene-hud-status i,
  .scene-stars i,
  .scene-blossom {
    animation: none;
  }
}
</style>
