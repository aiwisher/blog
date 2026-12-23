import { reactive } from "vue";
import { fetchSiteConfig } from "../api/article";

export const siteConfig = reactive({
  title: "我的博客",
  subtitle: "分享代码学习经验",
  report_email: "report@example.com",
  avatar_max_size_mb: 5,
  article_image_max_size_mb: 5,
  allowed_extensions: ["png", "jpg", "jpeg", "webp", "gif"],
  comment_max_length: 500,
  chat_max_message_length: 500,
  chat_recall_window_minutes: 2,
  chat_report_reason_min_length: 2,
  chat_report_reason_max_length: 200,
  chat_max_mute_minutes: 43200,
  chat_max_ban_hours: 8760,
  chat_ban_reason_max_length: 200,
  chat_max_client_msg_id_length: 64,
  article_ai_max_content_runes: 6000,
  article_ai_prompt_max_runes: 4000,
  email_code_ttl_seconds: 120,
  email_code_cooldown_seconds: 60,
});

const numberFields = [
  "avatar_max_size_mb",
  "article_image_max_size_mb",
  "comment_max_length",
  "chat_max_message_length",
  "chat_recall_window_minutes",
  "chat_report_reason_min_length",
  "chat_report_reason_max_length",
  "chat_max_mute_minutes",
  "chat_max_ban_hours",
  "chat_ban_reason_max_length",
  "chat_max_client_msg_id_length",
  "article_ai_max_content_runes",
  "article_ai_prompt_max_runes",
  "email_code_ttl_seconds",
  "email_code_cooldown_seconds",
];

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
    // 接口不可用时保留默认文案，下次进入页面仍会重试加载
  }
}

export function pageTitle(page) {
  return page
    ? `${page} - ${siteConfig.title}`
    : `${siteConfig.title} · ${siteConfig.subtitle}`;
}
