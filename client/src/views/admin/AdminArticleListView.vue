<script setup>
import { computed, onMounted, ref } from "vue";
import {
  deleteAdminArticle,
  fetchAdminArticles,
  fetchCategories,
} from "../../api/blog";

const PAGE_SIZE = 10;

const list = ref([]);
const total = ref(0);
const page = ref(1);
const loading = ref(false);
const error = ref("");
const actionError = ref("");
const deletingId = ref(0);

const keyword = ref("");
const categoryId = ref(0);
const categories = ref([]);

const categoryNames = computed(() =>
  Object.fromEntries(categories.value.map((item) => [item.id, item.name]))
);
const totalPages = computed(() =>
  Math.max(1, Math.ceil(total.value / PAGE_SIZE))
);

async function loadArticles(targetPage) {
  page.value = targetPage;
  loading.value = true;
  error.value = "";
  actionError.value = "";
  try {
    const data = await fetchAdminArticles({
      page: targetPage,
      pageSize: PAGE_SIZE,
      categoryId: categoryId.value,
      keyword: keyword.value,
    });
    list.value = data.list ?? [];
    total.value = data.total ?? 0;
  } catch (err) {
    error.value = err.message;
    list.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

function search() {
  loadArticles(1);
}

function reset() {
  keyword.value = "";
  categoryId.value = 0;
  loadArticles(1);
}

function goPage(target) {
  if (target < 1 || target > totalPages.value || target === page.value) {
    return;
  }
  loadArticles(target);
}

function formatDate(value) {
  if (!value) {
    return "-";
  }
  return new Date(value).toLocaleString("zh-CN", { hour12: false });
}

async function removeArticle(item) {
  if (deletingId.value) {
    return;
  }
  const confirmed = window.confirm(
    `确定删除《${item.title}》吗？删除后无法恢复。`
  );
  if (!confirmed) {
    return;
  }

  deletingId.value = item.id;
  actionError.value = "";
  try {
    await deleteAdminArticle(item.id);
    if (list.value.length === 1 && page.value > 1) {
      loadArticles(page.value - 1);
    } else {
      loadArticles(page.value);
    }
  } catch (err) {
    actionError.value = err.message;
  } finally {
    deletingId.value = 0;
  }
}

onMounted(() => {
  document.title = "文章管理 - 博客后台";
  loadArticles(1);
  fetchCategories()
    .then((data) => {
      categories.value = data.List ?? [];
    })
    .catch(() => {
      categories.value = [];
    });
});
</script>

<template>
  <section class="admin-panel">
    <div class="admin-list-head">
      <div>
        <h2 class="admin-panel-title">文章列表</h2>
        <p class="admin-hint">支持按标题关键字和分类筛选</p>
      </div>
      <RouterLink class="btn btn-primary" :to="{ name: 'admin-article-new' }">
        新建文章
      </RouterLink>
    </div>

    <form class="admin-toolbar" @submit.prevent="search">
      <input
        v-model="keyword"
        class="admin-input"
        type="search"
        placeholder="搜索文章标题"
      />
      <select v-model.number="categoryId" class="admin-select">
        <option :value="0">全部分类</option>
        <option
          v-for="item in categories"
          :key="item.id"
          :value="item.id"
        >
          {{ item.name }}
        </option>
      </select>
      <button class="btn btn-primary" type="submit">查询</button>
      <button class="btn" type="button" @click="reset">重置</button>
    </form>

    <p v-if="actionError" class="admin-alert">{{ actionError }}</p>

    <div v-if="error" class="error-box">
      <p>{{ error }}</p>
      <button class="btn" type="button" @click="loadArticles(page)">
        重新加载
      </button>
    </div>

    <template v-else>
      <p v-if="loading" class="empty">加载中…</p>
      <p v-else-if="list.length === 0" class="empty">
        暂无符合条件的文章
      </p>

      <div v-else class="admin-table-wrap">
        <table class="admin-table">
          <thead>
            <tr>
              <th>ID</th>
              <th>标题</th>
              <th>分类</th>
              <th>作者</th>
              <th>浏览量</th>
              <th>创建时间</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in list" :key="item.id">
              <td class="admin-num">{{ item.id }}</td>
              <td class="cell-title" :title="item.title">
                {{ item.title }}
              </td>
              <td>
                {{ categoryNames[item.category_id] || item.category_id }}
              </td>
              <td>{{ item.author }}</td>
              <td class="admin-num">{{ item.view_count }}</td>
              <td class="admin-muted">{{ formatDate(item.created_at) }}</td>
              <td>
                <div class="admin-actions">
                  <RouterLink
                    class="admin-link"
                    :to="{ name: 'admin-article-edit', params: { id: item.id } }"
                  >
                    编辑
                  </RouterLink>
                  <button
                    class="admin-link admin-link-danger"
                    type="button"
                    :disabled="deletingId === item.id"
                    @click="removeArticle(item)"
                  >
                    {{ deletingId === item.id ? "删除中…" : "删除" }}
                  </button>
                  <a
                    class="admin-link"
                    :href="`/article/${item.id}`"
                    target="_blank"
                    rel="noopener"
                  >
                    查看
                  </a>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="!loading && total > 0" class="admin-table-meta">
        <span>共 {{ total }} 篇文章</span>
        <div class="admin-pager">
          <button
            class="btn"
            type="button"
            :disabled="page <= 1"
            @click="goPage(page - 1)"
          >
            上一页
          </button>
          <span>第 {{ page }} / {{ totalPages }} 页</span>
          <button
            class="btn"
            type="button"
            :disabled="page >= totalPages"
            @click="goPage(page + 1)"
          >
            下一页
          </button>
        </div>
      </div>
    </template>
  </section>
</template>
