<script setup>
import { computed, h, ref, watchEffect } from "vue";
import { RouterView, useRoute, useRouter } from "vue-router";
import {
  NAvatar,
  NDropdown,
  NIcon,
  NLayout,
  NLayoutContent,
  NLayoutHeader,
  NLayoutSider,
  NMenu,
} from "naive-ui";
import {
  ChatbubbleEllipsesOutline,
  DocumentTextOutline,
  FolderOpenOutline,
  PersonCircleOutline,
  PricetagsOutline,
} from "@vicons/ionicons5";
import { clearAuth, getUser } from "../utils/auth";

const FRONT_URL = import.meta.env.VITE_FRONT_URL || "http://localhost:5173";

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
  { label: "分类管理", key: "categories", icon: renderIcon(FolderOpenOutline) },
  { label: "标签管理", key: "tags", icon: renderIcon(PricetagsOutline) },
  { label: "个人资料", key: "profile", icon: renderIcon(PersonCircleOutline) },
];

const route = useRoute();
const router = useRouter();
const user = getUser();
const userInitial = (user?.nickname || "A").slice(0, 1).toUpperCase();
const collapsed = ref(false);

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

const userOptions = [
  { label: "查看前台", key: "front" },
  { type: "divider", key: "divider" },
  { label: "退出登录", key: "logout" },
];

function onUserAction(key) {
  if (key === "front") {
    window.open(FRONT_URL, "_blank", "noopener");
  } else if (key === "logout") {
    clearAuth();
    router.replace({ name: "login" });
  }
}

watchEffect(() => {
  document.title = `${route.meta.title || "后台管理"} - 博客后台`;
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
      <div v-if="!collapsed" class="sider-brand">我的博客 · 后台</div>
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
            <n-avatar round size="small">{{ userInitial }}</n-avatar>
            <span>{{ user?.nickname }}</span>
          </div>
        </n-dropdown>
      </n-layout-header>

      <n-layout-content class="admin-content" :native-scrollbar="false">
        <RouterView />
      </n-layout-content>
    </n-layout>
  </n-layout>
</template>
