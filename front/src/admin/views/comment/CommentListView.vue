<script setup>
import { computed, h, onBeforeUnmount, onMounted, ref } from "vue";
import {
  NButton,
  NCard,
  NDataTable,
  NInput,
  NModal,
  NPagination,
  NPopconfirm,
  NRadio,
  NRadioGroup,
  NSelect,
  NSpace,
  NTag,
  useDialog,
  useMessage,
} from "naive-ui";
import {
  batchAdminComments,
  deleteAdminComment,
  fetchAdminCommentStats,
  fetchAdminComments,
  reReviewAdminComment,
  reReviewPendingAdminComments,
  updateAdminCommentReason,
  updateAdminCommentStatus,
} from "../../api/comment";

const FRONT_URL = (import.meta.env.VITE_FRONT_URL || "").replace(/\/+$/, "");
const PAGE_SIZE = 10;
const REVIEW_POLL_INTERVAL = 1500;
const REVIEW_POLL_MAX_TRIES = 20;

const message = useMessage();
const dialog = useDialog();

const list = ref([]);
const total = ref(0);
const page = ref(1);
const loading = ref(false);
const deletingId = ref(0);
const actingKey = ref("");
const keyword = ref("");
const statusFilter = ref(null);
const aiStatusFilter = ref(null);
const stats = ref({
  pending: 0,
  doubtful: 0,
  review_failed: 0,
  reviewed_total: 0,
  passed: 0,
  rejected: 0,
  ai_mode: "deepseek",
});
const reviewModalVisible = ref(false);
const reviewTarget = ref(null);
const reviewMode = ref("ai");
const reviewSubmitting = ref(false);
const actionModalVisible = ref(false);
const actionTarget = ref(null);
const actionStatus = ref(0);
const actionReason = ref("");
const actionSubmitting = ref(false);
const checkedRowKeys = ref([]);
const batchDeleting = ref(false);
const batchModalVisible = ref(false);
const batchAction = ref("approve");
const batchReasonMode = ref("keep");
const batchReason = ref("");
const batchSubmitting = ref(false);
const reviewingIds = ref([]);
const reReviewingPending = ref(false);
let reviewPollTimer = null;
let reviewPollToken = 0;

// 评论状态为待审（status=0）的总数：待审阅 + 审阅存疑 + 审阅失败。
const pendingTotal = computed(
  () => stats.value.pending + stats.value.doubtful + stats.value.review_failed
);

const statusOptions = [
  { label: "待审", value: 0 },
  { label: "已发布", value: 1 },
  { label: "已驳回", value: 2 },
];

const aiStatusOptions = [
  { label: "待审阅", value: 0 },
  { label: "已审阅", value: 1 },
  { label: "审阅存疑", value: 2 },
  { label: "审阅失败", value: 3 },
];

function formatDate(value) {
  if (!value) {
    return "-";
  }
  return new Date(value).toLocaleString("zh-CN", { hour12: false });
}

function renderStatus(row) {
  const map = {
    0: { text: "待审", type: "warning" },
    1: { text: "已发布", type: "success" },
    2: { text: "已驳回", type: "error" },
  };
  const info = map[row.status] || map[0];
  return h(
    NTag,
    { size: "small", type: info.type, bordered: false },
    { default: () => info.text }
  );
}

function renderAI(row) {
  const map = {
    0: { text: "待审阅", type: "info" },
    1: { text: "已审阅", type: "success" },
    2: { text: "审阅存疑", type: "warning" },
    3: { text: "审阅失败", type: "error" },
  };
  const isReviewing =
    reviewingIds.value.includes(row.id) && row.status === 0 && row.ai_status === 0;
  const info = isReviewing
    ? { text: "AI 审阅中", type: "info" }
    : map[row.ai_status] || map[0];
  const children = [
    h(
      NTag,
      { size: "small", type: info.type, bordered: false },
      { default: () => info.text }
    ),
  ];
  if (row.ai_reason) {
    children.push(
      h(
        "div",
        { class: "ai-cell-reason", title: row.ai_reason },
        row.ai_reason
      )
    );
  }
  return h("div", { class: "ai-cell" }, children);
}

