import { createApp } from "vue";
import App from "./App.vue";
import router from "./router";
import { initTheme } from "./utils/theme";

if (!window.location.pathname.startsWith("/admin")) {
  initTheme();
}

createApp(App).use(router).mount("#app");
