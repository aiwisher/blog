<script setup>
import { computed, h, onMounted, reactive, ref } from "vue";
import {
  NButton,
  NCard,
  NDataTable,
  NForm,
  NFormItem,
  NInput,
  NModal,
  NPopconfirm,
  NSelect,
  NSpace,
  useMessage,
} from "naive-ui";
import {
  createAdminCategory,
  deleteAdminCategory,
  fetchAdminCategories,
  updateAdminCategory,
} from "../../api/category";

const message = useMessage();

const list = ref([]);
const loading = ref(false);
const expandedKeys = ref([]);
const keyword = ref("");
const appliedKeyword = ref("");

const modalVisible = ref(false);
const saving = ref(false);
const deletingId = ref(0);
const form = reactive({ id: 0, name: "", parentId: 0 });

const childCount = computed(() => {
  const counts = {};
  for (const item of list.value) {
    if (item.parent_id > 0) {
      counts[item.parent_id] = (counts[item.parent_id] || 0) + 1;
    }
  }
  return counts;
});

// 接口返回扁平列表，这里按 parent_id 组装成 n-data-table 树形表格需要的 children 结构。
const tree = computed(() => {
  const nodes = new Map();
  const roots = [];
  for (const item of list.value) {
    nodes.set(item.id, { ...item, children: [] });
  }
  for (const item of list.value) {
    const node = nodes.get(item.id);
    const parent = nodes.get(item.parent_id);
    if (item.parent_id > 0 && parent) {
      parent.children.push(node);
    } else {
      roots.push(node);
    }
  }
  for (const node of nodes.values()) {
    if (node.children.length === 0) {
      delete node.children;
    }
  }
  const filterKeyword = appliedKeyword.value.toLowerCase();
  if (!filterKeyword) {
    return roots;
  }
  // 搜索时保留名称命中的节点（连带其子分类）以及命中节点的祖先路径。
  const filterNodes = (nodes) => {
    const result = [];
    for (const node of nodes) {
      if (node.name.toLowerCase().includes(filterKeyword)) {
        result.push(node);
        continue;
      }
      if (node.children && node.children.length) {
        const children = filterNodes(node.children);
        if (children.length) {
          result.push({ ...node, children });
        }
      }
    }
    return result;
  };
  return filterNodes(roots);
});

const stats = computed(() => {
  const total = list.value.length;
  const topLevel = list.value.filter((item) => item.parent_id === 0).length;
  return { total, topLevel, children: total - topLevel };
});

// 编辑时不能把分类挂到自己或自己的后代下面，否则会形成循环。
const excludedParentIds = computed(() => {
  const excluded = new Set();
  if (form.id <= 0) {
    return excluded;
  }
  const walk = (node) => {
    excluded.add(node.id);
    for (const child of node.children || []) {
      walk(child);
    }
  };
  const find = (nodes) => {
    for (const node of nodes) {
      if (node.id === form.id) {
        walk(node);
        return true;
      }
      if (node.children && find(node.children)) {
        return true;
      }
    }
    return false;
  };
  find(tree.value);
  return excluded;
});

// 任意层级的分类都可以作为父分类，按树形顺序缩进展示。
const parentOptions = computed(() => {
  const options = [{ label: "顶级分类（无父分类）", value: 0 }];
  const walk = (nodes, depth) => {
    for (const node of nodes) {
      if (excludedParentIds.value.has(node.id)) {
        continue;
      }
      options.push({
        label: `${"　".repeat(depth)}${node.name}`,
        value: node.id,
      });
      if (node.children) {
        walk(node.children, depth + 1);
      }
    }
  };
  walk(tree.value, 0);
  return options;
});

const columns = [
  { title: "ID", key: "id", width: 80 },
  { title: "分类名称", key: "name" },
  {
    title: "子分类数",
    key: "children",
    width: 110,
    render: (row) => childCount.value[row.id] || 0,
  },
  {
    title: "操作",
    key: "actions",
    width: 140,
    render(row) {
      return h(
        NSpace,
        { size: 4, align: "center", wrap: false },
        {
          default: () => [
            h(
              NButton,
              {
                text: true,
                type: "primary",
                size: "small",
                onClick: () => openEdit(row),
              },
              { default: () => "编辑" }
            ),
            h(
              NPopconfirm,
              { onPositiveClick: () => removeCategory(row) },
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
                  `确定删除分类「${row.name}」吗？删除后无法恢复。`,
              }
            ),
          ],
        }
      );
    },
  },
];

