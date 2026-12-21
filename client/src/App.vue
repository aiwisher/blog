<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, provide, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  fetchCategories,
  fetchMyProfile,
  fetchSiteProfile,
  fetchTags,
} from "./api/article";
import { logoutChat } from "./api/chat";
import { loadSiteConfig, siteConfig } from "./utils/siteConfig";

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
const myProfile = ref(null);
const headerNickname = computed(
  () => myProfile.value?.nickname || user.value?.nickname || ""
);
const userInitial = computed(() =>
  (headerNickname.value || "U").slice(0, 1).toUpperCase()
);
// 后台是独立应用，部署/开发地址不同，这里按需跳转。
const adminUrl = import.meta.env.VITE_ADMIN_URL || "http://localhost:5174";

// 站点管理员的公开个人资料，首页个人卡片使用。
const account = reactive({ profile: null });
provide("account", account);

async function loadAccount() {
  try {
    account.profile = await fetchSiteProfile();
  } catch {
    account.profile = null;
  }
}

// 当前登录用户自己的资料，顶栏头像和昵称使用，避免误显示成站点管理员的头像。
async function loadMyProfile() {
  if (!localStorage.getItem("token")) {
    myProfile.value = null;
    return;
  }
  try {
    myProfile.value = await fetchMyProfile();
  } catch {
    myProfile.value = null;
  }
}

// 登录/退出/令牌失效后同步头部展示的用户信息与个人资料。
function syncAuthState() {
  const next = readUser();
  const changed = (next?.nickname || "") !== (user.value?.nickname || "");
  user.value = next;
  loadMyProfile();
  if (changed) {
    loadAccount();
  }
}

watch(() => route.fullPath, syncAuthState);

async function logout() {
  // 通知聊天室递增 token_version 使旧令牌失效（失败不阻塞本地退出）。
  await logoutChat();
  localStorage.removeItem("token");
  localStorage.removeItem("user");
  // 清理聊天室保存在本地的屏蔽名单与一键防护开关，避免共用设备残留。
  localStorage.removeItem("chat_blocked_users");
  localStorage.removeItem("chat_shield");
  user.value = null;
  myProfile.value = null;
  account.profile = null;
  router.push("/");
}

// 分类、标签数据在顶栏下拉和首页个人卡片共用，这里加载一次后 provide 给子页面。
const site = reactive({ categories: [], tags: [] });
provide("site", site);

async function loadSiteData() {
  const [catResult, tagResult] = await Promise.allSettled([
    fetchCategories(),
    fetchTags(),
  ]);
  if (catResult.status === "fulfilled") {
    site.categories = catResult.value.List ?? [];
  }
  if (tagResult.status === "fulfilled") {
    site.tags = tagResult.value.List ?? [];
  }
}

const categoryTree = computed(() => {
  const nodes = new Map();
  const roots = [];
  for (const item of site.categories) {
    nodes.set(item.id, { ...item, children: [] });
  }
  for (const item of site.categories) {
    const node = nodes.get(item.id);
    const parent = nodes.get(item.parent_id);
    if (item.parent_id > 0 && parent) {
      parent.children.push(node);
    } else {
      roots.push(node);
    }
  }
  return roots;
});

// 把任意层级的分类树按深度展开成列表，下拉菜单按层级缩进展示。
const categoryMenuItems = computed(() => {
  const items = [];
  const walk = (nodes, depth) => {
    for (const node of nodes) {
      items.push({ id: node.id, name: node.name, depth });
      walk(node.children, depth + 1);
    }
  };
  walk(categoryTree.value, 0);
  return items;
});

const openMenu = ref("");

function toggleMenu(name) {
  openMenu.value = openMenu.value === name ? "" : name;
}

function closeMenus() {
  openMenu.value = "";
}

function goCategory(categoryId) {
  closeMenus();
  router.push({
    name: "home",
    query: categoryId > 0 ? { categoryId } : {},
  });
}

function goTag(tagId) {
  closeMenus();
  router.push({ name: "home", query: { tagId } });
}

const keyword = ref("");

watch(
  () => route.query.keyword,
  (value) => {
    keyword.value = typeof value === "string" ? value : "";
  },
  { immediate: true }
);

function submitSearch() {
  closeMenus();
  const value = keyword.value.trim();
  router.push({ name: "home", query: value ? { keyword: value } : {} });
}

function onDocumentClick(event) {
  if (!event.target.closest(".nav-dropdown")) {
    closeMenus();
  }
}

onMounted(() => {
  loadSiteConfig();
  loadSiteData();
  loadAccount();
  loadMyProfile();
  window.addEventListener("my-profile-updated", loadMyProfile);
  window.addEventListener("auth-changed", syncAuthState);
  document.addEventListener("click", onDocumentClick);
});

onBeforeUnmount(() => {
  window.removeEventListener("my-profile-updated", loadMyProfile);
  window.removeEventListener("auth-changed", syncAuthState);
  document.removeEventListener("click", onDocumentClick);
});
</script>

