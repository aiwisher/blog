import { reactive } from "vue";
import { request } from "../api/request";

export const siteConfig = reactive({
  title: "我的博客",
  avatar_max_size_mb: 5,
  article_image_max_size_mb: 5,
  allowed_extensions: ["png", "jpg", "jpeg", "webp", "gif"],
  chat_max_mute_minutes: 43200,
  chat_max_ban_hours: 8760,
  chat_ban_reason_max_length: 200,
  article_ai_max_content_runes: 6000,
  article_ai_prompt_max_runes: 4000,
});

const numberFields = [
  "avatar_max_size_mb",
  "article_image_max_size_mb",
  "chat_max_mute_minutes",
  "chat_max_ban_hours",
  "chat_ban_reason_max_length",
  "article_ai_max_content_runes",
  "article_ai_prompt_max_runes",
];

let loaded = false;

export async function loadSiteConfig() {
  if (loaded) {
    return;
  }
  try {
    const data = await request("/get_site_config");
    if (data?.title) {
      siteConfig.title = data.title;
    }
    for (const field of numberFields) {
      if (typeof data?.[field] === "number" && data[field] > 0) {
        siteConfig[field] = data[field];
      }
    }
    if (Array.isArray(data?.allowed_extensions) && data.allowed_extensions.length) {
      siteConfig.allowed_extensions = data.allowed_extensions;
    }
    loaded = true;
  } catch {
    // 接口失败时保留默认值
  }
}
