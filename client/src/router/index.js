import { createRouter, createWebHistory } from "vue-router";
import HomeView from "../views/HomeView.vue";
import ArticleDetailView from "../views/ArticleDetailView.vue";
import LoginView from "../views/LoginView.vue";
import RankingView from "../views/RankingView.vue";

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
  ],
  scrollBehavior() {
    return { top: 0 };
  },
});

router.beforeEach((to) => {
  if (to.name === "login" && localStorage.getItem("token")) {
    return { name: "home" };
  }
});

export default router;
