import { createRouter, createWebHistory } from "vue-router";
import AdminLayout from "../layouts/AdminLayout.vue";
import LoginView from "../views/auth/LoginView.vue";
import ArticleListView from "../views/article/ArticleListView.vue";
import ArticleFormView from "../views/article/ArticleFormView.vue";
import CommentListView from "../views/comment/CommentListView.vue";
import ChatManagementView from "../views/chat/ChatManagementView.vue";
import CategoryView from "../views/category/CategoryView.vue";
import TagView from "../views/tag/TagView.vue";
import ConfigView from "../views/config/ConfigView.vue";
import ProfileView from "../views/profile/ProfileView.vue";
import ProfileEditView from "../views/profile/ProfileEditView.vue";
import { clearAuth, getToken, getUser } from "../utils/auth";
import { addTab, resetTabs } from "../utils/tabsStore";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/login",
      name: "login",
      component: LoginView,
      meta: { public: true },
    },
    {
      path: "/",
      component: AdminLayout,
      redirect: { name: "articles" },
      children: [
        {
          path: "articles",
          name: "articles",
          component: ArticleListView,
          meta: { title: "文章管理" },
        },
        {
          path: "articles/new",
          name: "article-new",
          component: ArticleFormView,
          meta: { title: "新建文章" },
        },
        {
          path: "articles/:id/edit",
          name: "article-edit",
          component: ArticleFormView,
          meta: { title: "编辑文章" },
        },
        {
          path: "comments",
          name: "comments",
          component: CommentListView,
          meta: { title: "评论管理" },
        },
        {
          path: "chat",
          name: "chat",
          component: ChatManagementView,
          meta: { title: "聊天室管理" },
        },
        {
          path: "categories",
          name: "categories",
          component: CategoryView,
          meta: { title: "分类管理" },
        },        {
          path: "tags",
          name: "tags",
          component: TagView,
          meta: { title: "标签管理" },
        },
        {
          path: "configs",
          name: "configs",
          component: ConfigView,
          meta: { title: "配置管理" },
        },
        {
          path: "profile",
          name: "profile",
          component: ProfileView,
          meta: { title: "个人资料" },
        },
        {
          path: "profile/edit",
          name: "profile-edit",
          component: ProfileEditView,
          meta: { title: "编辑个人资料" },
        },
      ],
    },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
});

router.beforeEach((to) => {
  const isAdmin = getUser()?.role === 1;

  if (to.meta.public) {
    resetTabs();
    return getToken() && isAdmin ? { name: "articles" } : true;
  }
  if (!getToken()) {
    return { name: "login", query: { redirect: to.fullPath } };
  }
  if (!isAdmin) {
    clearAuth();
    return { name: "login" };
  }
  return true;
});

router.afterEach((to) => {
  addTab(to);
});

export default router;
