import { defineAsyncComponent, markRaw, reactive } from "vue";

const homeComponent = markRaw(
  defineAsyncComponent(() => import("../views/article/ArticleListView.vue"))
);

function createHomeTab() {
  return {
    key: "/admin/articles",
    name: "articles",
    title: "文章管理",
    component: homeComponent,
    version: 0,
    affix: true,
  };
}

// tabs 既是页签栏的数据源，也是页面实例的挂载清单：切换只切显示，关闭页签才销毁实例。
export const tabsStore = reactive({
  tabs: [createHomeTab()],
});

// 页签对应的“是否有未保存修改”检测函数，由表单页挂载时注册、卸载时移除。
const dirtyGetters = new Map();

export function setTabDirtyGetter(key, getter) {
  if (typeof getter === "function") {
    dirtyGetters.set(key, getter);
  } else {
    dirtyGetters.delete(key);
  }
}

export function isTabDirty(key) {
  const getter = dirtyGetters.get(key);
  if (!getter) {
    return false;
  }
  try {
    return Boolean(getter());
  } catch {
    return false;
  }
}

function resolveTitle(route) {
  if (route.name === "article-edit" && route.params.id) {
    return `${route.meta.title} #${route.params.id}`;
  }
  return route.meta.title || "";
}

export function addTab(route) {
  if (route.meta?.public || !route.meta?.title) {
    return;
  }
  if (tabsStore.tabs.some((tab) => tab.key === route.fullPath)) {
    return;
  }
  const record = route.matched[route.matched.length - 1];
  const component = record?.components?.default;
  if (!component) {
    return;
  }
  tabsStore.tabs.push({
    key: route.fullPath,
    name: route.name,
    title: resolveTitle(route),
    component: markRaw(component),
    version: 0,
    affix: false,
  });
}

export function removeTab(key) {
  const index = tabsStore.tabs.findIndex((tab) => tab.key === key);
  if (index !== -1 && !tabsStore.tabs[index].affix) {
    tabsStore.tabs.splice(index, 1);
    dirtyGetters.delete(key);
  }
}

export function refreshTab(key) {
  const tab = tabsStore.tabs.find((item) => item.key === key);
  if (tab) {
    tab.version += 1;
  }
}

export function resetTabs() {
  tabsStore.tabs = [createHomeTab()];
  dirtyGetters.clear();
}
