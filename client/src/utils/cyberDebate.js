export const DEBATE_STATUS_META = {
  draft: { label: "草稿", className: "draft" },
  running: { label: "进行中", className: "running" },
  completed: { label: "已结束", className: "completed" },
  failed: { label: "比赛中断", className: "failed" },
  stopped: { label: "已停止", className: "stopped" },
};

export const DEBATE_SCORE_LABELS = {
  draft: "等待开赛",
  running: "比赛进行中",
  completed: "评委已裁决",
  failed: "比赛中断",
  stopped: "比赛已停止",
};

export const TERMINAL_STATUSES = new Set(["completed", "failed", "stopped"]);

export const DEBATE_STAGES = {
  standard: [
    "主持人开场",
    "正方一辩立论",
    "反方一辩立论",
    "双方二辩质询",
    "自由辩论",
    "总结陈词",
    "评委点评",
  ],
  quick: ["主持人开场", "正方一辩立论", "反方一辩立论", "双方二辩驳论", "评委点评"],
};

const HISTORY_TIME_FORMAT = new Intl.DateTimeFormat("zh-CN", {
  month: "short",
  day: "numeric",
  hour: "2-digit",
  minute: "2-digit",
});

const ARENA_TIME_FORMAT = new Intl.DateTimeFormat("zh-CN", {
  year: "numeric",
  month: "long",
  day: "numeric",
  hour: "2-digit",
  minute: "2-digit",
});

const MESSAGE_TIME_FORMAT = new Intl.DateTimeFormat("zh-CN", {
  hour: "2-digit",
  minute: "2-digit",
});

function parseDate(value) {
  if (!value) return null;
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? null : d;
}

export function formatDebateHistoryTime(value) {
  const d = parseDate(value);
  return d ? HISTORY_TIME_FORMAT.format(d) : "时间未知";
}

export function formatDebateArenaTime(value) {
  const d = parseDate(value);
  return d ? ARENA_TIME_FORMAT.format(d) : "时间未知";
}

export function formatDebateMessageTime(value) {
  const d = parseDate(value);
  return d ? MESSAGE_TIME_FORMAT.format(d) : "";
}

export function formatDebateLabel(format) {
  return format === "quick" ? "快速赛制 · 2v2" : "经典赛制 · 4v4";
}

export function formatDebateShortLabel(format) {
  return format === "quick" ? "QUICK 2v2" : "CLASSIC 4v4";
}

export function activeStageIndex(format, stage) {
  const text = stage || "";
  if (!text) return -1;
  const list = DEBATE_STAGES[format] || DEBATE_STAGES.standard;
  if (text.includes("评委")) return list.length - 1;
  if (text.includes("开场")) return 0;
  if (format === "quick") {
    if (text.includes("正方一辩")) return 1;
    if (text.includes("反方一辩")) return 2;
    if (text.includes("二辩")) return 3;
    return -1;
  }
  if (text.includes("正方一辩")) return 1;
  if (text.includes("反方一辩")) return 2;
  if (text.includes("质询")) return 3;
  if (text.includes("自由辩论")) return 4;
  if (text.includes("总结")) return 5;
  return -1;
}

export function computeDebateProgress(debate) {
  const list = DEBATE_STAGES[debate?.format] || DEBATE_STAGES.standard;
  if (debate?.status === "completed") {
    return { percent: 100, activeIndex: list.length - 1, allDone: true };
  }
  if (!debate || debate.status === "draft") {
    return { percent: 0, activeIndex: -1, allDone: false };
  }
  const idx = activeStageIndex(debate.format, debate.stage);
  const percent = idx >= 0 ? Math.round(((idx + 1) / list.length) * 100) : 0;
  return { percent, activeIndex: idx, allDone: false };
}

export function readStoredUser() {
  try {
    return JSON.parse(localStorage.getItem("user") || "null");
  } catch {
    return null;
  }
}

export function canManageDebate(debate, user) {
  if (!debate || !user) return false;
  return Number(user.role) === 1 || debate.is_owner === true;
}

export function sideName(side) {
  return side === "con" ? "反方" : "正方";
}

export function runeLength(text) {
  return Array.from(typeof text === "string" ? text : "").length;
}
