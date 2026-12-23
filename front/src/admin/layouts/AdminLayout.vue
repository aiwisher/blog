<script setup>
import { computed, h, onMounted, ref, watch, watchEffect } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  NAvatar,
  NDropdown,
  NIcon,
  NLayout,
  NLayoutContent,
  NLayoutHeader,
  NLayoutSider,
  NMenu,
  useDialog,
} from "naive-ui";
import {
  ChatbubbleEllipsesOutline,
  ChatbubblesOutline,
  CloseOutline,
  DocumentTextOutline,
  FolderOpenOutline,
  PersonCircleOutline,
  PricetagsOutline,
  SettingsOutline,
} from "@vicons/ionicons5";
import { clearAuth, getUser } from "../utils/auth";
import { loadSiteConfig, siteConfig } from "../utils/siteConfig";
import { logout as requestLogout } from "../api/auth";
import { fetchProfile } from "../api/profile";
import { profileStore } from "../utils/profileStore";
import { isTabDirty, removeTab, tabsStore } from "../utils/tabsStore";

const FRONT_URL = (import.meta.env.VITE_FRONT_URL || "").replace(/\/+$/, "");

function renderIcon(icon) {
  return () => h(NIcon, null, { default: () => h(icon) });
}

const menuOptions = [
  { label: "文章管理", key: "articles", icon: renderIcon(DocumentTextOutline) },
  {
    label: "评论管理",
    key: "comments",
    icon: renderIcon(ChatbubbleEllipsesOutline),
  },
  {
    label: "聊天室管理",
    key: "chat",
    icon: renderIcon(ChatbubblesOutline),
  },
  { label: "分类管理", key: "categories", icon: renderIcon(FolderOpenOutline) },
  { label: "标签管理", key: "tags", icon: renderIcon(PricetagsOutline) },
  { label: "配置管理", key: "configs", icon: renderIcon(SettingsOutline) },
  { label: "个人资料", key: "profile", icon: renderIcon(PersonCircleOutline) },
];

const route = useRoute();
const router = useRouter();
const dialog = useDialog();
const user = getUser();
const displayNickname = computed(
  () => profileStore.nickname || user?.nickname || ""
);
const userInitial = computed(() =>
  (displayNickname.value || "A").slice(0, 1).toUpperCase()
);
const avatar = computed(() => profileStore.avatar);
const collapsed = ref(false);

async function loadAvatar() {
  try {
    const profile = await fetchProfile();
    profileStore.avatar = profile?.avatar || "";
    profileStore.nickname = profile?.nickname || "";
  } catch {
    // 获取失败时保留当前头像
  }
}

onMounted(() => {
  loadAvatar();
  loadSiteConfig();
});
watch(() => route.fullPath, loadAvatar);

const activeKey = computed(() => {
  const name = typeof route.name === "string" ? route.name : "";
  if (name.startsWith("article")) {
    return "articles";
  }
  if (name.startsWith("profile")) {
    return "profile";
  }
  return name || "articles";
});

function onMenuSelect(key) {
  router.push({ name: key });
}

function activateTab(tab) {
  if (tab.key !== route.fullPath) {
    router.push(tab.key);
  }
}

async function performCloseTab(tab) {
  const index = tabsStore.tabs.findIndex((item) => item.key === tab.key);
  if (index === -1) {
    return;
  }
  if (tab.key !== route.fullPath) {
    removeTab(tab.key);
    return;
  }
  const nextTab = tabsStore.tabs[index + 1] || tabsStore.tabs[index - 1];
  await router.push(nextTab ? nextTab.key : "/admin/articles");
  removeTab(tab.key);
}

function closeTab(tab) {
  if (!isTabDirty(tab.key)) {
    performCloseTab(tab);
    return;
  }
  dialog.warning({
    title: "未保存的更改",
    content: "当前页签有尚未保存的内容，关闭后修改将丢失，确定关闭吗？",
    positiveText: "仍然关闭",
    negativeText: "继续编辑",
    maskClosable: false,
    onPositiveClick: () => {
      performCloseTab(tab);
    },
  });
}

const userOptions = [
  { label: "查看前台", key: "front" },
  { type: "divider", key: "divider" },
  { label: "退出登录", key: "logout" },
];

async function onUserAction(key) {
  if (key === "front") {
    window.open(FRONT_URL || "/", "_blank", "noopener");
  } else if (key === "logout") {
    try {
      // 先让服务端递增 token_version 使当前令牌失效，失败（如已过期）也不阻塞本地退出。
      await requestLogout();
    } catch {
      // 忽略退出接口异常
    }
    clearAuth();
    window.location.href = FRONT_URL ? `${FRONT_URL}/` : "/";
  }
}

watchEffect(() => {
  document.title = `${route.meta.title || "后台管理"} - ${siteConfig.title} 后台`;
});
</script>

<template>
  <n-layout has-sider class="admin-shell">
    <n-layout-sider
      v-model:collapsed="collapsed"
      inverted
      bordered
      collapse-mode="width"
      :collapsed-width="64"
      :width="220"
      show-trigger
      :native-scrollbar="false"
    >
      <div v-if="!collapsed" class="sider-brand">{{ siteConfig.title }} · 后台</div>
      <n-menu
        inverted
        :value="activeKey"
        :options="menuOptions"
        :collapsed="collapsed"
        :collapsed-width="64"
        :collapsed-icon-size="20"
        @update:value="onMenuSelect"
      />
    </n-layout-sider>

    <n-layout>
      <n-layout-header bordered class="admin-header">
        <span class="admin-header-title">
          {{ route.meta.title || "后台管理" }}
        </span>
        <n-dropdown
          :options="userOptions"
          trigger="click"
          @select="onUserAction"
        >
          <div class="admin-header-user">
            <n-avatar v-if="avatar" round size="small" :src="avatar" />
            <n-avatar v-else round size="small">{{ userInitial }}</n-avatar>
            <span>{{ displayNickname }}</span>
          </div>
        </n-dropdown>
      </n-layout-header>

      <div class="admin-tabs">
        <div
          v-for="tab in tabsStore.tabs"
          :key="tab.key"
          class="admin-tab"
          :class="{ active: tab.key === route.fullPath }"
          @click="activateTab(tab)"
        >
          <span>{{ tab.title }}</span>
          <span
            v-if="!tab.affix"
            class="admin-tab-close"
            title="关闭"
            @click.stop="closeTab(tab)"
          >
            <n-icon size="13"><CloseOutline /></n-icon>
          </span>
        </div>
      </div>

      <n-layout-content class="admin-content" :native-scrollbar="false">
        <component
          :is="tab.component"
          v-for="tab in tabsStore.tabs"
          :key="`${tab.key}:${tab.version}`"
          v-show="tab.key === route.fullPath"
        />
      </n-layout-content>
    </n-layout>
  </n-layout>
</template>
