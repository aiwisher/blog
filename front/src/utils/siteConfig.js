import { reactive } from "vue";
import { fetchSiteConfig } from "../api/article";

export const siteConfig = reactive({
  title: "我的博客",
  subtitle: "分享代码学习经验",
  report_email: "report@example.com",
});

let loaded = false;

export async function loadSiteConfig() {
  if (loaded) {
    return;
  }
  try {
    const data = await fetchSiteConfig();
    if (data?.title) {
      siteConfig.title = data.title;
    }
    if (data?.subtitle) {
      siteConfig.subtitle = data.subtitle;
    }
    if (typeof data?.report_email === "string" && data.report_email.trim()) {
      siteConfig.report_email = data.report_email.trim();
    }
    loaded = true;
  } catch {
    // 接口不可用时保留默认文案，下次进入页面仍会重试加载
  }
}

export function pageTitle(page) {
  return page
    ? `${page} - ${siteConfig.title}`
    : `${siteConfig.title} · ${siteConfig.subtitle}`;
}
