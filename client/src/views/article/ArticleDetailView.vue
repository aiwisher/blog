<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch, watchEffect } from "vue";
import { RouterLink, useRouter } from "vue-router";
import { marked } from "marked";
import DOMPurify from "dompurify";
import { fetchArticleDetail, toggleArticleLike } from "../../api/article";
import { createComment, deleteComment, fetchComments } from "../../api/comment";
import { pageTitle } from "../../utils/siteConfig";

const COMMENT_MAX_LENGTH = 500;
const COMMENT_PAGE_SIZE = 20;

const props = defineProps({
  id: { type: String, required: true },
});

const router = useRouter();

const article = ref(null);
const tags = ref([]);
const copyright = ref(null);
const linkCopied = ref(false);
const liked = ref(false);
const likeCount = ref(0);
const likeSubmitting = ref(false);
const likeError = ref("");
const loading = ref(false);
const error = ref("");

function readUser() {
  try {
    return JSON.parse(localStorage.getItem("user") || "null");
  } catch {
    return null;
  }
}

const currentUser = ref(readUser());

const comments = ref([]);
const commentsLoading = ref(false);
const commentsLoadingMore = ref(false);
const commentsError = ref("");
const commentPage = ref(1);
const commentTotal = ref(0);
const commentContent = ref("");
const commentSubmitting = ref(false);
const commentSubmitError = ref("");
const commentTip = ref("");
const deletingId = ref(0);

const commentLength = computed(() => [...commentContent.value].length);

const pendingComments = ref([]);
const displayComments = computed(() => [
  ...pendingComments.value,
  ...comments.value,
]);
const displayCommentCount = computed(
  () => commentTotal.value + pendingComments.value.length
);
const hasMoreComments = computed(
  () => comments.value.length < commentTotal.value
);
let pendingTimers = [];

function clearPendingTimers() {
  pendingTimers.forEach((timer) => clearTimeout(timer));
  pendingTimers = [];
}

function schedulePendingRefresh(commentId) {
  pendingTimers.push(
    setTimeout(() => {
      loadComments();
    }, 2000),
    setTimeout(() => {
      loadComments();
    }, 5000),
    setTimeout(() => {
      pendingComments.value = pendingComments.value.filter(
        (item) => item.id !== commentId
      );
      if (commentTip.value === "评论已提交，AI 审阅通过后将展示") {
        commentTip.value = "评论未在预期时间内展示，可能未通过审阅，请稍后刷新查看";
      }
    }, 20000)
  );
}

watchEffect(() => {
  if (article.value?.title) {
    document.title = pageTitle(article.value.title);
  }
});

const renderedContent = computed(() =>
  article.value
    ? DOMPurify.sanitize(marked.parse(article.value.content || ""), {
        USE_PROFILES: { html: true },
      })
    : ""
);

const dateFmt = new Intl.DateTimeFormat("zh-CN", {
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

const dateTimeFmt = new Intl.DateTimeFormat("zh-CN", {
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
});

function formatDate(value) {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "" : dateFmt.format(date);
}

function formatDateTime(value) {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "" : dateTimeFmt.format(date);
}

// 把后台生成的版权声明按协议名拆成三段，方便把协议名渲染成可点击链接。
const statementParts = computed(() => {
  const statement = copyright.value?.Statement || "";
  const license = copyright.value?.License || "";
  const index = license ? statement.indexOf(license) : -1;
  if (index < 0) {
    return { before: statement, license: "", after: "" };
  }
  return {
    before: statement.slice(0, index),
    license,
    after: statement.slice(index + license.length),
  };
});

async function copyLink() {  const link = copyright.value?.Link;
  if (!link) {
    return;
  }
  let copied = false;
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(link);
      copied = true;
    }
  } catch {
    copied = false;
  }
  if (!copied) {
    try {
      const input = document.createElement("textarea");
      input.value = link;
      input.style.position = "fixed";
      input.style.opacity = "0";
      document.body.appendChild(input);
      input.select();
      copied = document.execCommand("copy");
      document.body.removeChild(input);
    } catch {
      copied = false;
    }
  }
  if (copied) {
    linkCopied.value = true;
    setTimeout(() => {
      linkCopied.value = false;
    }, 1500);
  }
}