<template>
  <header class="site-header">
    <div class="container header-inner">
      <RouterLink class="brand" to="/">
        <span class="brand-mark">G</span>
        <span class="brand-name">{{ siteConfig.title }}</span>
      </RouterLink>

      <form class="header-search" role="search" @submit.prevent="submitSearch">
        <button class="search-btn" type="submit" aria-label="搜索">
          <svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true">
            <circle cx="11" cy="11" r="6.5" />
            <path d="m16 16 4.2 4.2" />
          </svg>
        </button>
        <input
          v-model="keyword"
          type="search"
          placeholder="搜索文章…"
          aria-label="搜索文章"
        />
      </form>

      <nav class="header-nav">
        <RouterLink class="nav-link" to="/" aria-label="首页">
          <svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M3 10.5 12 3l9 7.5" />
            <path d="M5.5 9.5V21h13V9.5" />
            <path d="M9.5 21v-6h5v6" />
          </svg>
          <span class="nav-text">首页</span>
        </RouterLink>

        <div class="nav-dropdown">
          <button
            class="nav-link nav-btn"
            type="button"
            :class="{ 'is-open': openMenu === 'category' }"
            @click="toggleMenu('category')"
          >
            <svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true">
              <rect x="3.5" y="3.5" width="7" height="7" rx="1.5" />
              <rect x="13.5" y="3.5" width="7" height="7" rx="1.5" />
              <rect x="3.5" y="13.5" width="7" height="7" rx="1.5" />
              <rect x="13.5" y="13.5" width="7" height="7" rx="1.5" />
            </svg>
            <span class="nav-text">分类</span>
            <svg class="caret-icon" viewBox="0 0 24 24" aria-hidden="true">
              <path d="m6 9 6 6 6-6" />
            </svg>
          </button>
          <div v-if="openMenu === 'category'" class="dropdown-panel dropdown-category">
            <button type="button" class="dropdown-item" @click="goCategory(0)">
              全部分类
            </button>
            <button
              v-for="item in categoryMenuItems"
              :key="item.id"
              type="button"
              class="dropdown-item"
              :class="{ 'is-root': item.depth === 0 }"
              :style="{ paddingLeft: `${10 + item.depth * 16}px` }"
              @click="goCategory(item.id)"
            >
              {{ item.name }}
            </button>
            <p v-if="site.categories.length === 0" class="dropdown-empty">暂无分类</p>
          </div>
        </div>

        <div class="nav-dropdown">
          <button
            class="nav-link nav-btn"
            type="button"
            :class="{ 'is-open': openMenu === 'tag' }"
            @click="toggleMenu('tag')"
          >
            <svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true">
              <path d="M3.5 11.2V4.5a1 1 0 0 1 1-1h6.7a1 1 0 0 1 .7.3l8.1 8.1a1 1 0 0 1 0 1.4l-6.7 6.7a1 1 0 0 1-1.4 0l-8.1-8.1a1 1 0 0 1-.3-.7Z" />
              <circle cx="7.8" cy="7.8" r="1.2" />
            </svg>
            <span class="nav-text">标签</span>
          </button>
          <div v-if="openMenu === 'tag'" class="dropdown-panel dropdown-tags">
            <button
              v-for="tag in site.tags"
              :key="tag.id"
              type="button"
              class="dropdown-tag"
              @click="goTag(tag.id)"
            >
              {{ tag.name }}
            </button>
            <p v-if="site.tags.length === 0" class="dropdown-empty">暂无标签</p>
          </div>
        </div>

        <RouterLink class="nav-link" to="/ranking" aria-label="排行榜">
          <svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true">
            <path d="M4 20h16" />
            <rect x="5" y="11" width="3.6" height="6" rx="1" />
            <rect x="10.2" y="7" width="3.6" height="10" rx="1" />
            <rect x="15.4" y="4" width="3.6" height="13" rx="1" />
          </svg>
          <span class="nav-text">排行榜</span>
        </RouterLink>

        <RouterLink class="nav-link" to="/chat" aria-label="聊天室">
          <svg class="nav-icon" viewBox="0 0 24 24" aria-hidden="true">
            <path
              d="M4 5.8A2.3 2.3 0 0 1 6.3 3.5h11.4A2.3 2.3 0 0 1 20 5.8v7.9a2.3 2.3 0 0 1-2.3 2.3H10l-4.6 4.1v-4.1h-.1A1.3 1.3 0 0 1 4 14.7Z"
            />
            <path d="M8.5 9.2h7M8.5 12.2h4.5" />
          </svg>
          <span class="nav-text">聊天室</span>
        </RouterLink>
      </nav>

      <div class="header-user">
        <template v-if="user">
          <a
            v-if="user.role === 1"
            class="header-admin"
            :href="adminUrl"
            target="_blank"
            rel="noopener"
          >
            后台管理
          </a>
          <RouterLink
            class="header-user-link"
            :to="{ name: 'settings' }"
            aria-label="账号设置"
            title="账号设置"
          >
            <img
              v-if="myProfile?.avatar"
              class="user-avatar-img"
              :src="myProfile.avatar"
              alt="头像"
            />
            <span v-else class="user-avatar">{{ userInitial }}</span>
            <span class="header-nickname">{{ headerNickname }}</span>
          </RouterLink>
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

  <footer class="site-footer">
    <div class="container footer-inner">
      <span>© 2026 {{ siteConfig.title }} · {{ siteConfig.subtitle }}</span>
      <nav class="footer-links" aria-label="协议与规则">
        <RouterLink to="/legal/user-agreement">用户协议</RouterLink>
        <RouterLink to="/legal/privacy-policy">隐私政策</RouterLink>
        <RouterLink to="/legal/community-convention">社区公约</RouterLink>
        <RouterLink to="/legal/minor-protection">未成年人保护</RouterLink>
      </nav>
      <span class="footer-dim">
        举报与投诉：{{ siteConfig.report_email || "report@example.com" }} · Vue · Gin · GORM
      </span>
    </div>
  </footer>
</template>
