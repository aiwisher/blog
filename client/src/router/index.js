import { createRouter, createWebHistory } from "vue-router";
import HomeView from "../views/article/HomeView.vue";
import ArticleDetailView from "../views/article/ArticleDetailView.vue";
import LoginView from "../views/auth/LoginView.vue";
import RegisterView from "../views/auth/RegisterView.vue";
import ForgotPasswordView from "../views/auth/ForgotPasswordView.vue";
import RankingView from "../views/article/RankingView.vue";
import UserSettingsView from "../views/user/UserSettingsView.vue";
import ChatRoomView from "../views/chat/ChatRoomView.vue";
import CyberDebateView from "../views/arena/CyberDebateView.vue";
import CyberDebateArenaView from "../views/arena/CyberDebateArenaView.vue";
import LegalView from "../views/legal/LegalView.vue";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", name: "home", component: HomeView },
    { path: "/login", name: "login", component: LoginView },
    { path: "/register", name: "register", component: RegisterView },
    {
      path: "/forgot-password",
      name: "forgot-password",
      component: ForgotPasswordView,
    },
    { path: "/ranking", name: "ranking", component: RankingView },
    { path: "/arena", name: "arena", component: CyberDebateView },
    {
      path: "/arena/:id",
      name: "arena-debate",
      component: CyberDebateArenaView,
    },
    {
      path: "/chat",
      name: "chat",
      component: ChatRoomView,
      meta: { requiresAuth: true },
    },
    {
      path: "/legal/user-agreement",
      name: "legal-user-agreement",
      component: LegalView,
      meta: { legalDoc: "user-agreement" },
    },
    {
      path: "/legal/privacy-policy",
      name: "legal-privacy-policy",
      component: LegalView,
      meta: { legalDoc: "privacy-policy" },
    },
    {
      path: "/legal/community-convention",
      name: "legal-community-convention",
      component: LegalView,
      meta: { legalDoc: "community-convention" },
    },
    {
      path: "/legal/minor-protection",
      name: "legal-minor-protection",
      component: LegalView,
      meta: { legalDoc: "minor-protection" },
    },
    {
      path: "/settings",
      name: "settings",
      component: UserSettingsView,
      meta: { requiresAuth: true },
    },
    {
      path: "/article/:id",
      name: "article",
      component: ArticleDetailView,
      props: true,
    },
  ],
  scrollBehavior() {
    return { top: 0 };
  },
});

router.beforeEach((to) => {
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

export default router;