async function toggleLike() {
  if (likeSubmitting.value) {
    return;
  }
  if (!currentUser.value) {
    router.push({ name: "login", query: { redirect: `/article/${id}` } });
    return;
  }
  likeSubmitting.value = true;
  likeError.value = "";
  try {
    const data = await toggleArticleLike(props.id);
    liked.value = Boolean(data.liked);
    likeCount.value = data.like_count ?? likeCount.value;
  } catch (err) {
    if (err.code === 401) {
      currentUser.value = null;
      router.push({ name: "login", query: { redirect: `/article/${id}` } });
      return;
    }
    likeError.value = err.message;
  } finally {
    likeSubmitting.value = false;
  }
}

async function loadComments({ append = false } = {}) {
  const targetPage = append ? commentPage.value + 1 : 1;
  if (append) {
    commentsLoadingMore.value = true;
  } else {
    commentsLoading.value = true;
  }
  commentsError.value = "";
  try {
    const data = await fetchComments(props.id, {
      page: targetPage,
      pageSize: COMMENT_PAGE_SIZE,
    });
    const published = data.list ?? [];
    comments.value = append ? [...comments.value, ...published] : published;
    commentPage.value = targetPage;
    commentTotal.value = Number(data.total ?? published.length);
    const hadPending = pendingComments.value.length > 0;
    if (hadPending) {
      const publishedIds = new Set(comments.value.map((item) => item.id));
      pendingComments.value = pendingComments.value.filter(
        (item) => !publishedIds.has(item.id)
      );
      if (
        pendingComments.value.length === 0 &&
        commentTip.value === "评论已提交，AI 审阅通过后将展示"
      ) {
        commentTip.value = "评论发表成功";
      }
    }
  } catch (err) {
    commentsError.value = err.message;
  } finally {
    if (append) {
      commentsLoadingMore.value = false;
    } else {
      commentsLoading.value = false;
    }
  }
}

function loadMoreComments() {
  if (commentsLoadingMore.value || !hasMoreComments.value) {
    return;
  }
  loadComments({ append: true });
}

async function loadDetail() {
  loading.value = true;
  error.value = "";
  article.value = null;
  tags.value = [];
  copyright.value = null;
  linkCopied.value = false;
  liked.value = false;
  likeCount.value = 0;
  likeError.value = "";
  comments.value = [];
  commentsLoadingMore.value = false;
  commentsError.value = "";
  commentPage.value = 1;
  commentTotal.value = 0;
  commentSubmitError.value = "";
  commentTip.value = "";
  clearPendingTimers();
  pendingComments.value = [];
  currentUser.value = readUser();
  try {
    const data = await fetchArticleDetail(props.id);
    article.value = data.Article;
    tags.value = data.Tags ?? [];
    copyright.value = data.Copyright ?? null;
    liked.value = Boolean(data.Liked);
    likeCount.value = data.Article.like_count ?? 0;
    await loadComments();
  } catch (err) {
    error.value = err.message;
  } finally {
    loading.value = false;
  }
}

function onAuthChanged() {
  currentUser.value = readUser();
}

onMounted(() => {
  window.addEventListener("auth-changed", onAuthChanged);
  loadDetail();
});
watch(() => props.id, loadDetail);

// 点击标签回到首页，并按该标签筛选文章。
function goTag(tagId) {
  router.push({ name: "home", query: { tagId } });
}

function canDelete(comment) {
  if (!currentUser.value) {
    return false;
  }
  if (currentUser.value.role === 1) {
    return true;
  }
  if (currentUser.value.id !== undefined && currentUser.value.id !== null) {
    return comment.user_id === Number(currentUser.value.id);
  }
  return comment.nickname === currentUser.value.nickname;
}

async function submitComment() {
  if (commentSubmitting.value) {
    return;
  }
  const content = commentContent.value.trim();
  if (!content) {
    commentSubmitError.value = "评论内容不能为空";
    return;
  }
  if ([...content].length > COMMENT_MAX_LENGTH) {
    commentSubmitError.value = `评论内容不能超过 ${COMMENT_MAX_LENGTH} 个字`;
    return;
  }

  commentSubmitting.value = true;
  commentSubmitError.value = "";
  commentTip.value = "";
  try {
    const data = await createComment(props.id, content);
    commentContent.value = "";
    commentTip.value = "评论已提交，AI 审阅通过后将展示";
    if (data?.id) {
      const user = currentUser.value || {};
      pendingComments.value = [
        {
          id: data.id,
          article_id: Number(props.id),
          user_id: user.id,
          nickname: user.nickname || "我",
          avatar: user.avatar || "",
          content,
          created_at: new Date().toISOString(),
          pending: true,
        },
        ...pendingComments.value,
      ];
      schedulePendingRefresh(data.id);
    } else {
      await loadComments();
    }
  } catch (err) {
    commentSubmitError.value = err.message;
  } finally {
    commentSubmitting.value = false;
  }
}

