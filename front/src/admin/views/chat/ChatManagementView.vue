<script setup>
import { h, onBeforeUnmount, onMounted, reactive, ref } from "vue";
import {
  NButton,
  NCard,
  NDataTable,
  NInput,
  NInputNumber,
  NModal,
  NPagination,
  NPopconfirm,
  NRadio,
  NRadioGroup,
  NSelect,
  NSpace,
  NStatistic,
  NSwitch,
  NTabPane,
  NTabs,
  NTag,
  useMessage,
} from "naive-ui";
import {
  banChatUser,
  deleteAdminChatMessage,
  fetchAdminChatBanList,
  fetchAdminChatMessages,
  fetchAdminChatMuted,
  fetchAdminChatOnline,
  fetchAdminChatReports,
  fetchAdminChatSettings,
  fetchAdminChatStats,
  fetchAdminChatUserComments,
  fetchAdminChatUsers,
  handleAdminChatReport,
  kickChatUser,
  muteChatUser,
  setAdminGlobalMute,
  unbanChatUser,
  unmuteChatUser,
} from "../../api/chat";
import { siteConfig } from "../../utils/siteConfig";

const MSG_PAGE_SIZE = 10;
const USERS_PAGE_SIZE = 10;
const ONLINE_POLL_INTERVAL = 5000;
const FRONT_URL = (import.meta.env.VITE_FRONT_URL || "").replace(/\/+$/, "");

const message = useMessage();

const activeTab = ref("online");
const onlineUsers = ref([]);
const onlineLoading = ref(false);
const globalMuted = ref(false);
const globalMuteLoading = ref(false);
let onlineTimer = null;
const stats = reactive({
  online_count: 0,
  online_connections: 0,
  total_messages: 0,
  today_messages: 0,
  normal_messages: 0,
  deleted_messages: 0,
  total_reports: 0,
  pending_reports: 0,
  muted_users: 0,
  banned_users: 0,
});

const reports = ref([]);
const reportsLoading = ref(false);
const reportStatus = ref(-1);
const reportStatusOptions = [
  { label: "全部工单", value: -1 },
  { label: "待处理", value: 0 },
  { label: "已处置", value: 1 },
  { label: "已驳回", value: 2 },
];

const msgList = ref([]);
const msgTotal = ref(0);
const msgPage = ref(1);
const msgLoading = ref(false);
const keyword = ref("");
const msgStatus = ref(-1);
const msgStatusOptions = [
  { label: "全部消息", value: -1 },
  { label: "正常", value: 1 },
  { label: "已删除", value: 0 },
];

const acting = ref("");
const usersList = ref([]);
const usersTotal = ref(0);
const usersPage = ref(1);
const usersLoading = ref(false);
const userKeyword = ref("");
const userStatus = ref(-1);
const userStatusOptions = [
  { label: "全部状态", value: -1 },
  { label: "正常", value: 0 },
  { label: "禁言中", value: 1 },
  { label: "封禁中", value: 2 },
];
const banList = ref([]);
const banListLoading = ref(false);
const mutedList = ref([]);
const mutedLoading = ref(false);
const muteModal = reactive({
  visible: false,
  userId: 0,
  username: "",
  minutes: 60,
  reportId: null,
  submitting: false,
});
const banModal = reactive({
  visible: false,
  userId: 0,
  username: "",
  mode: "temporary",
  hours: 24,
  reason: "",
  submitting: false,
});
const userMsgModal = reactive({
  visible: false,
  userId: 0,
  username: "",
  loading: false,
  list: [],
  total: 0,
});
const userCommentsModal = reactive({
  visible: false,
  userId: 0,
  username: "",
  loading: false,
  list: [],
  total: 0,
});

function formatDate(value) {
  if (!value) {
    return "-";
  }
  return new Date(value).toLocaleString("zh-CN", { hour12: false });
}

function renderContent(content) {
  return h(
    "div",
    {
      style: {
        whiteSpace: "pre-wrap",
        wordBreak: "break-word",
        lineHeight: "1.6",
      },
    },
    content
  );
}

function renderUser(username, userId) {
  return h("div", [
    h("div", username || "未知用户"),
    h(
      "div",
      { style: { color: "#999", fontSize: "12px" } },
      `ID: ${userId}`
    ),
  ]);
}

function formatRemaining(value) {
  if (!value) {
    return "-";
  }
  const end = new Date(value).getTime();
  if (Number.isNaN(end)) {
    return "-";
  }
  const diff = end - Date.now();
  if (diff <= 0) {
    return "已到期";
  }
  const totalMinutes = Math.ceil(diff / 60000);
  const days = Math.floor(totalMinutes / 1440);
  const hours = Math.floor((totalMinutes % 1440) / 60);
  const minutes = totalMinutes % 60;
  const parts = [];
  if (days > 0) parts.push(`${days} 天`);
  if (hours > 0) parts.push(`${hours} 小时`);
  if (minutes > 0 && days === 0) parts.push(`${minutes} 分钟`);
  return parts.join(" ") || "1 分钟内";
}

function renderReportStatus(row) {
  const map = {
    0: { text: "待处理", type: "warning" },
    1: { text: "已处置", type: "success" },
    2: { text: "已驳回", type: "default" },
  };
  const info = map[row.status] || map[0];
  return h(
    NTag,
    { size: "small", type: info.type, bordered: false },
    { default: () => info.text }
  );
}

function renderMessageStatus(row) {
  const deleted = row.status === 0;
  return h(
    NTag,
    { size: "small", type: deleted ? "error" : "success", bordered: false },
    { default: () => (deleted ? "已删除" : "正常") }
  );
}

function openMuteModal({ userId, username, reportId = null }) {
  if (!userId || userId <= 0) {
    message.warning("无法识别该消息的作者");
    return;
  }
  muteModal.userId = userId;
  muteModal.username = username || "";
  muteModal.reportId = reportId;
  muteModal.minutes = 60;
  muteModal.submitting = false;
  muteModal.visible = true;
}

