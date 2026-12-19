import { createRouter, createWebHistory } from "vue-router";
import HomeView from "../views/article/HomeView.vue";
import ArticleDetailView from "../views/article/ArticleDetailView.vue";
import LoginView from "../views/auth/LoginView.vue";
import RegisterView from "../views/auth/RegisterView.vue";
import RankingView from "../views/article/RankingView.vue";
import UserSettingsView from "../views/user/UserSettingsView.vue";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", name: "home", component: HomeView },
    { path: "/login", name: "login", component: LoginView },
    { path: "/register", name: "register", component: RegisterView },
    { path: "/ranking", name: "ranking", component: RankingView },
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
  if ((to.name === "login" || to.name === "register") && token) {
    return { name: "home" };
  }
});

export default router;