async function loadCategories() {
  loading.value = true;
  try {
    const data = await fetchAdminCategories();
    list.value = data.list ?? [];
    // 数据是异步加载的，default-expand-all 不会作用于新数据，这里默认展开顶级分类。
    expandedKeys.value = list.value
      .filter((item) => item.parent_id === 0)
      .map((item) => item.id);
  } catch (err) {
    message.error(err.message);
    list.value = [];
    expandedKeys.value = [];
  } finally {
    loading.value = false;
  }
}

function search() {
  appliedKeyword.value = keyword.value.trim();
  if (appliedKeyword.value) {
    expandedKeys.value = list.value.map((item) => item.id);
  }
}

function reset() {
  keyword.value = "";
  appliedKeyword.value = "";
}

function openCreate() {
  form.id = 0;
  form.name = "";
  form.parentId = 0;
  modalVisible.value = true;
}

function openEdit(row) {
  form.id = row.id;
  form.name = row.name;
  form.parentId = row.parent_id;
  modalVisible.value = true;
}

async function submit() {
  if (saving.value) {
    return;
  }
  const name = form.name.trim();
  if (!name) {
    message.warning("请输入分类名称");
    return;
  }
  saving.value = true;
  try {
    const payload = { name, parent_id: form.parentId };
    if (form.id > 0) {
      await updateAdminCategory(form.id, payload);
      message.success("修改分类成功");
    } else {
      await createAdminCategory(payload);
      message.success("新增分类成功");
    }
    modalVisible.value = false;
    await loadCategories();
  } catch (err) {
    message.error(err.message);
  } finally {
    saving.value = false;
  }
}

async function removeCategory(item) {
  if (deletingId.value) {
    return;
  }
  deletingId.value = item.id;
  try {
    await deleteAdminCategory(item.id);
    message.success("删除分类成功");
    await loadCategories();
  } catch (err) {
    message.error(err.message);
  } finally {
    deletingId.value = 0;
  }
}

onMounted(loadCategories);
</script>

<template>
  <n-card title="分类列表">
    <template #header-extra>
      <n-button type="primary" @click="openCreate">新增分类</n-button>
    </template>

    <div class="page-stats">
      <div class="stat-card">
        <span class="stat-label">分类总数</span>
        <strong class="stat-value">{{ stats.total }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">顶级分类</span>
        <strong class="stat-value success">{{ stats.topLevel }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">子分类</span>
        <strong class="stat-value">{{ stats.children }}</strong>
      </div>
    </div>

    <n-space align="center" style="margin-bottom: 16px">
      <n-input
        v-model:value="keyword"
        placeholder="搜索分类名称"
        clearable
        style="width: 240px"
        @keyup.enter="search"
      />
      <n-button type="primary" secondary @click="search">查询</n-button>
      <n-button @click="reset">重置</n-button>
    </n-space>

    <n-data-table
      size="small"
      :columns="columns"
      :data="tree"
      :loading="loading"
      :row-key="(row) => row.id"
      v-model:expanded-row-keys="expandedKeys"
      :single-line="false"
      :scroll-x="700"
    />

    <n-modal
      v-model:show="modalVisible"
      preset="card"
      :title="form.id > 0 ? '编辑分类' : '新增分类'"
      style="width: 420px"
      :mask-closable="false"
    >
      <n-form label-placement="top" :show-feedback="false">
        <n-form-item label="分类名称">
          <n-input
            v-model:value="form.name"
            placeholder="请输入分类名称"
            :maxlength="64"
            show-count
            @keyup.enter="submit"
          />
        </n-form-item>
        <n-form-item label="父分类" style="margin-top: 14px">
          <n-select
            v-model:value="form.parentId"
            :options="parentOptions"
          />
        </n-form-item>
        <p class="form-hint">
          支持任意层级，父分类不能选择当前分类或它的子分类。
        </p>
      </n-form>
      <template #footer>
        <n-space justify="end">
          <n-button @click="modalVisible = false">取消</n-button>
          <n-button type="primary" :loading="saving" @click="submit">
            保存
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </n-card>
</template>

<style scoped>
.form-hint {
  margin: 8px 0 0;
  color: #a185a2;
  font-size: 12px;
}
</style>