function openBanModal({ userId, username }) {
  if (!userId || userId <= 0) {
    message.warning("无法识别该消息的作者");
    return;
  }
  banModal.userId = userId;
  banModal.username = username || "";
  banModal.mode = "temporary";
  banModal.hours = 24;
  banModal.reason = "";
  banModal.submitting = false;
  banModal.visible = true;
}

function renderReportActions(row) {
  if (row.status !== 0) {
    return h("span", { style: { color: "#999" } }, "-");
  }
  const buttons = [
    h(
      NPopconfirm,
      {
        onPositiveClick: () => deleteReportMessage(row),
      },
      {
        trigger: () =>
          h(
            NButton,
            {
              text: true,
              type: "error",
              size: "small",
              loading: acting.value === `report-delete-${row.id}`,
            },
            { default: () => "删除消息" }
          ),
        default: () => "确定删除这条消息并完成举报处置吗？",
      }
    ),
    h(
      NButton,
      {
        text: true,
        type: "warning",
        size: "small",
        disabled: row.message_user_id <= 0,
        onClick: () =>
          openMuteModal({
            userId: row.message_user_id,
            username: row.message_username,
            reportId: row.id,
          }),
      },
      { default: () => "禁言" }
    ),
    h(
      NPopconfirm,
      {
        onPositiveClick: () => dismissReport(row),
      },
      {
        trigger: () =>
          h(
            NButton,
            {
              text: true,
              type: "primary",
              size: "small",
              loading: acting.value === `report-dismiss-${row.id}`,
            },
            { default: () => "驳回" }
          ),
        default: () => "确定驳回这条举报吗？",
      }
    ),
  ];
  return h(
    NSpace,
    { size: 8, align: "center", wrap: true },
    { default: () => buttons }
  );
}

const reportColumns = [
  { title: "ID", key: "id", width: 70 },
  { title: "举报人ID", key: "reporter_id", width: 120 },
  {
    title: "被举报消息",
    key: "message_content",
    minWidth: 240,
    render: (row) =>
      h("div", [
        renderContent(row.message_content || "（消息已不存在）"),
        row.message_status === 0
          ? h(
              NTag,
              { size: "tiny", type: "error", bordered: false },
              { default: () => "已删除" }
            )
          : null,
      ]),
  },
  {
    title: "消息作者",
    key: "message_username",
    minWidth: 130,
    render: (row) => renderUser(row.message_username, row.message_user_id),
  },
  {
    title: "举报理由",
    key: "reason",
    minWidth: 180,
    render: (row) => renderContent(row.reason),
  },
  {
    title: "状态",
    key: "status",
    width: 90,
    render: renderReportStatus,
  },
  {
    title: "举报时间",
    key: "created_at",
    width: 170,
    render: (row) => formatDate(row.created_at),
  },
  {
    title: "处置时间",
    key: "handled_at",
    width: 170,
    render: (row) => formatDate(row.handled_at),
  },
  {
    title: "操作",
    key: "actions",
    width: 230,
    render: renderReportActions,
  },
];

function renderMessageActions(row) {
  const buttons = [];
  if (row.status === 1) {
    buttons.push(
      h(
        NPopconfirm,
        { onPositiveClick: () => deleteMessage(row) },
        {
          trigger: () =>
            h(
              NButton,
              {
                text: true,
                type: "error",
                size: "small",
                loading: acting.value === `msg-delete-${row.id}`,
              },
              { default: () => "删除" }
            ),
          default: () => "确定删除这条消息吗？删除后在线用户会立即看不到该消息。",
        }
      )
    );
  }
  buttons.push(
    h(
      NButton,
      {
        text: true,
        type: "warning",
        size: "small",
        onClick: () =>
          openMuteModal({ userId: row.user_id, username: row.username }),
      },
      { default: () => "禁言" }
    )
  );
  buttons.push(
    h(
      NPopconfirm,
      { onPositiveClick: () => kickUser(row) },
      {
        trigger: () =>
          h(
            NButton,
            {
              text: true,
              type: "info",
              size: "small",
              loading: acting.value === `msg-kick-${row.id}`,
            },
            { default: () => "踢下线" }
          ),
        default: () => `确定把用户 ${row.username} 踢下线吗？`,
      }
    )
  );
  buttons.push(
    h(
      NButton,
      {
        text: true,
        type: "error",
        size: "small",
        onClick: () => openBanModal({ userId: row.user_id, username: row.username }),
      },
      { default: () => "封禁" }
    )
  );
  return h(
    NSpace,
    { size: 8, align: "center", wrap: true },
    { default: () => buttons }
  );
}

const messageColumns = [
  { title: "ID", key: "id", width: 80 },
  {
    title: "发送者",
    key: "username",
    minWidth: 140,
    render: (row) => renderUser(row.username, row.user_id),
  },
  {
    title: "内容",
    key: "content",
    minWidth: 260,
    render: (row) => renderContent(row.content),
  },
  {
    title: "状态",
    key: "status",
    width: 90,
    render: renderMessageStatus,
  },
  {
    title: "IP归属地",
    key: "ip_region",
    width: 110,
    render: (row) => row.ip_region || "-",
  },
  {
    title: "发送时间",
    key: "created_at",
    width: 170,
    render: (row) => formatDate(row.created_at),
  },
  {
    title: "操作",
    key: "actions",
    width: 240,
    render: renderMessageActions,
  },
];

function renderBanType(row) {
  const permanent = Boolean(row.banned_forever);
  return h(
    NTag,
    { size: "small", type: permanent ? "error" : "warning", bordered: false },
    { default: () => (permanent ? "永久封禁" : "限时封禁") }
  );
}

function isRowMuted(row) {
  return Boolean(row.muted_until && new Date(row.muted_until).getTime() > Date.now());
}

