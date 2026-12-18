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
  useMessage,
} from "naive-ui";
import { deleteAdminArticle, fetchAdminArticles } from "../../api/article";
import { fetchCategories } from "../../api/category";
import { buildCategoryOptions } from "../../utils/category";

const FRONT_URL = import.meta.env.VITE_FRONT_URL || "http://localhost:5173";
const PAGE_SIZE = 10;

const router = useRouter();
const message = useMessage();

const list = ref([]);
const total = ref(0);
const page = ref(1);
const loading = ref(false);
const deletingId = ref(0);

const keyword = ref("");
const categoryId = ref(null);
const categories = ref([]);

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
}

function reset() {
  keyword.value = "";
  categoryId.value = null;
  loadArticles(1);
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
  } catch (err) {
    message.error(err.message);
  } finally {
    deletingId.value = 0;
  }
}

const columns = [
  { title: "ID", key: "id", width: 70 },
  { title: "标题", key: "title", minWidth: 220, ellipsis: { tooltip: true } },
  {
    title: "分类",
    key: "category_ids",
    width: 180,
    render(row) {
      const names = (row.category_ids ?? [])
        .map((id) => categoryNames.value[id] || `#${id}`)
        .join("、");
      return names || "-";
    },
  },
  { title: "作者", key: "author", width: 110 },
  { title: "浏览量", key: "view_count", width: 90 },
  {
    title: "创建时间",
    key: "created_at",
    width: 175,
    render: (row) => formatDate(row.created_at),
  },
  {
    title: "操作",
    key: "actions",
    width: 200,
    render(row) {
      return h(
        NSpace,
        { size: 4, align: "center" },
        {
          default: () => [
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
              { default: () => "编辑" }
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
                  `确定删除《${row.title}》吗？删除后无法恢复。`,
              }
            ),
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
            ),
          ],
        }
      );
    },
  },
];

onMounted(() => {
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
  <n-card title="文章列表">
    <template #header-extra>
      <n-button
        type="primary"
        @click="router.push({ name: 'article-new' })"
      >
        新建文章
      </n-button>
    </template>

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