function renderActions(row) {
  const buttons = [];
  if (row.status !== 1) {
    buttons.push(
      h(
        NButton,
        {
          text: true,
          type: "success",
          size: "small",
          loading: actingKey.value === `${row.id}:approve`,
          onClick: () => openActionModal(row, 1),
        },
        { default: () => "通过" }
      )
    );
  }
  if (row.status !== 2) {
    buttons.push(
      h(
        NButton,
        {
          text: true,
          type: "warning",
          size: "small",
          loading: actingKey.value === `${row.id}:reject`,
          onClick: () => openActionModal(row, 2),
        },
        { default: () => "驳回" }
      )
    );
  }
  buttons.push(
    h(
      NButton,
      {
        text: true,
        type: "info",
        size: "small",
        onClick: () => openReasonModal(row),
      },
      { default: () => "改理由" }
    )
  );
  buttons.push(
    h(
      NButton,
      {
        text: true,
        type: "primary",
        size: "small",
        loading:
          actingKey.value === `${row.id}:review` ||
          reviewingIds.value.includes(row.id),
        onClick: () => openReview(row),
      },
      { default: () => "重新审阅" }
    )
  );
  buttons.push(
    h(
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
    )
  );
  return h(
    NSpace,
    { size: 4, align: "center", wrap: false },
    { default: () => buttons }
  );
}

