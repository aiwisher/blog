<script setup>
import { computed, onMounted, ref } from "vue";
import { fetchCategories } from "../../api/blog";

const list = ref([]);
const loading = ref(false);
const error = ref("");

const nameMap = computed(() =>
  Object.fromEntries(list.value.map((item) => [item.id, item.name]))
);
const childCount = computed(() => {
  const counts = {};
  for (const item of list.value) {
    if (item.parent_id > 0) {
      counts[item.parent_id] = (counts[item.parent_id] || 0) + 1;
    }
  }
  return counts;
});

async function loadCategories() {
  loading.value = true;
  error.value = "";
  try {
    const data = await fetchCategories();
    list.value = data.List ?? [];
  } catch (err) {
    error.value = err.message;
    list.value = [];
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  document.title = "分类管理 - 博客后台";
  loadCategories();
});
</script>

<template>
  <section class="admin-panel">
    <div class="admin-toolbar">
      <button class="btn" type="button" @click="loadCategories">
        刷新列表
      </button>
      <span class="admin-hint">当前为只读列表，新增与编辑接口尚未开放</span>
    </div>

    <div v-if="error" class="error-box">
      <p>{{ error }}</p>
      <button class="btn" type="button" @click="loadCategories">
        重新加载
      </button>
    </div>

    <template v-else>
      <p v-if="loading" class="empty">加载中…</p>
      <p v-else-if="list.length === 0" class="empty">暂无分类</p>

      <div v-else class="admin-table-wrap">
        <table class="admin-table">
          <thead>
            <tr>
              <th>ID</th>
              <th>分类名称</th>
              <th>父级分类</th>
              <th>子分类数</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in list" :key="item.id">
              <td class="admin-num">{{ item.id }}</td>
              <td>{{ item.name }}</td>
              <td class="admin-muted">
                {{ item.parent_id > 0 ? nameMap[item.parent_id] || item.parent_id : "顶级分类" }}
              </td>
              <td class="admin-num">{{ childCount[item.id] || 0 }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="!loading && list.length > 0" class="admin-table-meta">
        <span>共 {{ list.length }} 个分类</span>
      </div>
    </template>
  </section>
</template>
