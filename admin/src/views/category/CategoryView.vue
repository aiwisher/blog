<script setup>
import { computed, onMounted, ref } from "vue";
import { NAlert, NButton, NCard, NDataTable, useMessage } from "naive-ui";
import { fetchCategories } from "../../api/category";

const message = useMessage();

const list = ref([]);
const loading = ref(false);
const expandedKeys = ref([]);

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
  return roots;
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
];

async function loadCategories() {
  loading.value = true;
  try {
    const data = await fetchCategories();
    list.value = data.List ?? [];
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

onMounted(loadCategories);
</script>

<template>
  <n-card title="分类列表">
    <template #header-extra>
      <n-button @click="loadCategories">刷新列表</n-button>
    </template>

    <n-alert type="info" style="margin-bottom: 16px">
      当前为只读列表，新增与编辑接口尚未开放
    </n-alert>

    <n-data-table
      size="small"
      :columns="columns"
      :data="tree"
      :loading="loading"
      :row-key="(row) => row.id"
      v-model:expanded-row-keys="expandedKeys"
    />
  </n-card>
</template>
