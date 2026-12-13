import { createRouter, createWebHistory } from "vue-router";
import HomeView from "../views/HomeView.vue";
import ArticleDetailView from "../views/ArticleDetailView.vue";
import LoginView from "../views/LoginView.vue";
import RankingView from "../views/RankingView.vue";
import AdminLayout from "../views/admin/AdminLayout.vue";
import AdminArticleListView from "../views/admin/AdminArticleListView.vue";
import AdminArticleFormView from "../views/admin/AdminArticleFormView.vue";
import AdminCategoryView from "../views/admin/AdminCategoryView.vue";
import AdminTagView from "../views/admin/AdminTagView.vue";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", name: "home", component: HomeView },
    { path: "/login", name: "login", component: LoginView },
    { path: "/ranking", name: "ranking", component: RankingView },
    {
      path: "/article/:id",
      name: "article",
      component: ArticleDetailView,
      props: true,
    },
    {
      path: "/admin",
      component: AdminLayout,
      meta: { requiresAuth: true, requiresAdmin: true },
      redirect: { name: "admin-articles" },
      children: [
        {
          path: "articles",
          name: "admin-articles",
          component: AdminArticleListView,
          meta: { title: "文章管理" },
        },
        {
          path: "articles/new",
          name: "admin-article-new",
          component: AdminArticleFormView,
          meta: { title: "新建文章" },
        },
        {
          path: "articles/:id/edit",
          name: "admin-article-edit",
          component: AdminArticleFormView,
          meta: { title: "编辑文章" },
        },
        {
          path: "categories",
          name: "admin-categories",
          component: AdminCategoryView,
          meta: { title: "分类管理" },
        },
        {
          path: "tags",
          name: "admin-tags",
          component: AdminTagView,
          meta: { title: "标签管理" },
        },
      ],
    },
  ],
  scrollBehavior() {
    return { top: 0 };
  },
});

function readUser() {
  try {
    return JSON.parse(localStorage.getItem("user") || "null");
  } catch {
    return null;
  }
}

router.beforeEach((to) => {
  const token = localStorage.getItem("token");

  if (to.name === "login" && token) {
    return { name: "home" };
  }

  const requiresAuth = to.matched.some((record) => record.meta.requiresAuth);
  if (!requiresAuth) {
    return true;
  }

  if (!token) {
    return { name: "login", query: { redirect: to.fullPath } };
  }

  const requiresAdmin = to.matched.some((record) => record.meta.requiresAdmin);
  if (requiresAdmin && readUser()?.role !== 1) {
    return { name: "home" };
  }

  return true;
});

export default router;
