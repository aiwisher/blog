<script setup>
import { h, onMounted, ref } from "vue";
import {
  NButton,
  NCard,
  NDataTable,
  NInput,
  NPagination,
  NPopconfirm,
  NSpace,
  useMessage,
} from "naive-ui";
import { deleteAdminComment, fetchAdminComments } from "../../api/comment";

const FRONT_URL = import.meta.env.VITE_FRONT_URL || "http://localhost:5173";
const PAGE_SIZE = 10;

const message = useMessage();

const list = ref([]);
const total = ref(0);
const page = ref(1);
const loading = ref(false);
const deletingId = ref(0);
const keyword = ref("");

function formatDate(value) {
  if (!value) {
    return "-";
  }
  return new Date(value).toLocaleString("zh-CN", { hour12: false });
}

async function loadComments(targetPage = 1) {
  page.value = targetPage;
  loading.value = true;
  try {
    const data = await fetchAdminComments({
      page: targetPage,
      pageSize: PAGE_SIZE,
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
  loadComments(1);
}

function reset() {
  keyword.value = "";
  loadComments(1);
}

async function removeComment(item) {
  if (deletingId.value) {
    return;
  }
  deletingId.value = item.id;
  try {
    await deleteAdminComment(item.id);
    message.success("删除成功");
    const nextPage =
      list.value.length === 1 && page.value > 1 ? page.value - 1 : page.value;
    loadComments(nextPage);
  } catch (err) {
    message.error(err.message);
  } finally {
    deletingId.value = 0;
  }
}

const columns = [
  { title: "ID", key: "id", width: 70 },
  {
    title: "评论内容",
    key: "content",
    minWidth: 300,
    render(row) {
      return h(
        "div",
        {
          style: {
            whiteSpace: "pre-wrap",
            wordBreak: "break-word",
            lineHeight: "1.6",
          },
        },
        row.content
      );
    },
  },
  { title: "评论用户", key: "nickname", width: 130 },
  {
    title: "所属文章",
    key: "article_title",
    minWidth: 200,
    render(row) {
      return h(
        NButton,
        {
          text: true,
          type: "primary",
          size: "small",
          onClick: () =>
            window.open(
              `${FRONT_URL}/article/${row.article_id}`,
              "_blank",
              "noopener"
            ),
        },
        { default: () => row.article_title || `文章 #${row.article_id}` }
      );
    },
  },
  {
    title: "评论时间",
    key: "created_at",
    width: 175,
    render: (row) => formatDate(row.created_at),
  },
  {
    title: "操作",
    key: "actions",
    width: 90,
    render(row) {
      return h(
        NPopconfirm,
        { onPositiveClick: () => removeComment(row) },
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
          default: () => "确定删除这条评论吗？删除后无法恢复。",
        }
      );
    },
  },
];

onMounted(() => {
  loadComments(1);
});
</script>

<template>
  <n-card title="评论列表">
    <n-space align="center" style="margin-bottom: 16px">
      <n-input
        v-model:value="keyword"
        placeholder="搜索评论内容或用户名"
        clearable
        style="width: 260px"
        @keyup.enter="search"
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
      :scroll-x="920"
    />

    <div v-if="total > 0" class="table-footer">
      <n-pagination
        :page="page"
        :page-size="PAGE_SIZE"
        :item-count="total"
        @update:page="loadComments"
      />
    </div>
  </n-card>
</template>
