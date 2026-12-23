import { createRouter, createWebHistory } from "vue-router";
import { addTab, resetTabs } from "../admin/utils/tabsStore";
import {
  clearAuth,
  getToken as getAdminToken,
  getUser as getAdminUser,
  setAuth as setAdminAuth,
} from "../admin/utils/auth";
import { exchangeHandoffTicket } from "../admin/api/auth";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/admin",
      component: () => import("../admin/AdminRoot.vue"),
      meta: { admin: true },
      children: [
        {
          path: "",
          component: () => import("../admin/layouts/AdminLayout.vue"),
          redirect: { name: "articles" },
          children: [
            {
              path: "articles",
              name: "articles",
              component: () =>
                import("../admin/views/article/ArticleListView.vue"),
              meta: { title: "文章管理" },
            },
            {
              path: "articles/new",
              name: "article-new",
              component: () =>
                import("../admin/views/article/ArticleFormView.vue"),
              meta: { title: "新建文章" },
            },
            {
              path: "articles/:id/edit",
              name: "article-edit",
              component: () =>
                import("../admin/views/article/ArticleFormView.vue"),
              meta: { title: "编辑文章" },
            },
            {
              path: "comments",
              name: "comments",
              component: () =>
                import("../admin/views/comment/CommentListView.vue"),
              meta: { title: "评论管理" },
            },
            {
              path: "chat",
              name: "chat",
              component: () =>
                import("../admin/views/chat/ChatManagementView.vue"),
              meta: { title: "聊天室管理" },
            },
            {
              path: "categories",
              name: "categories",
              component: () =>
                import("../admin/views/category/CategoryView.vue"),
              meta: { title: "分类管理" },
            },
            {
              path: "tags",
              name: "tags",
              component: () => import("../admin/views/tag/TagView.vue"),
              meta: { title: "标签管理" },
            },
            {
              path: "configs",
              name: "configs",
              component: () => import("../admin/views/config/ConfigView.vue"),
              meta: { title: "配置管理" },
            },
            {
              path: "profile",
              name: "profile",
              component: () =>
                import("../admin/views/profile/ProfileView.vue"),
              meta: { title: "个人资料" },
            },
            {
              path: "profile/edit",
              name: "profile-edit",
              component: () =>
                import("../admin/views/profile/ProfileEditView.vue"),
              meta: { title: "编辑个人资料" },
            },
          ],
        },
        {
          path: ":pathMatch(.*)*",
          redirect: { name: "articles" },
        },
      ],
    },
    {
      path: "/",
      component: () => import("../layouts/FrontLayout.vue"),
      children: [
        {
          path: "",
          name: "home",
          component: () => import("../views/article/HomeView.vue"),
        },
        {
          path: "login",
          name: "login",
          component: () => import("../views/auth/LoginView.vue"),
        },
        {
          path: "register",
          name: "register",
          component: () => import("../views/auth/RegisterView.vue"),
        },
        {
          path: "forgot-password",
          name: "forgot-password",
          component: () => import("../views/auth/ForgotPasswordView.vue"),
        },
        {
          path: "ranking",
          name: "ranking",
          component: () => import("../views/article/RankingView.vue"),
        },
        {
          path: "arena",
          name: "arena",
          component: () => import("../views/arena/CyberDebateView.vue"),
        },
        {
          path: "arena/:id",
          name: "arena-debate",
          component: () => import("../views/arena/CyberDebateArenaView.vue"),
        },
        {
          path: "chat",
          name: "chat",
          component: () => import("../views/chat/ChatRoomView.vue"),
          meta: { requiresAuth: true },
        },
        {
          path: "legal/user-agreement",
          name: "legal-user-agreement",
          component: () => import("../views/legal/LegalView.vue"),
          meta: { legalDoc: "user-agreement" },
        },
        {
          path: "legal/privacy-policy",
          name: "legal-privacy-policy",
          component: () => import("../views/legal/LegalView.vue"),
          meta: { legalDoc: "privacy-policy" },
        },
        {
          path: "legal/community-convention",
          name: "legal-community-convention",
          component: () => import("../views/legal/LegalView.vue"),
          meta: { legalDoc: "community-convention" },
        },
        {
          path: "legal/minor-protection",
          name: "legal-minor-protection",
          component: () => import("../views/legal/LegalView.vue"),
          meta: { legalDoc: "minor-protection" },
        },
        {
          path: "settings",
          name: "settings",
          component: () => import("../views/user/UserSettingsView.vue"),
          meta: { requiresAuth: true },
        },
        {
          path: "article/:id",
          name: "article",
          component: () => import("../views/article/ArticleDetailView.vue"),
          props: true,
        },
      ],
    },
    { path: "/:pathMatch(.*)*", redirect: "/" },
  ],
  scrollBehavior(to) {
    if (to.meta.admin) {
      return;
    }
    return { top: 0 };
  },
});

router.beforeEach(async (to) => {
  if (to.meta.admin) {
    const ticket = typeof to.query.ticket === "string" ? to.query.ticket : "";
    if (ticket) {
      try {
        const data = await exchangeHandoffTicket(ticket);
        if (data.role !== 1 || !data.token) {
          throw new Error("该账号没有后台管理权限");
        }
        setAdminAuth(data);
      } catch {
        const loggedIn = getAdminToken() && getAdminUser()?.role === 1;
        if (!loggedIn) {
          clearAuth();
          return { name: "login", query: { redirect: to.path } };
        }
      }
      const query = { ...to.query };
      delete query.ticket;
      return { path: to.path, query };
    }
    const isAdmin = getAdminUser()?.role === 1;
    if (!getAdminToken() || !isAdmin) {
      resetTabs();
      return { name: "login", query: { redirect: to.fullPath } };
    }
    return true;
  }

  const token = localStorage.getItem("token");
  if (to.meta.requiresAuth && !token) {
    return { name: "login", query: { redirect: to.fullPath } };
  }
  if (
    (to.name === "login" ||
      to.name === "register" ||
      to.name === "forgot-password") &&
    token
  ) {
    return { name: "home" };
  }
});

router.afterEach((to) => {
  if (to.meta.admin) {
    addTab(to);
  }
});

export default router;
