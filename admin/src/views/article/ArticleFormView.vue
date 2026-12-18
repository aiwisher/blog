<script setup>
import { computed, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  NButton,
  NCard,
  NCheckbox,
  NCheckboxGroup,
  NForm,
  NFormItem,
  NInput,
  NSelect,
  NSpace,
  NText,
  useMessage,
} from "naive-ui";
import {
  createAdminArticle,
  fetchAdminArticle,
  updateAdminArticle,
} from "../../api/article";
import { fetchCategories } from "../../api/category";
import { fetchTags } from "../../api/tag";
import { buildCategoryOptions } from "../../utils/category";

const route = useRoute();
const router = useRouter();
const message = useMessage();

const articleId = computed(() => route.params.id || "");
const isEdit = computed(() => Boolean(articleId.value));

const form = ref({
  title: "",
  category_ids: [],
  tag_ids: [],
  content: "",
});
const categories = ref([]);
const tags = ref([]);
const loading = ref(false);
const submitting = ref(false);

const categoryOptions = computed(() =>
  buildCategoryOptions(categories.value)
);

async function loadOptions() {
  const [categoryData, tagData] = await Promise.all([
    fetchCategories(),
    fetchTags(),
  ]);
  categories.value = categoryData.List ?? [];
  tags.value = tagData.List ?? [];
}

async function loadArticle() {
  loading.value = true;
  try {
    const data = await fetchAdminArticle(articleId.value);
    form.value = {
      title: data.title ?? "",
      category_ids: data.category_ids ?? [],
      tag_ids: data.tag_ids ?? [],
      content: data.content ?? "",
    };
  } catch (err) {
    message.error(err.message);
  } finally {
    loading.value = false;
  }
}

async function onSubmit() {
  if (submitting.value) {
    return;
  }
  if (!form.value.title.trim()) {
    message.warning("请输入文章标题");
    return;
  }
  if (!form.value.category_ids.length) {
    message.warning("请选择文章分类（可多选）");
    return;
  }
  if (!form.value.content.trim()) {
    message.warning("请输入文章正文");
    return;
  }

  submitting.value = true;
  const payload = {
    title: form.value.title.trim(),
    content: form.value.content,
    category_ids: form.value.category_ids,
    tag_ids: form.value.tag_ids,
  };
  try {
    if (isEdit.value) {
      await updateAdminArticle(articleId.value, payload);
      message.success("文章已更新");
    } else {
      await createAdminArticle(payload);
      message.success("文章已创建");
    }
    router.push({ name: "articles" });
  } catch (err) {
    message.error(err.message);
  } finally {
    submitting.value = false;
  }
}

onMounted(async () => {
  try {
    await loadOptions();
  } catch (err) {
    message.error(err.message);
  }
  if (isEdit.value) {
    loadArticle();
  }
});
</script>

<template>
  <n-card :title="isEdit ? '编辑文章' : '新建文章'">
    <template #header-extra>
      <n-button quaternary @click="router.push({ name: 'articles' })">
        返回列表
      </n-button>
    </template>

    <n-form label-placement="top" :disabled="loading">
      <n-form-item label="标题" required>
        <n-input
          v-model:value="form.title"
          maxlength="255"
          show-count
          placeholder="请输入文章标题"
        />
      </n-form-item>

      <n-form-item label="分类（可多选）" required>
        <n-select
          v-model:value="form.category_ids"
          multiple
          :options="categoryOptions"
          placeholder="请选择一个或多个分类"
          style="max-width: 480px"
        />
      </n-form-item>

      <n-form-item label="标签">
        <n-checkbox-group
          v-if="tags.length"
          v-model:value="form.tag_ids"
        >
          <n-space>
            <n-checkbox
              v-for="item in tags"
              :key="item.id"
              :value="item.id"
              :label="item.name"
            />
          </n-space>
        </n-checkbox-group>
        <span v-else><n-text depth="3">暂无可选标签</n-text></span>
      </n-form-item>

      <n-form-item label="正文（支持 HTML）" required>
        <n-input
          v-model:value="form.content"
          type="textarea"
          :autosize="{ minRows: 14, maxRows: 32 }"
          placeholder="请输入文章正文，可使用 HTML 标签排版"
        />
      </n-form-item>

      <n-space>
        <n-button type="primary" :loading="submitting" @click="onSubmit">
          保存文章
        </n-button>
        <n-button @click="router.push({ name: 'articles' })">取消</n-button>
      </n-space>
    </n-form>
  </n-card>
</template>