async function removeComment(comment) {
  if (deletingId.value) {
    return;
  }
  if (!window.confirm("确定删除这条评论吗？")) {
    return;
  }
  deletingId.value = comment.id;
  commentsError.value = "";
  try {
    await deleteComment(comment.id);
    pendingComments.value = pendingComments.value.filter(
      (item) => item.id !== comment.id
    );
    await loadComments();
  } catch (err) {
    commentsError.value = err.message;
  } finally {
    deletingId.value = 0;
  }
}

onBeforeUnmount(() => {
  clearPendingTimers();
  window.removeEventListener("auth-changed", onAuthChanged);
});
</script>

<template>
  <main class="container detail-main">
    <RouterLink class="back-link" to="/">返回首页</RouterLink>

    <div v-if="error" class="error-box">
      <p>{{ error }}</p>
      <button class="btn" type="button" @click="loadDetail">重新加载</button>
    </div>

    <p v-else-if="loading" class="empty">加载中…</p>

    <template v-else-if="article">
      <article class="detail-card">
        <h1 class="detail-title">{{ article.title }}</h1>
        <div class="article-meta detail-meta">
          <span class="meta-item">
            <svg class="meta-icon" viewBox="0 0 24 24" aria-hidden="true">
              <circle cx="12" cy="8" r="3.4" />
              <path d="M4.8 19.6c1.1-3.1 3.8-4.8 7.2-4.8s6.1 1.7 7.2 4.8" />
            </svg>
            {{ article.author }}
          </span>
          <span class="meta-item">
            <svg class="meta-icon" viewBox="0 0 24 24" aria-hidden="true">
              <rect x="3.5" y="5" width="17" height="15.5" rx="2.5" />
              <path d="M8 3v4M16 3v4M3.5 10.5h17" />
            </svg>
            {{ formatDate(article.created_at) }}
          </span>
          <span class="meta-item">
            <svg class="meta-icon" viewBox="0 0 24 24" aria-hidden="true">
              <path d="M2.8 12S6.2 5.8 12 5.8 21.2 12 21.2 12 17.8 18.2 12 18.2 2.8 12 2.8 12Z" />
              <circle cx="12" cy="12" r="2.8" />
            </svg>
            {{ article.view_count }} 次阅读
          </span>
        </div>
        <div v-if="tags.length" class="detail-tags">
          <button
            v-for="tag in tags"
            :key="tag.id"
            type="button"
            class="tag"
            @click="goTag(tag.id)"
          >
            {{ tag.name }}
          </button>
        </div>
        <div class="rich-content" v-html="renderedContent"></div>

        <div class="article-like-row">
          <button
            class="like-btn"
            :class="{ 'is-liked': liked }"
            type="button"
            :disabled="likeSubmitting"
            :title="currentUser ? '' : '登录后即可点赞'"
            @click="toggleLike"
          >
            <svg class="like-icon" viewBox="0 0 24 24" aria-hidden="true">
              <path
                d="M12 20.3 4.9 13.5a4.8 4.8 0 0 1 0-6.9 4.9 4.9 0 0 1 6.9 0l.2.2.2-.2a4.9 4.9 0 0 1 6.9 0 4.8 4.8 0 0 1 0 6.9Z"
              />
            </svg>
            <span>{{ liked ? "已点赞" : "点赞" }}</span>
            <span class="like-count">{{ likeCount }}</span>
          </button>
          <span v-if="likeError" class="like-error">{{ likeError }}</span>
        </div>

        <footer v-if="copyright" class="article-copyright">
          <p class="copyright-row">
            <span class="copyright-label">作者</span>
            <span class="copyright-value">{{ copyright.Author }}</span>
          </p>
          <p v-if="copyright.Link" class="copyright-row">
            <span class="copyright-label">链接</span>
            <span class="copyright-value copyright-link">
              <a :href="copyright.Link" target="_blank" rel="noopener">
                {{ copyright.Link }}
              </a>
              <button class="copy-link-btn" type="button" @click="copyLink">
                {{ linkCopied ? "已复制" : "复制链接" }}
              </button>
            </span>
          </p>
          <p v-if="copyright.Statement" class="copyright-row">
            <span class="copyright-label">版权</span>
            <span class="copyright-value"
              ><template
                v-if="
                  statementParts.license && copyright.LicenseURL
                "
                >{{ statementParts.before
                }}<a
                  class="copyright-license"
                  :href="copyright.LicenseURL"
                  target="_blank"
                  rel="noopener"
                  >{{ statementParts.license }}</a
                >{{ statementParts.after }}</template
              ><template v-else>{{ copyright.Statement }}</template></span
            >
          </p>
        </footer>
      </article>

      <section class="comment-card">
        <div class="comment-head">
          <h2 class="section-title">评论</h2>
          <span class="comment-count">{{ displayCommentCount }} 条</span>
        </div>

        <div v-if="currentUser" class="comment-form">
          <label class="comment-field">
            <textarea
              v-model="commentContent"
              rows="4"
              :maxlength="COMMENT_MAX_LENGTH"
              placeholder="写下你的评论…"
              aria-label="评论内容"
            ></textarea>
          </label>
          <div class="comment-form-foot">
            <span
              class="comment-hint"
              :class="{ 'error-text': commentSubmitError }"
            >
              {{
                commentSubmitError ||
                commentTip ||
                `${commentLength}/${COMMENT_MAX_LENGTH}`
              }}
            </span>
            <button
              class="btn btn-primary comment-submit"
              type="button"
              :disabled="commentSubmitting"
              @click="submitComment"
            >
              {{ commentSubmitting ? "发表中…" : "发表评论" }}
            </button>
          </div>
        </div>

        <div v-else class="comment-login-tip">
          <span>登录后即可参与评论</span>
          <RouterLink
            class="btn btn-primary comment-login-link"
            :to="{ name: 'login', query: { redirect: `/article/${id}` } }"
          >
            去登录
          </RouterLink>
        </div>

        <div class="comment-list-wrap">
          <p v-if="commentsLoading" class="empty comment-empty">加载评论中…</p>
          <div v-else-if="commentsError" class="error-box comment-error">
            <p>{{ commentsError }}</p>
            <button class="btn" type="button" @click="loadComments">
              重新加载
            </button>
          </div>
          <p v-else-if="displayComments.length === 0" class="empty comment-empty">
            还没有评论，来抢沙发吧～
          </p>
          <ul v-else class="comment-list">
            <li
              v-for="comment in displayComments"
              :key="comment.id"
              class="comment-item"
              :class="{ 'comment-item-pending': comment.pending }"
            >
              <div class="comment-avatar">
                <img
                  v-if="comment.avatar"
                  :src="comment.avatar"
                  :alt="comment.nickname"
                />
                <span v-else>{{ comment.nickname.slice(0, 1).toUpperCase() }}</span>
              </div>
              <div class="comment-body">
                <div class="comment-meta">
                  <span class="comment-nickname">{{ comment.nickname }}</span>
                  <span v-if="comment.pending" class="comment-pending-tag">
                    AI 审阅中
                  </span>
                  <span class="comment-time">
                    {{ formatDateTime(comment.created_at) }}
                  </span>
                  <button
                    v-if="canDelete(comment)"
                    class="comment-delete"
                    type="button"
                    :disabled="deletingId === comment.id"
                    @click="removeComment(comment)"
                  >
                    {{ deletingId === comment.id ? "删除中…" : "删除" }}
                  </button>
                </div>
                <p class="comment-content">{{ comment.content }}</p>
              </div>
            </li>
          </ul>
          <div v-if="hasMoreComments" class="comment-more">
            <button
              class="btn"
              type="button"
              :disabled="commentsLoadingMore"
              @click="loadMoreComments"
            >
              {{ commentsLoadingMore ? "加载中…" : "加载更多评论" }}
            </button>
          </div>
        </div>
      </section>
    </template>
  </main>
</template>