const columns = [
  { type: "selection", width: 44 },
  { title: "ID", key: "id", width: 70 },
  {
    title: "评论内容",
    key: "content",
    minWidth: 220,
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
  { title: "评论用户", key: "nickname", width: 120 },
  {
    title: "评论账号",
    key: "account",
    width: 130,
    render: (row) => row.account || String(row.user_id ?? ""),
  },
  {
    title: "所属文章",
    key: "article_title",
    minWidth: 180,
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
    title: "状态",
    key: "status",
    width: 90,
    render: renderStatus,
  },
  {
    title: "AI 审阅",
    key: "ai",
    minWidth: 220,
    render: renderAI,
  },
  {
    title: "评论时间",
    key: "created_at",
    width: 170,
    render: (row) => formatDate(row.created_at),
  },
  {
    title: "操作",
    key: "actions",
    width: 280,
    render: renderActions,
  },
];

async function loadStats() {
  try {
    const data = await fetchAdminCommentStats();
    stats.value = { ...stats.value, ...data };
  } catch {
    // 统计加载失败不影响评论列表使用
  }
}

async function loadComments(
  targetPage = 1,
  { keepSelection = false, silent = false } = {}
) {
  page.value = targetPage;
  if (!keepSelection) {
    checkedRowKeys.value = [];
  }
  if (!silent) {
    loading.value = true;
  }
  try {
    const data = await fetchAdminComments({
      page: targetPage,
      pageSize: PAGE_SIZE,
      keyword: keyword.value,
      status: statusFilter.value,
      aiStatus: aiStatusFilter.value,
    });
    list.value = data.list ?? [];
    total.value = data.total ?? 0;
  } catch (err) {
    if (!silent) {
      message.error(err.message);
      list.value = [];
      total.value = 0;
    }
  } finally {
    if (!silent) {
      loading.value = false;
    }
  }
}

function search() {
  loadComments(1);
  loadStats();
}

function reset() {
  keyword.value = "";
  statusFilter.value = null;
  aiStatusFilter.value = null;
  loadComments(1);
  loadStats();
}

async function refreshAfterAction(keepSelection = false, silent = false) {
  const nextPage =
    list.value.length === 1 && page.value > 1 ? page.value - 1 : page.value;
  await Promise.all([
    loadComments(nextPage, { keepSelection, silent }),
    loadStats(),
  ]);
}

function stopReviewPolling() {
  reviewPollToken += 1;
  if (reviewPollTimer) {
    clearTimeout(reviewPollTimer);
    reviewPollTimer = null;
  }
}

// AI 审阅在后台异步执行，提交后轮询列表与统计，直到评论都离开待审/待审阅或超时。
function startReviewPolling(commentIds) {
  stopReviewPolling();
  const ids = Array.isArray(commentIds) ? commentIds : [commentIds];
  if (!ids.length) {
    return;
  }
  const token = reviewPollToken;
  const maxTries = Math.max(
    REVIEW_POLL_MAX_TRIES,
    Math.ceil(ids.length / 2) + 10
  );
  reviewingIds.value = [...ids];
  let tries = 0;
  const poll = async () => {
    if (token !== reviewPollToken) {
      return;
    }
    tries += 1;
    await refreshAfterAction(true, true);
    if (token !== reviewPollToken) {
      return;
    }
    const unfinished = ids.filter((id) => {
      const row = list.value.find((item) => item.id === id);
      return row && row.status === 0 && row.ai_status === 0;
    });
    reviewingIds.value = [...unfinished];
    if (unfinished.length && tries < maxTries) {
      reviewPollTimer = setTimeout(poll, REVIEW_POLL_INTERVAL);
      return;
    }
    stopReviewPolling();
    if (unfinished.length) {
      message.warning(
        ids.length > 1
          ? "部分评论 AI 审阅超时，请稍后刷新查看结果"
          : "AI 审阅超时，请稍后刷新查看结果"
      );
      return;
    }
    if (ids.length > 1) {
      message.success(`AI 审阅完成，已更新 ${ids.length} 条评论`);
      return;
    }
    const row = list.value.find((item) => item.id === ids[0]);
    if (!row) {
      message.success("AI 审阅已完成");
    } else if (row.status === 1) {
      message.success("AI 审阅完成：评论已通过");
    } else if (row.status === 2) {
      message.warning("AI 审阅完成：评论已驳回");
    } else {
      message.info("AI 审阅完成，请人工复核");
    }
  };
  reviewPollTimer = setTimeout(poll, 600);
}

function openActionModal(row, status) {
  actionTarget.value = row;
  actionStatus.value = status;
  if (row.ai_reason) {
    actionReason.value = row.ai_reason;
  } else {
    actionReason.value =
      status === 1 ? "管理员人工审核：通过" : "管理员人工审核：驳回";
  }
  actionModalVisible.value = true;
}

function openReasonModal(row) {
  actionTarget.value = row;
  actionStatus.value = 0;
  actionReason.value = row.ai_reason || "";
  actionModalVisible.value = true;
}

async function confirmAction() {
  if (actionSubmitting.value || !actionTarget.value) {
    return;
  }
  const target = actionTarget.value;
  const reason = actionReason.value.trim();
  if (actionStatus.value === 0 && !reason) {
    message.warning("请输入审核理由");
    return;
  }
  actionSubmitting.value = true;
  try {
    if (actionStatus.value === 0) {
      await updateAdminCommentReason(target.id, reason);
      message.success("修改审核理由成功");
    } else {
      actingKey.value = `${target.id}:${
        actionStatus.value === 1 ? "approve" : "reject"
      }`;
      await updateAdminCommentStatus(target.id, actionStatus.value, reason);
      message.success(
        actionStatus.value === 1 ? "评论已通过" : "评论已驳回"
      );
    }
    actionModalVisible.value = false;
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message);
  } finally {
    actionSubmitting.value = false;
    actingKey.value = "";
  }
}

function openReview(row) {
  reviewTarget.value = row;
  reviewMode.value = "ai";
  reviewModalVisible.value = true;
}

