<script setup>
import { computed, h, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import {
  NButton,
  NCard,
  NDataTable,
  NInput,
  NPagination,
  NPopconfirm,
  NSelect,
  NSpace,
  NTag,
  useMessage,
} from "naive-ui";
import {
  deleteAdminArticle,
  fetchAdminArticleStats,
  fetchAdminArticles,
} from "../../api/article";
import { fetchCategories } from "../../api/category";
import { buildCategoryOptions } from "../../utils/category";

const FRONT_URL = (import.meta.env.VITE_FRONT_URL || "").replace(/\/+$/, "");
const PAGE_SIZE = 10;

const router = useRouter();
const message = useMessage();

const list = ref([]);
const total = ref(0);
const page = ref(1);
const loading = ref(false);
const deletingId = ref(0);
const stats = ref({
  total: 0,
  published: 0,
  draft: 0,
  view_total: 0,
});

const keyword = ref("");
const categoryId = ref(null);
const statusFilter = ref(null);
const categories = ref([]);

const statusOptions = [
  { label: "已发布", value: 1 },
  { label: "草稿", value: 0 },
];

const categoryNames = computed(() =>
  Object.fromEntries(categories.value.map((item) => [item.id, item.name]))
);
const categoryOptions = computed(() =>
  buildCategoryOptions(categories.value)
);

function formatDate(value) {
  if (!value) {
    return "-";
  }
  return new Date(value).toLocaleString("zh-CN", { hour12: false });
}

async function loadArticles(targetPage = 1) {
  page.value = targetPage;
  loading.value = true;
  try {
    const data = await fetchAdminArticles({
      page: targetPage,
      pageSize: PAGE_SIZE,
      categoryId: categoryId.value ?? 0,
      keyword: keyword.value,
      status: statusFilter.value,
    });
    list.value = data.list ?? [];
    total.value = data.total ?? 0;
  } catch (err) {
    message.error(err.message);
    list.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

function search() {
  loadArticles(1);
  loadStats();
}

function reset() {
  keyword.value = "";
  categoryId.value = null;
  statusFilter.value = null;
  loadArticles(1);
  loadStats();
}

async function loadStats() {
  try {
    const data = await fetchAdminArticleStats();
    stats.value = { ...stats.value, ...data };
  } catch {
    // 统计加载失败不影响文章列表使用
  }
}

async function removeArticle(item) {
  if (deletingId.value) {
    return;
  }
  deletingId.value = item.id;
  try {
    await deleteAdminArticle(item.id);
    message.success("删除成功");
    const nextPage =
      list.value.length === 1 && page.value > 1 ? page.value - 1 : page.value;
    loadArticles(nextPage);
    loadStats();
  } catch (err) {
    message.error(err.message);
  } finally {
    deletingId.value = 0;
  }
}

const columns = [
  { title: "ID", key: "id", width: 70 },
  {
    title: "标题",
    key: "title",
    minWidth: 200,
    ellipsis: { tooltip: true },
    render(row) {
      return row.title || "（无标题草稿）";
    },
  },
  {
    title: "状态",
    key: "status",
    width: 80,
    render(row) {
      const published = row.status === 1;
      return h(
        NTag,
        { type: published ? "success" : "warning", size: "small", bordered: false },
        { default: () => (published ? "已发布" : "草稿") }
      );
    },
  },
  {
    title: "分类",
    key: "category_id",
    width: 150,
    render(row) {
      return categoryNames.value[row.category_id] || "未分类";
    },
  },
  { title: "作者", key: "author", width: 100 },
  { title: "浏览量", key: "view_count", width: 80 },
  {
    title: "创建时间",
    key: "created_at",
    width: 165,
    render: (row) => formatDate(row.created_at),
  },
  {
    title: "操作",
    key: "actions",
    width: 190,
    render(row) {
      const actions = [
        h(
          NButton,
          {
            text: true,
            type: "primary",
            size: "small",
            onClick: () =>
              router.push({
                name: "article-edit",
                params: { id: row.id },
              }),
          },
          { default: () => (row.status === 1 ? "编辑" : "继续编辑") }
        ),
        h(
          NPopconfirm,
          { onPositiveClick: () => removeArticle(row) },
          {
            trigger: () =>
              h(
                NButton,
                {
                  text: true,
                  type: "error",
                  size: "small",
                  loading: deletingId.value === row.id,
                },
                { default: () => "删除" }
              ),
            default: () =>
              `确定删除《${row.title || "（无标题草稿）"}》吗？删除后无法恢复。`,
          }
        ),
      ];
      if (row.status === 1) {
        actions.push(
          h(
            NButton,
            {
              text: true,
              size: "small",
              onClick: () =>
                window.open(
                  `${FRONT_URL}/article/${row.id}`,
                  "_blank",
                  "noopener"
                ),
            },
            { default: () => "查看" }
          )
        );
      }
      return h(
        NSpace,
        { size: 4, align: "center", wrap: false },
        { default: () => actions }
      );
    },
  },
];

onMounted(() => {
  loadArticles(1);
  loadStats();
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
  <n-card title="文章列表">
    <template #header-extra>
      <n-button
        type="primary"
        @click="router.push({ name: 'article-new' })"
      >
        新建文章
      </n-button>
    </template>

    <div class="page-stats">
      <div class="stat-card">
        <span class="stat-label">文章总数</span>
        <strong class="stat-value">{{ stats.total }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">已发布</span>
        <strong class="stat-value success">{{ stats.published }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">草稿</span>
        <strong class="stat-value warning">{{ stats.draft }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">总浏览量</span>
        <strong class="stat-value">{{ stats.view_total }}</strong>
      </div>
    </div>

    <n-space align="center" style="margin-bottom: 16px">
      <n-input
        v-model:value="keyword"
        placeholder="搜索文章标题"
        clearable
        style="width: 240px"
        @keyup.enter="search"
      />
      <n-select
        v-model:value="categoryId"
        :options="categoryOptions"
        placeholder="全部分类"
        clearable
        style="width: 180px"
      />
      <n-select
        v-model:value="statusFilter"
        :options="statusOptions"
        placeholder="全部状态"
        clearable
        style="width: 140px"
      />
      <n-button type="primary" secondary @click="search">查询</n-button>
      <n-button @click="reset">重置</n-button>
    </n-space>

    <n-data-table
      remote
      size="small"
      :columns="columns"
      :data="list"
      :loading="loading"
      :row-key="(row) => row.id"
      :single-line="false"
      :scroll-x="1080"
    />

    <div v-if="total > 0" class="table-footer">
      <n-pagination
        :page="page"
        :page-size="PAGE_SIZE"
        :item-count="total"
        @update:page="loadArticles"
      />
    </div>
  </n-card>
</template>