function renderOnlineStatus(row) {
  if (!isRowMuted(row)) {
    return h(
      NTag,
      { size: "small", type: "success", bordered: false },
      { default: () => "正常" }
    );
  }
  return h("div", { style: { display: "flex", alignItems: "center", gap: "8px" } }, [
    h(
      NTag,
      { size: "small", type: "warning", bordered: false },
      { default: () => "禁言中" }
    ),
    h(
      "span",
      { style: { color: "#999", fontSize: "12px" } },
      `剩余 ${formatRemaining(row.muted_until)}`
    ),
  ]);
}

function renderOnlineActions(row) {
  const muted = isRowMuted(row);
  const buttons = [
    h(
      NButton,
      {
        text: true,
        type: "primary",
        size: "small",
        onClick: () => openUserMessages(row),
      },
      { default: () => "查看发言" }
    ),
    muted
      ? h(
          NButton,
          {
            text: true,
            type: "success",
            size: "small",
            loading: acting.value === `mute-unmute-${row.user_id}`,
            onClick: () => unmuteUser(row),
          },
          { default: () => "解除禁言" }
        )
      : h(
          NButton,
          {
            text: true,
            type: "warning",
            size: "small",
            onClick: () =>
              openMuteModal({ userId: row.user_id, username: row.username }),
          },
          { default: () => "禁言" }
        ),
    h(
      NPopconfirm,
      { onPositiveClick: () => kickOnlineUser(row) },
      {
        trigger: () =>
          h(
            NButton,
            {
              text: true,
              type: "info",
              size: "small",
              loading: acting.value === `online-kick-${row.user_id}`,
            },
            { default: () => "踢下线" }
          ),
        default: () => `确定把用户 ${row.username} 踢下线吗？`,
      }
    ),
    h(
      NButton,
      {
        text: true,
        type: "error",
        size: "small",
        onClick: () =>
          openBanModal({ userId: row.user_id, username: row.username }),
      },
      { default: () => "封禁" }
    ),
  ];
  return h(
    NSpace,
    { size: 8, align: "center", wrap: true },
    { default: () => buttons }
  );
}

const onlineColumns = [
  {
    title: "用户",
    key: "username",
    minWidth: 160,
    render: (row) => renderUser(row.username, row.user_id),
  },
  {
    title: "状态",
    key: "status",
    width: 170,
    render: renderOnlineStatus,
  },
  {
    title: "在线连接数",
    key: "connections",
    width: 110,
    render: (row) => `${row.connections} 个连接`,
  },
  {
    title: "上线时间",
    key: "connected_at",
    width: 180,
    render: (row) => formatDate(row.connected_at),
  },
  {
    title: "操作",
    key: "actions",
    width: 310,
    render: renderOnlineActions,
  },
];

function renderMutedActions(row) {
  return h(
    NButton,
    {
      text: true,
      type: "success",
      size: "small",
      loading: acting.value === `mute-unmute-${row.user_id}`,
      onClick: () => unmuteUser(row),
    },
    { default: () => "解除禁言" }
  );
}

const mutedColumns = [
  {
    title: "用户",
    key: "username",
    minWidth: 160,
    render: (row) => renderUser(row.username, row.user_id),
  },
  {
    title: "禁言到期时间",
    key: "muted_until",
    width: 180,
    render: (row) => formatDate(row.muted_until),
  },
  {
    title: "剩余时间",
    key: "remaining",
    width: 140,
    render: (row) => formatRemaining(row.muted_until),
  },
  {
    title: "操作",
    key: "actions",
    width: 120,
    render: renderMutedActions,
  },
];

function isRowBanned(row) {
  return Boolean(
    row.banned_forever ||
      (row.banned_until && new Date(row.banned_until).getTime() > Date.now())
  );
}

function renderUserAccount(row) {
  return h("div", [
    h("div", row.username || "未命名用户"),
    h(
      "div",
      { style: { color: "#999", fontSize: "12px" } },
      `ID: ${row.user_id}${row.email ? ` · ${row.email}` : ""}`
    ),
  ]);
}

function renderUserRole(row) {
  const isAdmin = row.role === 1;
  return h(
    NTag,
    { size: "small", type: isAdmin ? "info" : "default", bordered: false },
    { default: () => (isAdmin ? "管理员" : "普通用户") }
  );
}

function renderUserStatus(row) {
  if (isRowBanned(row)) {
    if (row.banned_forever) {
      return h(
        NTag,
        { size: "small", type: "error", bordered: false },
        { default: () => "永久封禁" }
      );
    }
    return h("div", { style: { display: "flex", alignItems: "center", gap: "8px", flexWrap: "wrap" } }, [
      h(
        NTag,
        { size: "small", type: "error", bordered: false },
        { default: () => "限时封禁" }
      ),
      h(
        "span",
        { style: { color: "#999", fontSize: "12px" } },
        `剩余 ${formatRemaining(row.banned_until)}`
      ),
    ]);
  }
  if (isRowMuted(row)) {
    return h("div", { style: { display: "flex", alignItems: "center", gap: "8px", flexWrap: "wrap" } }, [
      h(
        NTag,
        { size: "small", type: "warning", bordered: false },
        { default: () => "禁言中" }
      ),
      h(
        "span",
        { style: { color: "#999", fontSize: "12px" } },
        `剩余 ${formatRemaining(row.muted_until)}`
      ),
    ]);
  }
  return h(
    NTag,
    { size: "small", type: "success", bordered: false },
    { default: () => "正常" }
  );
}