async function confirmReview() {
  if (reviewSubmitting.value || !reviewTarget.value) {
    return;
  }
  const target = reviewTarget.value;
  const mode = reviewMode.value;
  reviewSubmitting.value = true;
  actingKey.value = `${target.id}:review`;
  const isAI = mode === "ai";
  try {
    await reReviewAdminComment(target.id, mode);
    reviewModalVisible.value = false;
    if (isAI) {
      reviewingIds.value = [...reviewingIds.value, target.id];
      message.success("已提交 AI 审阅，正在审阅中...");
    } else {
      message.success("已转入人工审阅");
    }
    await refreshAfterAction();
    if (isAI) {
      startReviewPolling([target.id]);
    }
  } catch (err) {
    message.error(err.message);
  } finally {
    reviewSubmitting.value = false;
    actingKey.value = "";
  }
}

function onReReviewPending() {
  if (reReviewingPending.value) {
    return;
  }
  const count = pendingTotal.value;
  if (!count) {
    message.info("当前没有待审核的评论");
    return;
  }
  dialog.warning({
    title: "AI 一键重新审核",
    content: `将把 ${count} 条待审核评论全部重置并提交 AI 重新审阅，是否继续？`,
    positiveText: "开始审核",
    negativeText: "取消",
    maskClosable: false,
    onPositiveClick: () => {
      submitPendingReview();
    },
  });
}

async function submitPendingReview() {
  if (reReviewingPending.value) {
    return;
  }
  reReviewingPending.value = true;
  try {
    const data = await reReviewPendingAdminComments();
    const ids = data?.ids ?? [];
    const count = data?.count ?? ids.length;
    if (!count) {
      message.info("当前没有待审核的评论");
      await refreshAfterAction();
      return;
    }
    message.success(`已提交 ${count} 条评论进行 AI 审阅，正在审阅中...`);
    reviewingIds.value = [...new Set([...reviewingIds.value, ...ids])];
    await refreshAfterAction(true);
    startReviewPolling(ids);
  } catch (err) {
    message.error(err.message);
  } finally {
    reReviewingPending.value = false;
  }
}

function clearSelection() {
  checkedRowKeys.value = [];
}

function openBatchModal(action) {
  if (!checkedRowKeys.value.length) {
    return;
  }
  batchAction.value = action;
  batchReasonMode.value = "keep";
  batchReason.value = "";
  batchModalVisible.value = true;
}

async function confirmBatch() {
  if (batchSubmitting.value || !checkedRowKeys.value.length) {
    return;
  }
  const reason = batchReason.value.trim();
  if (batchReasonMode.value === "custom" && !reason) {
    message.warning("请输入审核理由");
    return;
  }
  batchSubmitting.value = true;
  try {
    const data = await batchAdminComments({
      ids: checkedRowKeys.value,
      action: batchAction.value,
      reason: batchReasonMode.value === "custom" ? reason : "",
    });
    const count = data?.count ?? checkedRowKeys.value.length;
    message.success(
      `${batchAction.value === "approve" ? "已通过" : "已驳回"} ${count} 条评论`
    );
    batchModalVisible.value = false;
    checkedRowKeys.value = [];
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message);
  } finally {
    batchSubmitting.value = false;
  }
}

async function confirmBatchDelete() {
  if (batchDeleting.value || !checkedRowKeys.value.length) {
    return;
  }
  batchDeleting.value = true;
  try {
    const count = checkedRowKeys.value.length;
    const data = await batchAdminComments({
      ids: checkedRowKeys.value,
      action: "delete",
    });
    message.success(`已删除 ${data?.count ?? count} 条评论`);
    checkedRowKeys.value = [];
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message);
  } finally {
    batchDeleting.value = false;
  }
}

async function removeComment(item) {
  if (deletingId.value) {
    return;
  }
  deletingId.value = item.id;
  try {
    await deleteAdminComment(item.id);
    message.success("删除成功");
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message);
  } finally {
    deletingId.value = 0;
  }
}

onMounted(() => {
  loadComments(1);
  loadStats();
});

