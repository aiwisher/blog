<script setup>
import { computed, onMounted, ref, watch } from "vue";
import { RouterLink, useRouter } from "vue-router";
import { fetchArticleDetail } from "../../api/article";
import { createComment, deleteComment, fetchComments } from "../../api/comment";

const COMMENT_MAX_LENGTH = 500;

const props = defineProps({
  id: { type: String, required: true },
});

const router = useRouter();

const article = ref(null);
const tags = ref([]);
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
const commentsError = ref("");
const commentContent = ref("");
const commentSubmitting = ref(false);
const commentSubmitError = ref("");
const commentTip = ref("");
const deletingId = ref(0);

const commentLength = computed(() => [...commentContent.value].length);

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

async function loadComments() {
  commentsLoading.value = true;
  commentsError.value = "";
  try {
    const data = await fetchComments(props.id);
    comments.value = data.list ?? [];
  } catch (err) {
    commentsError.value = err.message;
  } finally {
    commentsLoading.value = false;
  }
}

async function loadDetail() {
  loading.value = true;
  error.value = "";
  article.value = null;
  tags.value = [];
  comments.value = [];
  commentsError.value = "";
  commentSubmitError.value = "";
  commentTip.value = "";
  currentUser.value = readUser();
  try {
    const data = await fetchArticleDetail(props.id);
    article.value = data.Article;
    tags.value = data.Tags ?? [];
    document.title = `${data.Article.title} - 我的博客`;
    await loadComments();
  } catch (err) {
    error.value = `${err.message}。请确认服务端已在 127.0.0.1:8008 启动。`;
  } finally {
    loading.value = false;
  }
}

onMounted(loadDetail);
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
    await createComment(props.id, content);
    commentContent.value = "";
    commentTip.value = "评论发表成功";
    await loadComments();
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
    await loadComments();
  } catch (err) {
    commentsError.value = err.message;
  } finally {
    deletingId.value = 0;
  }
}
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
        <div class="rich-content" v-html="article.content"></div>
      </article>

      <section class="comment-card">
        <div class="comment-head">
          <h2 class="section-title">评论</h2>
          <span class="comment-count">{{ comments.length }} 条</span>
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
          <p v-else-if="comments.length === 0" class="empty comment-empty">
            还没有评论，来抢沙发吧～
          </p>
          <ul v-else class="comment-list">
            <li
              v-for="comment in comments"
              :key="comment.id"
              class="comment-item"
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
        </div>
      </section>
    </template>
  </main>
</template>
