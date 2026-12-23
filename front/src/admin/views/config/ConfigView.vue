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
  createAdminConfig,
  deleteAdminConfig,
  fetchAdminConfigs,
  updateAdminConfig,
} from "../../api/config";

const message = useMessage();

const list = ref([]);
const groups = ref([]);
const loading = ref(false);
const keyword = ref("");
const groupFilter = ref(null);
const stats = ref({ total: 0, groups: 0 });

const modalVisible = ref(false);
const saving = ref(false);
const deletingId = ref(0);
const form = reactive({ id: 0, name: "", value: "", groupName: "", remarks: "" });

const groupOptions = computed(() =>
  groups.value.map((name) => ({ label: name, value: name }))
);

const columns = [
  { title: "ID", key: "id", width: 80 },
  { title: "配置名", key: "name", width: 220 },
  {
    title: "备注",
    key: "remarks",
    width: 360,
    ellipsis: { tooltip: true },
  },
  {
    title: "配置值",
    key: "value",
    ellipsis: { tooltip: true },
  },
  { title: "所属分组", key: "group_name", width: 140 },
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
              { onPositiveClick: () => removeConfig(row) },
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
                  `确定删除配置「${row.name}」吗？删除后无法恢复。`,
              }
            ),
          ],
        }
      );
    },
  },
];

async function loadConfigs() {
  loading.value = true;
  try {
    const data = await fetchAdminConfigs({
      keyword: keyword.value,
      groupName: groupFilter.value || "",
    });
    list.value = data.list ?? [];
    groups.value = data.groups ?? [];
  } catch (err) {
    message.error(err.message);
    list.value = [];
  } finally {
    loading.value = false;
  }
}

async function loadStats() {
  try {
    const data = await fetchAdminConfigs({ keyword: "", groupName: "" });
    stats.value = {
      total: (data.list ?? []).length,
      groups: (data.groups ?? []).length,
    };
  } catch {
    // 统计加载失败不影响配置列表使用
  }
}

function search() {
  loadConfigs();
}

function reset() {
  keyword.value = "";
  groupFilter.value = null;
  loadConfigs();
}

function openCreate() {
  form.id = 0;
  form.name = "";
  form.value = "";
  form.groupName = "";
  form.remarks = "";
  modalVisible.value = true;
}

function openEdit(row) {
  form.id = row.id;
  form.name = row.name;
  form.value = row.value;
  form.groupName = row.group_name;
  form.remarks = row.remarks || "";
  modalVisible.value = true;
}

async function submit() {
  if (saving.value) {
    return;
  }
  const name = form.name.trim();
  const groupName = form.groupName.trim();
  if (!name) {
    message.warning("请输入配置名");
    return;
  }
  if (!form.value.trim()) {
    message.warning("请输入配置值");
    return;
  }
  if (!groupName) {
    message.warning("请输入所属分组");
    return;
  }
  saving.value = true;
  try {
    const payload = { name, value: form.value, group_name: groupName, remarks: form.remarks.trim() };
    if (form.id > 0) {
      await updateAdminConfig(form.id, payload);
      message.success("修改配置成功");
    } else {
      await createAdminConfig(payload);
      message.success("新增配置成功");
    }
    modalVisible.value = false;
    await Promise.all([loadConfigs(), loadStats()]);
  } catch (err) {
    message.error(err.message);
  } finally {
    saving.value = false;
  }
}

async function removeConfig(item) {
  if (deletingId.value) {
    return;
  }
  deletingId.value = item.id;
  try {
    await deleteAdminConfig(item.id);
    message.success("删除配置成功");
    await Promise.all([loadConfigs(), loadStats()]);
  } catch (err) {
    message.error(err.message);
  } finally {
    deletingId.value = 0;
  }
}

onMounted(() => {
  loadConfigs();
  loadStats();
});
</script>

<template>
  <n-card title="配置列表">
    <template #header-extra>
      <n-button type="primary" @click="openCreate">新增配置</n-button>
    </template>

    <div class="page-stats">
      <div class="stat-card">
        <span class="stat-label">配置总数</span>
        <strong class="stat-value">{{ stats.total }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">分组数</span>
        <strong class="stat-value success">{{ stats.groups }}</strong>
      </div>
    </div>

    <n-space align="center" style="margin-bottom: 16px">
      <n-input
        v-model:value="keyword"
        placeholder="搜索配置名"
        clearable
        style="width: 240px"
        @keyup.enter="search"
      />
      <n-select
        v-model:value="groupFilter"
        :options="groupOptions"
        placeholder="按分组筛选"
        clearable
        style="width: 200px"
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
      :scroll-x="1200"
    />

    <n-modal
      v-model:show="modalVisible"
      preset="card"
      :title="form.id > 0 ? '编辑配置' : '新增配置'"
      style="width: 520px"
      :mask-closable="false"
    >
      <n-form label-placement="top" :show-feedback="false">
        <n-form-item label="配置名">
          <n-input
            v-model:value="form.name"
            placeholder="请输入配置名，如 site_title"
            :maxlength="128"
            show-count
          />
        </n-form-item>
        <n-form-item label="所属分组" style="margin-top: 14px">
          <n-select
            v-model:value="form.groupName"
            :options="groupOptions"
            :disabled="form.id > 0"
            filterable
            tag
            clearable
            :placeholder="
              form.id > 0
                ? '所属分组创建后不可修改'
                : '选择现有分组，或直接输入新分组后回车'
            "
          />
        </n-form-item>
        <n-form-item label="备注" style="margin-top: 14px">
          <n-input
            v-model:value="form.remarks"
            type="textarea"
            placeholder="说明配置含义、单位与使用位置"
            :maxlength="500"
            show-count
            :autosize="{ minRows: 2, maxRows: 5 }"
          />
        </n-form-item>
        <n-form-item label="配置值" style="margin-top: 14px">
          <n-input
            v-model:value="form.value"
            type="textarea"
            placeholder="请输入配置值"
            :autosize="{ minRows: 4, maxRows: 12 }"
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