onBeforeUnmount(() => {
  stopReviewPolling();
});
</script>

<template>
  <n-card title="评论列表">
    <template #header-extra>
      <n-button
        type="primary"
        :loading="reReviewingPending"
        :disabled="reReviewingPending || pendingTotal === 0"
        @click="onReReviewPending"
      >
        AI 一键重新审核待审评论
        <template v-if="pendingTotal > 0">（{{ pendingTotal }}）</template>
      </n-button>
    </template>

    <div class="page-stats">
      <div class="stat-card">
        <span class="stat-label">待审阅评论</span>
        <strong class="stat-value warning">{{ stats.pending }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">审阅存疑</span>
        <strong class="stat-value warning">{{ stats.doubtful }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">审阅失败</span>
        <strong class="stat-value danger">{{ stats.review_failed }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">审核总数</span>
        <strong class="stat-value">{{ stats.reviewed_total }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">审核通过</span>
        <strong class="stat-value success">{{ stats.passed }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">审核驳回</span>
        <strong class="stat-value danger">{{ stats.rejected }}</strong>
      </div>
      <div class="stat-card ai-mode">
        <span class="stat-label">审阅模式</span>
        <n-tag
          size="small"
          :type="stats.ai_mode === 'deepseek' ? 'success' : 'warning'"
          :bordered="false"
        >
          {{ stats.ai_mode === "deepseek" ? "DeepSeek" : stats.ai_mode }}
        </n-tag>
      </div>
    </div>

    <n-space align="center" style="margin-bottom: 16px">
      <n-input
        v-model:value="keyword"
        placeholder="搜索评论内容、用户名或账号"
        clearable
        style="width: 240px"
        @keyup.enter="search"
      />
      <n-select
        v-model:value="statusFilter"
        :options="statusOptions"
        placeholder="评论状态"
        clearable
        style="width: 140px"
      />
      <n-select
        v-model:value="aiStatusFilter"
        :options="aiStatusOptions"
        placeholder="AI 审阅状态"
        clearable
        style="width: 150px"
      />
      <n-button type="primary" secondary @click="search">查询</n-button>
      <n-button @click="reset">重置</n-button>
    </n-space>

    <div v-if="checkedRowKeys.length" class="batch-bar">
      <span class="batch-count">已选择 {{ checkedRowKeys.length }} 条</span>
      <n-space align="center">
        <n-button
          size="small"
          type="success"
          secondary
          @click="openBatchModal('approve')"
        >
          批量通过
        </n-button>
        <n-button
          size="small"
          type="warning"
          secondary
          @click="openBatchModal('reject')"
        >
          批量驳回
        </n-button>
        <n-popconfirm @positive-click="confirmBatchDelete">
          <template #trigger>
            <n-button
              size="small"
              type="error"
              secondary
              :loading="batchDeleting"
            >
              批量删除
            </n-button>
          </template>
          确定删除选中的 {{ checkedRowKeys.length }} 条评论吗？删除后无法恢复。
        </n-popconfirm>
        <n-button size="small" quaternary @click="clearSelection">
          清空选择
        </n-button>
      </n-space>
    </div>

    <n-data-table
      remote
      size="small"
      :columns="columns"
      :data="list"
      :loading="loading"
      :row-key="(row) => row.id"
      v-model:checked-row-keys="checkedRowKeys"
      :single-line="false"
      :scroll-x="1560"
    />

    <div v-if="total > 0" class="table-footer">
      <n-pagination
        :page="page"
        :page-size="PAGE_SIZE"
        :item-count="total"
        @update:page="loadComments"
      />
    </div>

    <n-modal
      v-model:show="reviewModalVisible"
      preset="card"
      title="重新审阅评论"
      style="width: 520px"
      :mask-closable="false"
    >
      <template v-if="reviewTarget">
        <p class="review-target-label">评论内容</p>
        <div class="review-target-content">{{ reviewTarget.content }}</div>
      </template>
      <div class="review-mode">
        <p class="review-target-label">审阅方式</p>
        <n-radio-group v-model:value="reviewMode">
          <n-space vertical>
            <n-radio value="ai">
              AI 重新审阅：重置为待审并再次调用 AI 判定
            </n-radio>
            <n-radio value="manual">
              人工审阅：不调用 AI，转为待审状态由管理员通过或驳回
            </n-radio>
          </n-space>
        </n-radio-group>
      </div>
      <template #footer>
        <n-space justify="end">
          <n-button @click="reviewModalVisible = false">取消</n-button>
          <n-button
            type="primary"
            :loading="reviewSubmitting"
            @click="confirmReview"
          >
            确定
          </n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal
      v-model:show="actionModalVisible"
      preset="card"
      :title="
        actionStatus === 0
          ? '修改审核理由'
          : actionStatus === 1
            ? '通过评论'
            : '驳回评论'
      "
      style="width: 520px"
      :mask-closable="false"
    >
      <template v-if="actionTarget">
        <p class="review-target-label">评论内容</p>
        <div class="review-target-content">{{ actionTarget.content }}</div>
        <p class="review-target-label" style="margin-top: 14px">
          {{ actionStatus === 0 ? "审核理由" : "审核理由（可修改上一次的理由）" }}
        </p>
        <n-input
          v-model:value="actionReason"
          type="textarea"
          placeholder="请输入审核理由"
          :maxlength="500"
          show-count
          :autosize="{ minRows: 3, maxRows: 8 }"
        />
      </template>
      <template #footer>
        <n-space justify="end">
          <n-button @click="actionModalVisible = false">取消</n-button>
          <n-button
            type="primary"
            :loading="actionSubmitting"
            @click="confirmAction"
          >
            确定
          </n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal
      v-model:show="batchModalVisible"
      preset="card"
      :title="batchAction === 'approve' ? '批量通过评论' : '批量驳回评论'"
      style="width: 520px"
      :mask-closable="false"
    >
      <p class="review-target-label">
        已选择 {{ checkedRowKeys.length }} 条评论
      </p>
      <n-radio-group v-model:value="batchReasonMode">
        <n-space vertical>
          <n-radio value="keep">
            沿用上一次的审核理由（没有理由时补充默认人工审核说明）
          </n-radio>
          <n-radio value="custom">统一重写审核理由</n-radio>
        </n-space>
      </n-radio-group>
      <n-input
        v-if="batchReasonMode === 'custom'"
        v-model:value="batchReason"
        type="textarea"
        placeholder="请输入统一的审核理由"
        :maxlength="500"
        show-count
        :autosize="{ minRows: 3, maxRows: 8 }"
        style="margin-top: 12px"
      />
      <template #footer>
        <n-space justify="end">
          <n-button @click="batchModalVisible = false">取消</n-button>
          <n-button
            type="primary"
            :loading="batchSubmitting"
            @click="confirmBatch"
          >
            确定
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </n-card>
</template>

<style scoped>
.stat-card.ai-mode {
  justify-content: space-between;
  align-items: flex-start;
}

.ai-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
}

.ai-cell-reason {
  color: #7a6078;
  font-size: 12px;
  line-height: 1.5;
  word-break: break-word;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.review-target-label {
  margin: 0 0 6px;
  color: #7a6078;
  font-size: 12px;
}

.review-target-content {
  max-height: 120px;
  overflow-y: auto;
  padding: 10px 12px;
  border-radius: 8px;
  background: #fff7fb;
  border: 1px solid #f6d3e3;
  color: #2a1b2e;
  font-size: 13px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}

.review-mode {
  margin-top: 14px;
}

.batch-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 12px;
  padding: 10px 14px;
  border-radius: 8px;
  background: #ffe2ee;
  border: 1px solid #f6cfe0;
}

.batch-count {
  color: #dd4a86;
  font-size: 13px;
  font-weight: 600;
}
</style>
