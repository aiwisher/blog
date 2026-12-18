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
import { fetchCategories } from "../../api/category";
import {
  createAdminTag,
  deleteAdminTag,
  fetchAdminTags,
  updateAdminTag,
} from "../../api/tag";
import { buildCategoryOptions } from "../../utils/category";

const message = useMessage();

const list = ref([]);
const categories = ref([]);
const loading = ref(false);

const modalVisible = ref(false);
const saving = ref(false);
const deletingId = ref(0);
const form = reactive({ id: 0, name: "", categoryId: 0 });

const categoryNames = computed(() =>
  Object.fromEntries(categories.value.map((item) => [item.id, item.name]))
);

const categoryOptions = computed(() => [
  { label: "未分类", value: 0 },
  ...buildCategoryOptions(categories.value),
]);

const columns = [
  { title: "ID", key: "id", width: 80 },
  { title: "标签名称", key: "name" },
  {
    title: "所属分类",
    key: "category_id",
    width: 180,
    render: (row) =>
      categoryNames.value[row.category_id] || (row.category_id || "未分类"),
  },
  {
    title: "操作",
    key: "actions",
    width: 140,
    render(row) {
      return h(
        NSpace,
        { size: 4, align: "center" },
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
    const [tagData, categoryData] = await Promise.all([
      fetchAdminTags(),
      fetchCategories(),
    ]);
    list.value = tagData.list ?? [];
    categories.value = categoryData.List ?? [];
  } catch (err) {
    message.error(err.message);
    list.value = [];
  } finally {
    loading.value = false;
  }
}

function openCreate() {
  form.id = 0;
  form.name = "";
  form.categoryId = 0;
  modalVisible.value = true;
}

function openEdit(row) {
  form.id = row.id;
  form.name = row.name;
  form.categoryId = row.category_id || 0;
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
    const payload = { name, category_id: form.categoryId };
    if (form.id > 0) {
      await updateAdminTag(form.id, payload);
      message.success("修改标签成功");
    } else {
      await createAdminTag(payload);
      message.success("新增标签成功");
    }
    modalVisible.value = false;
    await loadTags();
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
    await loadTags();
  } catch (err) {
    message.error(err.message);
  } finally {
    deletingId.value = 0;
  }
}

onMounted(loadTags);
</script>

<template>
  <n-card title="标签列表">
    <template #header-extra>
      <n-space>
        <n-button @click="loadTags">刷新列表</n-button>
        <n-button type="primary" @click="openCreate">新增标签</n-button>
      </n-space>
    </template>

    <n-data-table
      size="small"
      :columns="columns"
      :data="list"
      :loading="loading"
      :row-key="(row) => row.id"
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
        <n-form-item label="所属分类" style="margin-top: 14px">
          <n-select
            v-model:value="form.categoryId"
            :options="categoryOptions"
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
