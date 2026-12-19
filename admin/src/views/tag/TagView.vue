<script setup>
import { h, onMounted, reactive, ref } from "vue";
import {
  NButton,
  NCard,
  NDataTable,
  NForm,
  NFormItem,
  NInput,
  NModal,
  NPopconfirm,
  NSpace,
  useMessage,
} from "naive-ui";
import {
  createAdminTag,
  deleteAdminTag,
  fetchAdminTags,
  updateAdminTag,
} from "../../api/tag";

const message = useMessage();

const list = ref([]);
const loading = ref(false);
const keyword = ref("");
const stats = ref({ total: 0, articles: 0 });

const modalVisible = ref(false);
const saving = ref(false);
const deletingId = ref(0);
const form = reactive({ id: 0, name: "" });

const columns = [
  { title: "ID", key: "id", width: 80 },
  { title: "标签名称", key: "name" },
  {
    title: "文章数量",
    key: "article_count",
    width: 120,
    render: (row) => row.article_count ?? 0,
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
              { onPositiveClick: () => removeTag(row) },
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
                  `确定删除标签「${row.name}」吗？删除后无法恢复。`,
              }
            ),
          ],
        }
      );
    },
  },
];

async function loadTags() {
  loading.value = true;
  try {
    const tagData = await fetchAdminTags(keyword.value.trim());
    list.value = tagData.list ?? [];
  } catch (err) {
    message.error(err.message);
    list.value = [];
  } finally {
    loading.value = false;
  }
}

async function loadStats() {
  try {
    const data = await fetchAdminTags("");
    const all = data.list ?? [];
    stats.value = {
      total: all.length,
      articles: all.reduce((sum, item) => sum + (item.article_count ?? 0), 0),
    };
  } catch {
    // 统计加载失败不影响标签列表使用
  }
}

function search() {
  loadTags();
}

function reset() {
  keyword.value = "";
  loadTags();
}

function openCreate() {
  form.id = 0;
  form.name = "";
  modalVisible.value = true;
}

function openEdit(row) {
  form.id = row.id;
  form.name = row.name;
  modalVisible.value = true;
}

async function submit() {
  if (saving.value) {
    return;
  }
  const name = form.name.trim();
  if (!name) {
    message.warning("请输入标签名称");
    return;
  }
  saving.value = true;
  try {
    const payload = { name };
    if (form.id > 0) {
      await updateAdminTag(form.id, payload);
      message.success("修改标签成功");
    } else {
      await createAdminTag(payload);
      message.success("新增标签成功");
    }
    modalVisible.value = false;
    await Promise.all([loadTags(), loadStats()]);
  } catch (err) {
    message.error(err.message);
  } finally {
    saving.value = false;
  }
}

async function removeTag(item) {
  if (deletingId.value) {
    return;
  }
  deletingId.value = item.id;
  try {
    await deleteAdminTag(item.id);
    message.success("删除标签成功");
    await Promise.all([loadTags(), loadStats()]);
  } catch (err) {
    message.error(err.message);
  } finally {
    deletingId.value = 0;
  }
}

onMounted(() => {
  loadTags();
  loadStats();
});
</script>

<template>
  <n-card title="标签列表">
    <template #header-extra>
      <n-button type="primary" @click="openCreate">新增标签</n-button>
    </template>

    <div class="page-stats">
      <div class="stat-card">
        <span class="stat-label">标签总数</span>
        <strong class="stat-value">{{ stats.total }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">关联文章数</span>
        <strong class="stat-value success">{{ stats.articles }}</strong>
      </div>
    </div>

    <n-space align="center" style="margin-bottom: 16px">
      <n-input
        v-model:value="keyword"
        placeholder="搜索标签名称"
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
      :data="list"
      :loading="loading"
      :row-key="(row) => row.id"
      :single-line="false"
      :scroll-x="700"
    />

    <n-modal
      v-model:show="modalVisible"
      preset="card"
      :title="form.id > 0 ? '编辑标签' : '新增标签'"
      style="width: 420px"
      :mask-closable="false"
    >
      <n-form label-placement="top" :show-feedback="false">
        <n-form-item label="标签名称">
          <n-input
            v-model:value="form.name"
            placeholder="请输入标签名称"
            :maxlength="64"
            show-count
            @keyup.enter="submit"
          />
        </n-form-item>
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
