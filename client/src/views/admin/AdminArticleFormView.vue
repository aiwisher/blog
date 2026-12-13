<script setup>
import { computed, onMounted, ref } from "vue";
import { RouterLink, useRoute, useRouter } from "vue-router";
import {
  createAdminArticle,
  fetchAdminArticle,
  fetchCategories,
  fetchTags,
  updateAdminArticle,
} from "../../api/blog";

const route = useRoute();
const router = useRouter();

const articleId = computed(() => route.params.id || "");
const isEdit = computed(() => Boolean(articleId.value));

const form = ref({
  title: "",
  content: "",
  category_id: 0,
  tag_ids: [],
});
const categories = ref([]);
const tags = ref([]);
const loading = ref(false);
const submitting = ref(false);
const error = ref("");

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
  error.value = "";
  try {
    const data = await fetchAdminArticle(articleId.value);
    form.value = {
      title: data.title ?? "",
      content: data.content ?? "",
      category_id: data.category_id ?? 0,
      tag_ids: data.tag_ids ?? [],
    };
  } catch (err) {
    error.value = err.message;
  } finally {
    loading.value = false;
  }
}

async function onSubmit() {
  if (submitting.value) {
    return;
  }
  if (!form.value.title.trim()) {
    error.value = "请输入文章标题";
    return;
  }
  if (!form.value.category_id) {
    error.value = "请选择文章分类";
    return;
  }
  if (!form.value.content.trim()) {
    error.value = "请输入文章正文";
    return;
  }

  submitting.value = true;
  error.value = "";
  const payload = {
    title: form.value.title.trim(),
    content: form.value.content,
    category_id: Number(form.value.category_id),
    tag_ids: form.value.tag_ids,
  };
  try {
    if (isEdit.value) {
      await updateAdminArticle(articleId.value, payload);
    } else {
      await createAdminArticle(payload);
    }
    router.push({ name: "admin-articles" });
  } catch (err) {
    error.value = err.message;
  } finally {
    submitting.value = false;
  }
}

onMounted(async () => {
  document.title = `${isEdit.value ? "编辑文章" : "新建文章"} - 博客后台`;
  try {
    await loadOptions();
  } catch (err) {
    error.value = err.message;
  }
  if (isEdit.value) {
    loadArticle();
  }
});
</script>

<template>
  <section class="admin-panel admin-form-panel">
    <div class="admin-form-head">
      <RouterLink class="back-link" :to="{ name: 'admin-articles' }">
        ← 返回文章列表
      </RouterLink>
      <h2 class="admin-form-title">
        {{ isEdit ? "编辑文章" : "新建文章" }}
      </h2>
    </div>

    <div v-if="error" class="error-box">
      <p>{{ error }}</p>
      <button
        v-if="isEdit && !form.title"
        class="btn"
        type="button"
        @click="loadArticle"
      >
        重新加载
      </button>
    </div>

    <p v-else-if="loading" class="empty">加载中…</p>

    <form v-else class="admin-form" @submit.prevent="onSubmit">
      <label class="admin-field">
        <span>标题</span>
        <input
          v-model="form.title"
          class="admin-input admin-input-block"
          type="text"
          maxlength="255"
          placeholder="请输入文章标题"
        />
      </label>

      <div class="admin-form-row">
        <label class="admin-field">
          <span>分类</span>
          <select v-model.number="form.category_id" class="admin-select admin-input-block">
            <option :value="0" disabled>请选择分类</option>
            <option v-for="item in categories" :key="item.id" :value="item.id">
              {{ item.name }}
            </option>
          </select>
        </label>

        <div class="admin-field">
          <span>标签</span>
          <div v-if="tags.length === 0" class="admin-hint">暂无可选标签</div>
          <div v-else class="admin-tag-picker">
            <label
              v-for="item in tags"
              :key="item.id"
              class="admin-tag-option"
              :class="{ 'is-checked': form.tag_ids.includes(item.id) }"
            >
              <input v-model="form.tag_ids" type="checkbox" :value="item.id" />
              {{ item.name }}
            </label>
          </div>
        </div>
      </div>

      <label class="admin-field">
        <span>正文（支持 HTML）</span>
        <textarea
          v-model="form.content"
          class="admin-textarea"
          rows="16"
          placeholder="请输入文章正文，可使用 HTML 标签排版"
        ></textarea>
      </label>

      <div class="admin-form-actions">
        <button class="btn btn-primary" type="submit" :disabled="submitting">
          {{ submitting ? "保存中…" : "保存文章" }}
        </button>
        <RouterLink class="btn" :to="{ name: 'admin-articles' }">
          取消
        </RouterLink>
      </div>
    </form>
  </section>
</template>