function renderUserActions(row) {
  const buttons = [
    h(
      NButton,
      {
        text: true,
        type: "primary",
        size: "small",
        onClick: () => openUserMessages(row),
      },
      { default: () => "查看发言" }
    ),
    h(
      NButton,
      {
        text: true,
        type: "info",
        size: "small",
        onClick: () => openUserComments(row),
      },
      { default: () => "查看评论" }
    ),
  ];
  if (row.role !== 1) {
    const banned = isRowBanned(row);
    if (banned) {
      buttons.push(
        h(
          NButton,
          {
            text: true,
            type: "success",
            size: "small",
            loading: acting.value === `ban-unban-${row.user_id}`,
            onClick: () => unbanUser(row),
          },
          { default: () => "解除封禁" }
        )
      );
    } else {
      if (isRowMuted(row)) {
        buttons.push(
          h(
            NButton,
            {
              text: true,
              type: "success",
              size: "small",
              loading: acting.value === `mute-unmute-${row.user_id}`,
              onClick: () => unmuteUser(row),
            },
            { default: () => "解除禁言" }
          )
        );
      } else {
        buttons.push(
          h(
            NButton,
            {
              text: true,
              type: "warning",
              size: "small",
              onClick: () =>
                openMuteModal({ userId: row.user_id, username: row.username }),
            },
            { default: () => "禁言" }
          )
        );
      }
      buttons.push(
        h(
          NButton,
          {
            text: true,
            type: "error",
            size: "small",
            onClick: () =>
              openBanModal({ userId: row.user_id, username: row.username }),
          },
          { default: () => "封禁" }
        )
      );
    }
  }
  return h(
    NSpace,
    { size: 8, align: "center", wrap: true },
    { default: () => buttons }
  );
}

const userColumns = [
  {
    title: "用户",
    key: "username",
    minWidth: 220,
    render: renderUserAccount,
  },
  {
    title: "角色",
    key: "role",
    width: 100,
    render: renderUserRole,
  },
  {
    title: "状态",
    key: "status",
    width: 190,
    render: renderUserStatus,
  },
  {
    title: "注册时间",
    key: "created_at",
    width: 170,
    render: (row) => formatDate(row.created_at),
  },
  {
    title: "操作",
    key: "actions",
    width: 280,
    render: renderUserActions,
  },
];

function renderBanActions(row) {
  return h(
    NPopconfirm,
    { onPositiveClick: () => unbanUser(row) },
    {
      trigger: () =>
        h(
          NButton,
          {
            text: true,
            type: "success",
            size: "small",
            loading: acting.value === `ban-unban-${row.user_id}`,
          },
          { default: () => "解除封禁" }
        ),
      default: () =>
        `确定将用户 ${row.username} 移出黑名单吗？解除后该用户需重新登录才能恢复发言。`,
    }
  );
}

const banListColumns = [
  {
    title: "用户",
    key: "username",
    minWidth: 160,
    render: (row) => renderUser(row.username, row.user_id),
  },
  {
    title: "封禁类型",
    key: "banned_forever",
    width: 110,
    render: renderBanType,
  },
  {
    title: "封禁原因",
    key: "ban_reason",
    minWidth: 180,
    render: (row) => renderContent(row.ban_reason || "-"),
  },
  {
    title: "封禁时间",
    key: "banned_at",
    width: 170,
    render: (row) => formatDate(row.banned_at),
  },
  {
    title: "到期时间",
    key: "banned_until",
    width: 170,
    render: (row) =>
      row.banned_forever ? "永久有效" : formatDate(row.banned_until),
  },
  {
    title: "剩余时间",
    key: "remaining",
    width: 130,
    render: (row) =>
      row.banned_forever ? "永久" : formatRemaining(row.banned_until),
  },
  {
    title: "操作",
    key: "actions",
    width: 110,
    render: renderBanActions,
  },
];

async function loadStats() {
  try {
    const data = await fetchAdminChatStats();
    Object.assign(stats, data || {});
  } catch (err) {
    message.error(err.message || "加载聊天室统计失败");
  }
}

async function loadChatSettings() {  try {
    const data = await fetchAdminChatSettings();
    globalMuted.value = Boolean(data?.global_muted);
  } catch {
    // 设置加载失败不影响其他管理功能
  }
}

async function toggleGlobalMute(enabled) {
  if (globalMuteLoading.value) {
    return;
  }
  globalMuteLoading.value = true;
  try {
    const data = await setAdminGlobalMute(enabled);
    globalMuted.value = Boolean(data?.global_muted);
    message.success(globalMuted.value ? "已开启全员禁言" : "已关闭全员禁言");
  } catch (err) {
    message.error(err.message || "设置全员禁言失败");
  } finally {
    globalMuteLoading.value = false;
  }
}

async function loadOnlineUsers() {
  if (!onlineLoading.value) {
    onlineLoading.value = true;
  }
  try {
    const data = await fetchAdminChatOnline();
    onlineUsers.value = data.list ?? [];
    stats.online_count = data.online_count ?? onlineUsers.value.length;
    stats.online_connections = data.online_connections ?? 0;
  } catch (err) {
    if (!onlineTimer) {
      message.error(err.message || "加载在线用户失败");
    }
    onlineUsers.value = [];
  } finally {
    onlineLoading.value = false;
  }
}

async function loadUserMessages() {
  if (!userMsgModal.userId) {
    return;
  }
  userMsgModal.loading = true;
  try {
    const data = await fetchAdminChatMessages({
      page: 1,
      pageSize: 50,
      userId: userMsgModal.userId,
    });
    userMsgModal.list = data.list ?? [];
    userMsgModal.total = data.total ?? 0;
  } catch (err) {
    message.error(err.message || "加载用户发言失败");
    userMsgModal.list = [];
    userMsgModal.total = 0;
  } finally {
    userMsgModal.loading = false;
  }
}

function openUserMessages(row) {
  userMsgModal.userId = row.user_id;
  userMsgModal.username = row.username || "";
  userMsgModal.list = [];
  userMsgModal.total = 0;
  userMsgModal.visible = true;
  loadUserMessages();
}

async function loadUserComments() {
  if (!userCommentsModal.userId) {
    return;
  }
  userCommentsModal.loading = true;
  try {
    const data = await fetchAdminChatUserComments(userCommentsModal.userId, 30);
    userCommentsModal.list = data.list ?? [];
    userCommentsModal.total = data.total ?? 0;
  } catch (err) {
    message.error(err.message || "加载用户评论失败");
    userCommentsModal.list = [];
    userCommentsModal.total = 0;
  } finally {
    userCommentsModal.loading = false;
  }
}

