<script setup>
import { onMounted, ref } from "vue";
import { fetchTags } from "../../api/blog";

const list = ref([]);
const loading = ref(false);
const error = ref("");

async function loadTags() {
  loading.value = true;
  error.value = "";
  try {
    const data = await fetchTags();
    list.value = data.List ?? [];
  } catch (err) {
    error.value = err.message;
    list.value = [];
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  document.title = "标签管理 - 博客后台";
  loadTags();
});
</script>

<template>
  <section class="admin-panel">
    <div class="admin-toolbar">
      <button class="btn" type="button" @click="loadTags">刷新列表</button>
      <span class="admin-hint">当前为只读列表，新增与编辑接口尚未开放</span>
    </div>

    <div v-if="error" class="error-box">
      <p>{{ error }}</p>
      <button class="btn" type="button" @click="loadTags">重新加载</button>
    </div>

    <template v-else>
      <p v-if="loading" class="empty">加载中…</p>
      <p v-else-if="list.length === 0" class="empty">暂无标签</p>

      <div v-else class="admin-table-wrap">
        <table class="admin-table">
          <thead>
            <tr>
              <th>ID</th>
              <th>标签名称</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in list" :key="item.id">
              <td class="admin-num">{{ item.id }}</td>
              <td>{{ item.name }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="!loading && list.length > 0" class="admin-table-meta">
        <span>共 {{ list.length }} 个标签</span>
      </div>
    </template>
  </section>
</template>
