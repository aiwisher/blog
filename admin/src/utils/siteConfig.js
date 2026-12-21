import { reactive } from "vue";
import { request } from "../api/request";

export const siteConfig = reactive({ title: "我的博客" });
let loaded = false;

export async function loadSiteConfig() {
  if (loaded) {
    return;
  }
  try {
    const data = await request("/get_site_config");
    if (data?.title) {
      siteConfig.title = data.title;
      loaded = true;
    }
  } catch {
    // 接口失败时保留默认标题
  }
}