function openUserComments(row) {
  userCommentsModal.userId = row.user_id;
  userCommentsModal.username = row.username || "";
  userCommentsModal.list = [];
  userCommentsModal.total = 0;
  userCommentsModal.visible = true;
  loadUserComments();
}

function commentStatusInfo(status) {
  const map = {
    0: { text: "待审", type: "warning" },
    1: { text: "已发布", type: "success" },
    2: { text: "已驳回", type: "error" },
  };
  return map[status] || map[0];
}

async function deleteMessageInModal(row) {
  try {
    await deleteAdminChatMessage(row.id);
    message.success("消息已删除");
    await Promise.all([loadUserMessages(), refreshAfterAction()]);
  } catch (err) {
    message.error(err.message || "删除失败");
  }
}

function banFromUserModal() {
  const userId = userMsgModal.userId;
  const username = userMsgModal.username;
  userMsgModal.visible = false;
  openBanModal({ userId, username });
}

async function kickOnlineUser(row) {
  acting.value = `online-kick-${row.user_id}`;
  try {
    await kickChatUser(row.user_id);
    message.success(`已将用户 ${row.username} 踢下线`);
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message || "踢下线失败");
  } finally {
    acting.value = "";
  }
}

async function loadReports() {
  reportsLoading.value = true;
  try {
    const data = await fetchAdminChatReports({ status: reportStatus.value, limit: 100 });
    reports.value = data.reports ?? [];
  } catch (err) {
    message.error(err.message || "加载举报工单失败");
    reports.value = [];
  } finally {
    reportsLoading.value = false;
  }
}

async function loadMessages(targetPage = 1) {
  msgPage.value = targetPage;
  msgLoading.value = true;
  try {
    const data = await fetchAdminChatMessages({
      page: targetPage,
      pageSize: MSG_PAGE_SIZE,
      keyword: keyword.value,
      status: msgStatus.value,
    });
    msgList.value = data.list ?? [];
    msgTotal.value = data.total ?? 0;
  } catch (err) {
    message.error(err.message || "加载聊天消息失败");
    msgList.value = [];
    msgTotal.value = 0;
  } finally {
    msgLoading.value = false;
  }
}

async function loadBanList() {
  banListLoading.value = true;
  try {
    const data = await fetchAdminChatBanList({ limit: 100 });
    banList.value = data.list ?? [];
  } catch (err) {
    message.error(err.message || "加载黑名单失败");
    banList.value = [];
  } finally {
    banListLoading.value = false;
  }
}

async function loadMutedList() {
  mutedLoading.value = true;
  try {
    const data = await fetchAdminChatMuted({ limit: 100 });
    mutedList.value = data.list ?? [];
  } catch (err) {
    message.error(err.message || "加载禁言名单失败");
    mutedList.value = [];
  } finally {
    mutedLoading.value = false;
  }
}

async function loadUsers(targetPage = 1) {
  usersPage.value = targetPage;
  usersLoading.value = true;
  try {
    const data = await fetchAdminChatUsers({
      page: targetPage,
      pageSize: USERS_PAGE_SIZE,
      keyword: userKeyword.value,
      status: userStatus.value,
    });
    usersList.value = data.list ?? [];
    usersTotal.value = data.total ?? 0;
  } catch (err) {
    message.error(err.message || "加载用户列表失败");
    usersList.value = [];
    usersTotal.value = 0;
  } finally {
    usersLoading.value = false;
  }
}

function searchUsers() {
  loadUsers(1);
}

function resetUserFilters() {
  userKeyword.value = "";
  userStatus.value = -1;
  loadUsers(1);
}

async function unmuteUser(row) {
  acting.value = `mute-unmute-${row.user_id}`;
  try {
    await unmuteChatUser(row.user_id);
    message.success(`已解除用户 ${row.username} 的禁言`);
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message || "解除禁言失败");
  } finally {
    acting.value = "";
  }
}

async function refreshAfterAction() {
  const nextPage =
    msgList.value.length === 1 && msgPage.value > 1
      ? msgPage.value - 1
      : msgPage.value;
  await Promise.all([
    loadStats(),
    loadReports(),
    loadMessages(nextPage),
    loadBanList(),
    loadMutedList(),
    loadOnlineUsers(),
    loadUsers(usersPage.value),
  ]);
}

async function deleteReportMessage(row) {
  acting.value = `report-delete-${row.id}`;
  try {
    await handleAdminChatReport(row.id, { action: "delete" });
    message.success("已删除消息并处置举报");
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message || "处置失败");
  } finally {
    acting.value = "";
  }
}

async function dismissReport(row) {
  acting.value = `report-dismiss-${row.id}`;
  try {
    await handleAdminChatReport(row.id, { action: "dismiss" });
    message.success("已驳回举报");
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message || "处置失败");
  } finally {
    acting.value = "";
  }
}

async function deleteMessage(row) {
  acting.value = `msg-delete-${row.id}`;
  try {
    await deleteAdminChatMessage(row.id);
    message.success("消息已删除");
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message || "删除失败");
  } finally {
    acting.value = "";
  }
}

async function kickUser(row) {
  acting.value = `msg-kick-${row.id}`;
  try {
    await kickChatUser(row.user_id);
    message.success(`已将用户 ${row.username} 踢下线`);
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message || "踢下线失败");
  } finally {
    acting.value = "";
  }
}

