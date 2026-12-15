<script setup>
import { computed, onMounted, ref } from "vue";
import { NAlert, NButton, NCard, NDataTable, useMessage } from "naive-ui";
import { fetchCategories } from "../../api/category";
import { fetchTags } from "../../api/tag";

const message = useMessage();

const list = ref([]);
const categories = ref([]);
const loading = ref(false);

const categoryNames = computed(() =>
  Object.fromEntries(categories.value.map((item) => [item.id, item.name]))
);

const columns = [
  { title: "ID", key: "id", width: 80 },
  { title: "标签名称", key: "name" },
  {
    title: "所属分类",
    key: "category_id",
    width: 140,
    render: (row) =>
      categoryNames.value[row.category_id] || (row.category_id || "未分类"),
  },
];

async function loadTags() {
  loading.value = true;
  try {
    const [tagData, categoryData] = await Promise.all([
      fetchTags(),
      fetchCategories(),
    ]);
    list.value = tagData.List ?? [];
    categories.value = categoryData.List ?? [];
  } catch (err) {
    message.error(err.message);
    list.value = [];
  } finally {
    loading.value = false;
  }
}

onMounted(loadTags);
</script>

<template>
  <n-card title="标签列表">
    <template #header-extra>
      <n-button @click="loadTags">刷新列表</n-button>
    </template>

    <n-alert type="info" style="margin-bottom: 16px">
      当前为只读列表，新增与编辑接口尚未开放
    </n-alert>

    <n-data-table
      size="small"
      :columns="columns"
      :data="list"
      :loading="loading"
      :row-key="(row) => row.id"
    />
  </n-card>
</template>