async function submitMute() {
  if (muteModal.submitting) {
    return;
  }
  const minutes = Number(muteModal.minutes);
  if (
    !Number.isInteger(minutes) ||
    minutes < 1 ||
    minutes > siteConfig.chat_max_mute_minutes
  ) {
    message.warning(`禁言时长需在 1~${siteConfig.chat_max_mute_minutes} 分钟之间`);
    return;
  }
  muteModal.submitting = true;
  try {
    if (muteModal.reportId) {
      await handleAdminChatReport(muteModal.reportId, {
        action: "mute",
        minutes,
      });
    } else {
      await muteChatUser(muteModal.userId, minutes);
    }
    message.success(`已禁言用户 ${muteModal.username} ${minutes} 分钟`);
    muteModal.visible = false;
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message || "禁言失败");
  } finally {
    muteModal.submitting = false;
  }
}

async function unbanUser(row) {
  acting.value = `ban-unban-${row.user_id}`;
  try {
    await unbanChatUser(row.user_id);
    message.success(`已将用户 ${row.username} 移出黑名单`);
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message || "解除封禁失败");
  } finally {
    acting.value = "";
  }
}

async function submitBan() {
  if (banModal.submitting) {
    return;
  }
  const permanent = banModal.mode === "permanent";
  const hours = Number(banModal.hours);
  if (
    !permanent &&
    (!Number.isInteger(hours) || hours < 1 || hours > siteConfig.chat_max_ban_hours)
  ) {
    message.warning(`限时封禁时长需在 1~${siteConfig.chat_max_ban_hours} 小时之间`);
    return;
  }
  const reason = banModal.reason.trim();
  if (Array.from(reason).length > siteConfig.chat_ban_reason_max_length) {
    message.warning(`封禁原因不能超过 ${siteConfig.chat_ban_reason_max_length} 字`);
    return;
  }
  banModal.submitting = true;
  try {
    await banChatUser(banModal.userId, {
      hours: permanent ? undefined : hours,
      permanent,
      reason,
    });
    message.success(
      permanent
        ? `已永久封禁用户 ${banModal.username}`
        : `已封禁用户 ${banModal.username} ${hours} 小时`
    );
    banModal.visible = false;
    await refreshAfterAction();
  } catch (err) {
    message.error(err.message || "封禁失败");
  } finally {
    banModal.submitting = false;
  }
}

function searchMessages() {
  loadMessages(1);
}

function resetMessageFilters() {
  keyword.value = "";
  msgStatus.value = -1;
  loadMessages(1);
}

onMounted(() => {
  Promise.all([
    loadStats(),
    loadReports(),
    loadMessages(1),
    loadBanList(),
    loadMutedList(),
    loadOnlineUsers(),
    loadUsers(1),
    loadChatSettings(),
  ]);
  onlineTimer = setInterval(loadOnlineUsers, ONLINE_POLL_INTERVAL);
});

onBeforeUnmount(() => {
  if (onlineTimer) {
    clearInterval(onlineTimer);
    onlineTimer = null;
  }
});
</script>

<template>
  <div class="chat-manage-page">
    <div class="chat-stats-grid">
      <n-card size="small" :bordered="false" class="stat-card">
        <n-statistic label="在线人数" :value="stats.online_count" />
      </n-card>
      <n-card size="small" :bordered="false" class="stat-card">
        <n-statistic label="今日消息" :value="stats.today_messages" />
      </n-card>
      <n-card size="small" :bordered="false" class="stat-card">
        <n-statistic label="消息总数" :value="stats.total_messages" />
      </n-card>
      <n-card size="small" :bordered="false" class="stat-card">
        <n-statistic label="待处理举报" :value="stats.pending_reports" />
      </n-card>
      <n-card size="small" :bordered="false" class="stat-card">
        <n-statistic label="禁言中用户" :value="stats.muted_users" />
      </n-card>
      <n-card size="small" :bordered="false" class="stat-card">
        <n-statistic label="封禁中用户" :value="stats.banned_users" />
      </n-card>
    </div>

    <n-card size="small" :bordered="false" class="global-mute-card">
      <div class="global-mute-row">
        <div>
          <div class="global-mute-title">
            全员禁言
            <n-tag
              size="small"
              :type="globalMuted ? 'error' : 'default'"
              :bordered="false"
            >
              {{ globalMuted ? "已开启" : "未开启" }}
            </n-tag>
          </div>
          <p class="global-mute-desc">
            开启后所有非管理员用户（含当前在线和之后进入聊天室的用户）都不能发言；不会封禁账号，关闭后即可恢复发言。
          </p>
        </div>
        <n-switch
          :value="globalMuted"
          :loading="globalMuteLoading"
          @update:value="toggleGlobalMute"
        />
      </div>
    </n-card>

    <n-card :bordered="false" class="chat-main-card">
      <n-tabs v-model:value="activeTab" type="line">
        <n-tab-pane name="online" :tab="`在线用户（${onlineUsers.length}）`">
          <div class="chat-toolbar">
            <n-button :loading="onlineLoading" @click="loadOnlineUsers">刷新在线列表</n-button>
            <span class="toolbar-tip">
              每 5 秒自动刷新 · 当前在线 {{ onlineUsers.length }} 个账号 · {{ stats.online_connections }} 个连接
            </span>
          </div>
          <n-data-table
            :columns="onlineColumns"
            :data="onlineUsers"
            :loading="onlineLoading"
            :bordered="false"
            :row-key="(row) => row.user_id"
            size="small"
          />
        </n-tab-pane>

        <n-tab-pane name="users" :tab="`全部用户（${usersTotal}）`">
          <div class="chat-toolbar">
            <n-input
              v-model:value="userKeyword"
              clearable
              placeholder="搜索用户 ID / 昵称 / 邮箱"
              style="width: 240px"
              @keyup.enter="searchUsers"
            />
            <n-select
              v-model:value="userStatus"
              :options="userStatusOptions"
              style="width: 130px"
              @update:value="() => loadUsers(1)"
            />
            <n-button type="primary" @click="searchUsers">搜索</n-button>
            <n-button @click="resetUserFilters">重置</n-button>
            <n-button :loading="usersLoading" @click="loadUsers(usersPage)">刷新</n-button>
            <span class="toolbar-tip">共 {{ usersTotal }} 个用户</span>
          </div>
          <n-data-table
            :columns="userColumns"
            :data="usersList"
            :loading="usersLoading"
            :bordered="false"
            :row-key="(row) => row.user_id"
            size="small"
          />
          <div class="pagination-row">
            <n-pagination
              :page="usersPage"
              :page-size="USERS_PAGE_SIZE"
              :item-count="usersTotal"
              @update:page="loadUsers"
            />
          </div>
        </n-tab-pane>

        <n-tab-pane name="reports" :tab="`举报工单（待处理 ${stats.pending_reports}）`">
          <div class="chat-toolbar">
            <n-select
              v-model:value="reportStatus"
              :options="reportStatusOptions"
              style="width: 150px"
              @update:value="loadReports"
            />
            <n-button :loading="reportsLoading" @click="loadReports">刷新</n-button>
            <span class="toolbar-tip">共 {{ reports.length }} 条工单</span>
          </div>
          <n-data-table
            :columns="reportColumns"
            :data="reports"
            :loading="reportsLoading"
            :bordered="false"
            :row-key="(row) => row.id"
            size="small"
          />
        </n-tab-pane>

        <n-tab-pane name="messages" tab="消息管理">
          <div class="chat-toolbar">
            <n-input
              v-model:value="keyword"
              clearable
              placeholder="搜索消息内容或用户昵称"
              style="width: 260px"
              @keyup.enter="searchMessages"
            />
            <n-select
              v-model:value="msgStatus"
              :options="msgStatusOptions"
              style="width: 130px"
              @update:value="() => loadMessages(1)"
            />
            <n-button type="primary" @click="searchMessages">搜索</n-button>
            <n-button @click="resetMessageFilters">重置</n-button>
            <n-button :loading="msgLoading" @click="loadMessages(msgPage)">刷新</n-button>
            <span class="toolbar-tip">共 {{ msgTotal }} 条消息</span>
          </div>
          <n-data-table
            :columns="messageColumns"
            :data="msgList"
            :loading="msgLoading"
            :bordered="false"
            :row-key="(row) => row.id"
            size="small"
          />
          <div class="pagination-row">
            <n-pagination
              :page="msgPage"
              :page-size="MSG_PAGE_SIZE"
              :item-count="msgTotal"
              @update:page="loadMessages"
            />
          </div>
        </n-tab-pane>

        <n-tab-pane name="banlist" :tab="`黑名单（${banList.length}）`">
          <div class="chat-toolbar">
            <n-button :loading="banListLoading" @click="loadBanList">刷新黑名单</n-button>
            <span class="toolbar-tip">
              永久封禁长期有效；限时封禁到期后自动失效，解除封禁后用户需重新登录
            </span>
          </div>
          <n-data-table
            :columns="banListColumns"
            :data="banList"
            :loading="banListLoading"
            :bordered="false"
            :row-key="(row) => row.user_id"
            size="small"
          />
        </n-tab-pane>

        <n-tab-pane name="muted" :tab="`禁言名单（${mutedList.length}）`">
          <div class="chat-toolbar">
            <n-button :loading="mutedLoading" @click="loadMutedList">刷新禁言名单</n-button>
            <span class="toolbar-tip">
              禁言到期后自动恢复；管理员可随时解除禁言，解除后在线用户立即恢复发言
            </span>
          </div>
          <n-data-table
            :columns="mutedColumns"
            :data="mutedList"
            :loading="mutedLoading"
            :bordered="false"
            :row-key="(row) => row.user_id"
            size="small"
          />
        </n-tab-pane>
      </n-tabs>
    </n-card>

    <n-modal
      v-model:show="userMsgModal.visible"
      preset="card"
      :title="`发言记录 - ${userMsgModal.username}（ID：${userMsgModal.userId}）`"
      style="width: 720px; max-width: calc(100vw - 32px)"
    >
      <div v-if="userMsgModal.loading" class="modal-empty">加载中…</div>
      <div v-else-if="userMsgModal.list.length === 0" class="modal-empty">
        该用户暂无发言记录
      </div>
      <div v-else class="user-msg-list">
        <div v-for="item in userMsgModal.list" :key="item.id" class="user-msg-item">
          <div class="user-msg-meta">
            <span>#{{ item.id }}</span>
            <n-tag
              size="tiny"
              :type="item.status === 1 ? 'success' : 'error'"
              :bordered="false"
            >
              {{ item.status === 1 ? "正常" : "已删除" }}
            </n-tag>
            <span>{{ formatDate(item.created_at) }}</span>
            <n-popconfirm
              v-if="item.status === 1"
              @positive-click="() => deleteMessageInModal(item)"
            >
              <template #trigger>
                <n-button text type="error" size="tiny">删除</n-button>
              </template>
              确定删除这条消息吗？
            </n-popconfirm>
          </div>
          <div class="user-msg-content">{{ item.content }}</div>
        </div>
      </div>
      <template #footer>
        <n-space justify="end">
          <n-button @click="userMsgModal.visible = false">关闭</n-button>
          <n-button type="error" @click="banFromUserModal">封禁该用户</n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal
      v-model:show="userCommentsModal.visible"
      preset="card"
      :title="`评论记录 - ${userCommentsModal.username}（ID：${userCommentsModal.userId}）`"
      style="width: 760px; max-width: calc(100vw - 32px)"
    >
      <div v-if="userCommentsModal.loading" class="modal-empty">加载中…</div>
      <div v-else-if="userCommentsModal.list.length === 0" class="modal-empty">
        该用户暂无评论记录
      </div>
      <div v-else class="user-msg-list">
        <div v-for="item in userCommentsModal.list" :key="item.id" class="user-msg-item">
          <div class="user-msg-meta">
            <span>#{{ item.id }}</span>
            <n-tag
              size="tiny"
              :type="commentStatusInfo(item.status).type"
              :bordered="false"
            >
              {{ commentStatusInfo(item.status).text }}
            </n-tag>
            <a
              class="user-comment-article"
              :href="`${FRONT_URL}/article/${item.article_id}`"
              target="_blank"
              rel="noopener"
            >
              {{ item.article_title || `文章 #${item.article_id}` }}
            </a>
            <span>{{ formatDate(item.created_at) }}</span>
          </div>
          <div class="user-msg-content">{{ item.content }}</div>
          <div v-if="item.ai_reason" class="user-comment-reason">
            AI 审阅说明：{{ item.ai_reason }}
          </div>
        </div>
      </div>
      <template #footer>
        <n-space justify="end">
          <n-button @click="userCommentsModal.visible = false">关闭</n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal
      v-model:show="muteModal.visible"
      preset="card"
      title="禁言用户"
      style="width: 420px; max-width: calc(100vw - 32px)"
    >
      <p class="modal-tip">
        用户：{{ muteModal.username }}（ID：{{ muteModal.userId }}）
      </p>
      <p v-if="muteModal.reportId" class="modal-tip">
        确认后将对该用户禁言，并把举报工单标记为已处置。
      </p>
      <div class="modal-field">
        <span>禁言时长（分钟，1~{{ siteConfig.chat_max_mute_minutes }}）</span>
        <n-input-number
          v-model:value="muteModal.minutes"
          :min="1"
          :max="siteConfig.chat_max_mute_minutes"
          style="width: 100%"
        />
      </div>
      <template #footer>
        <n-space justify="end">
          <n-button @click="muteModal.visible = false">取消</n-button>
          <n-button
            type="warning"
            :loading="muteModal.submitting"
            @click="submitMute"
          >
            确认禁言
          </n-button>
        </n-space>
      </template>
    </n-modal>

    <n-modal
      v-model:show="banModal.visible"
      preset="card"
      title="封禁用户"
      style="width: 460px; max-width: calc(100vw - 32px)"
    >
      <p class="modal-tip">
        用户：{{ banModal.username }}（ID：{{ banModal.userId }}）
      </p>
      <p class="modal-tip">
        封禁会令该用户旧登录令牌立即失效并踢下线；封禁期间无法进入聊天室，也不能评论文章、点赞、修改资料等互动操作，同时记入黑名单。
      </p>
      <div class="modal-field">
        <span>封禁类型</span>
        <n-radio-group v-model:value="banModal.mode" class="ban-mode-group">
          <n-radio value="temporary">限时封禁</n-radio>
          <n-radio value="permanent">永久封禁</n-radio>
        </n-radio-group>
      </div>
      <div v-if="banModal.mode === 'temporary'" class="modal-field">
        <span>封禁时长（小时，1~{{ siteConfig.chat_max_ban_hours }}）</span>
        <n-input-number
          v-model:value="banModal.hours"
          :min="1"
          :max="siteConfig.chat_max_ban_hours"
          style="width: 100%"
        />
      </div>
      <p v-else class="modal-warn">
        永久封禁后该用户将无法登录聊天室，也不能评论文章、点赞或修改资料，只能在黑名单中由管理员手动解除。
      </p>
      <div class="modal-field">
        <span>
          封禁原因（选填，最多 {{ siteConfig.chat_ban_reason_max_length }} 字）
        </span>
        <n-input
          v-model:value="banModal.reason"
          type="textarea"
          :maxlength="siteConfig.chat_ban_reason_max_length"
          show-count
          :autosize="{ minRows: 2, maxRows: 4 }"
          placeholder="例如：多次发布违规广告、辱骂他人等"
        />
      </div>
      <template #footer>
        <n-space justify="end">
          <n-button @click="banModal.visible = false">取消</n-button>
          <n-button
            type="error"
            :loading="banModal.submitting"
            @click="submitBan"
          >
            {{ banModal.mode === "permanent" ? "确认永久封禁" : "确认封禁" }}
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<style scoped>
.chat-manage-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.chat-stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 12px;
}

.stat-card {
  background: #fff;
  border-radius: 10px;
}

.chat-main-card {
  background: #fff;
  border-radius: 10px;
}

.global-mute-card {
  background: #fff;
  border-radius: 10px;
}

.global-mute-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.global-mute-title {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #222;
  font-size: 15px;
  font-weight: 600;
}

.global-mute-desc {
  margin: 6px 0 0;
  color: #999;
  font-size: 13px;
  line-height: 1.6;
}

.chat-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}

.toolbar-tip {
  margin-left: auto;
  color: #999;
  font-size: 13px;
}

.pagination-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}

.modal-tip {
  margin: 0 0 12px;
  color: #555;
  font-size: 14px;
  line-height: 1.7;
}

.modal-field span {
  display: block;
  margin-bottom: 6px;
  color: #666;
  font-size: 13px;
}

.ban-mode-group {
  display: flex;
  gap: 16px;
}

.modal-warn {
  margin: 0 0 12px;
  padding: 8px 10px;
  border-radius: 6px;
  background: #fff0f4;
  color: #d9436b;
  font-size: 13px;
  line-height: 1.6;
}

.modal-empty {
  padding: 28px 0;
  color: #999;
  font-size: 14px;
  text-align: center;
}

.user-msg-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 420px;
  overflow-y: auto;
}

.user-msg-item {
  padding: 10px 12px;
  border: 1px solid #eee;
  border-radius: 8px;
  background: #fff7fb;
}

.user-msg-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 6px;
  color: #999;
  font-size: 12px;
}

.user-msg-content {
  color: #333;
  font-size: 14px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}

.user-comment-article {
  max-width: 240px;
  overflow: hidden;
  color: #dd4a86;
  text-overflow: ellipsis;
  text-decoration: none;
  white-space: nowrap;
}

.user-comment-article:hover {
  text-decoration: underline;
}

.user-comment-reason {
  margin-top: 6px;
  color: #999;
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
