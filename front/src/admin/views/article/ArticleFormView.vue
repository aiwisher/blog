<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import Vditor from "vditor";
import "vditor/dist/index.css";
import {
  NButton,
  NCard,
  NCheckbox,
  NCheckboxGroup,
  NDynamicTags,
  NForm,
  NFormItem,
  NInput,
  NModal,
  NSelect,
  NSpace,
  NText,
  useMessage,
} from "naive-ui";
import {
  aiAssistArticle,
  createAdminArticle,
  fetchAdminArticle,
  updateAdminArticle,
  uploadArticleImage,
} from "../../api/article";
import { fetchCategories } from "../../api/category";
import { fetchAdminConfigs } from "../../api/config";
import { createAdminTag, fetchTags } from "../../api/tag";
import { buildCategoryOptions } from "../../utils/category";
import { siteConfig } from "../../utils/siteConfig";
import { refreshTab, removeTab, setTabDirtyGetter } from "../../utils/tabsStore";

const route = useRoute();
const router = useRouter();
const message = useMessage();

// 页签缓存的组件实例会常驻，创建时固化路由信息，避免切到其他页签后响应到其他路由
const tabKey = route.fullPath;
const articleId = route.params.id || "";
const isEdit = Boolean(articleId);

const form = ref({
  title: "",
  category_id: null,
  tag_ids: [],
  new_tag_names: [],
  content: "",
});
const status = ref(1);
const categories = ref([]);
const tags = ref([]);
const loading = ref(false);
const submitting = ref(false);
const submittingStatus = ref(null);
const aiLoading = ref("");
const aiPromptModalVisible = ref(false);
const aiPromptInput = ref("");
const aiPromptMode = ref("polish");
const editorEl = ref(null);
let vditor = null;
let editorReady = false;
let articleLoaded = false;
let savedSnapshot = "";

function currentContent() {
  return editorReady && vditor ? vditor.getValue() : form.value.content;
}

function captureSnapshot() {
  return JSON.stringify({
    title: form.value.title,
    category_id: form.value.category_id ?? 0,
    tag_ids: [...form.value.tag_ids].sort((a, b) => a - b),
    new_tag_names: form.value.new_tag_names
      .map((name) => (name ?? "").trim())
      .filter(Boolean),
    content: currentContent(),
  });
}

function markClean() {
  savedSnapshot = captureSnapshot();
}

function isDirty() {
  return captureSnapshot() !== savedSnapshot;
}

function handleBeforeUnload(event) {
  if (!isDirty()) {
    return;
  }
  event.preventDefault();
  event.returnValue = "";
}

markClean();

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
    const data = await fetchAdminArticle(articleId);
    form.value = {
      title: data.title ?? "",
      category_id: data.category_id || null,
      tag_ids: data.tag_ids ?? [],
      new_tag_names: [],
      content: data.content ?? "",
    };
    status.value = data.status ?? 1;
    articleLoaded = true;
    if (editorReady) {
      vditor.setValue(form.value.content);
    }
    markClean();
  } catch (err) {
    message.error(err.message);
  } finally {
    loading.value = false;
  }
}

async function handleUpload(files) {
  const snippets = [];
  const maxMB = siteConfig.article_image_max_size_mb;
  for (const file of files) {
    if (file.size > maxMB * 1024 * 1024) {
      message.warning(`${file.name} 超过 ${maxMB}MB，已跳过`);
      continue;
    }
    try {
      const data = await uploadArticleImage(file);
      const alt = file.name.replace(/[[\]()]/g, "");
      snippets.push(`![${alt}](${data.url})`);
    } catch (err) {
      message.error(err.message);
    }
  }
  if (!snippets.length) {
    return null;
  }
  // Vditor 会把 handler 的字符串返回值当作提示信息，成功时需自行插入内容并返回 null。
  vditor.insertMD(snippets.join("\n\n"));
  message.success("图片上传成功");
  return null;
}

function initEditor() {
  vditor = new Vditor(editorEl.value, {
    height: 560,
    mode: "ir",
    cdn: "/vditor",
    placeholder: "请输入文章正文，支持 Markdown 语法",
    toolbarConfig: {
      pin: true,
    },
    cache: {
      enable: false,
    },
    counter: {
      enable: true,
    },
    upload: {
      accept: siteConfig.allowed_extensions
        .map((ext) => `image/${ext === "jpg" ? "jpeg" : ext}`)
        .join(","),
      max: siteConfig.article_image_max_size_mb * 1024 * 1024,
      handler: handleUpload,
    },
    after: () => {
      editorReady = true;
      if (form.value.content) {
        vditor.setValue(form.value.content);
      }
      // 编辑器就绪后重新记录基准，避免 Vditor 对正文格式的规范化被误判为修改。
      if (articleLoaded) {
        markClean();
      }
    },
  });
}

async function resolveTagIds() {
  const existingByName = new Map(
    tags.value.map((item) => [item.name.toLowerCase(), item.id])
  );
  const seenIds = new Set();
  const tagIds = [];
  const addId = (id) => {
    if (!seenIds.has(id)) {
      seenIds.add(id);
      tagIds.push(id);
    }
  };
  for (const id of form.value.tag_ids) {
    if (typeof id === "number" && id > 0) {
      addId(id);
    }
  }
  for (const raw of form.value.new_tag_names) {
    const name = (raw ?? "").trim();
    const key = name.toLowerCase();
    if (!name) {
      continue;
    }
    const existingId = existingByName.get(key);
    if (existingId) {
      addId(existingId);
      continue;
    }
    const data = await createAdminTag({ name });
    tags.value.push({ id: data.id, name });
    existingByName.set(key, data.id);
    addId(data.id);
  }
  return tagIds;
}

async function saveArticle(targetStatus) {
  if (submitting.value) {
    return;
  }
  const isPublished = targetStatus === 1;
  const title = form.value.title.trim();
  const content = editorReady ? vditor.getValue() : form.value.content;

  if (isPublished) {
    if (!title) {
      message.warning("请输入文章标题");
      return;
    }
    if (!form.value.category_id) {
      message.warning("请选择文章分类");
      return;
    }
    if (!content.trim()) {
      message.warning("请输入文章正文");
      return;
    }
  } else if (!title && !content.trim()) {
    message.warning("草稿至少需要填写标题或正文");
    return;
  }

  submitting.value = true;
  submittingStatus.value = targetStatus;
  try {
    const tagIds = await resolveTagIds();
    const payload = {
      title,
      content,
      category_id: form.value.category_id ?? 0,
      tag_ids: tagIds,
      status: targetStatus,
    };
    if (isEdit) {
      await updateAdminArticle(articleId, payload);
      message.success(isPublished ? "文章已发布" : "草稿已保存");
    } else {
      await createAdminArticle(payload);
      message.success(isPublished ? "文章已发布" : "草稿已保存");
    }
    await router.push({ name: "articles" });
    removeTab(tabKey);
    refreshTab("/admin/articles");
  } catch (err) {
    message.error(err.message);
  } finally {
    submitting.value = false;
    submittingStatus.value = null;
  }
}

function applyEditorContent(value) {
  form.value.content = value;
  if (editorReady && vditor) {
    vditor.setValue(value);
  }
}

async function runAIAssist(mode, prompt = "") {
  const title = form.value.title.trim();
  const content = currentContent();
  aiLoading.value = mode;
  try {
    const data = await aiAssistArticle({ title, content, mode, prompt });
    const result = (data?.content ?? "").trim();
    if (!result) {
      message.warning("AI 未返回内容，请重试");
      return;
    }
    if (mode === "complete") {
      const merged = content.trim()
        ? `${content.trimEnd()}\n\n${result}`
        : result;
      applyEditorContent(merged);
      message.success("AI 补全完成，请检查并调整内容");
    } else {
      applyEditorContent(result);
      message.success("AI 润色完成，请检查并调整内容");
    }
  } catch (err) {
    message.error(err.message);
  } finally {
    aiLoading.value = "";
  }
}

async function loadArticlePrompt(mode) {
  try {
    const data = await fetchAdminConfigs({ groupName: "ai_review" });
    const configName =
      mode === "complete"
        ? "ai.article_complete_prompt"
        : "ai.article_polish_prompt";
    const item = (data?.list ?? []).find(
      (config) => config.name === configName
    );
    return item?.value ?? "";
  } catch {
    return "";
  }
}

async function handleAIAssist(mode) {
  if (aiLoading.value) {
    return;
  }
  const title = form.value.title.trim();
  const content = currentContent();
  if (!title && !content.trim()) {
    message.warning("请先填写文章标题或正文大纲，再使用 AI 写作助手");
    return;
  }
  if (mode === "polish" && !content.trim()) {
    message.warning("请先输入需要润色的正文内容");
    return;
  }
  aiPromptMode.value = mode;
  aiPromptInput.value = await loadArticlePrompt(mode);
  aiPromptModalVisible.value = true;
}

function confirmAIAssist() {
  if (aiLoading.value) {
    return;
  }
  const mode = aiPromptMode.value;
  const prompt = aiPromptInput.value.trim();
  aiPromptModalVisible.value = false;
  runAIAssist(mode, prompt);
}

onMounted(async () => {
  setTabDirtyGetter(tabKey, isDirty);
  window.addEventListener("beforeunload", handleBeforeUnload);
  initEditor();
  try {
    await loadOptions();
  } catch (err) {
    message.error(err.message);
  }
  if (isEdit) {
    loadArticle();
  }
});

onBeforeUnmount(() => {
  setTabDirtyGetter(tabKey, null);
  window.removeEventListener("beforeunload", handleBeforeUnload);
  editorReady = false;
  vditor?.destroy();
  vditor = null;
});
</script>

<template>
  <n-card :title="isEdit ? (status === 0 ? '编辑草稿' : '编辑文章') : '新建文章'">
    <template #header-extra>
      <n-button quaternary @click="router.push({ name: 'articles' })">
        返回列表
      </n-button>
    </template>

    <n-form label-placement="top" :disabled="loading">
      <n-form-item label="标题">
        <n-input
          v-model:value="form.title"
          maxlength="255"
          show-count
          placeholder="请输入文章标题（草稿可留空）"
        />
      </n-form-item>

      <n-form-item label="分类">
        <n-select
          v-model:value="form.category_id"
          :options="categoryOptions"
          placeholder="请选择文章分类"
          style="max-width: 480px"
        />
      </n-form-item>

      <n-form-item label="标签">
        <div class="tag-editor">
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
          <span v-else><n-text depth="3">暂无已有标签</n-text></span>
          <div class="tag-new">
            <n-dynamic-tags v-model:value="form.new_tag_names" />
            <p class="tag-tip">输入新标签名后按回车添加，保存时自动创建并关联到文章。</p>
          </div>
        </div>
      </n-form-item>

      <n-form-item label="正文（支持 Markdown）">
        <div class="content-editor">
          <div class="ai-assist-bar">
            <n-button
              size="small"
              type="primary"
              secondary
              :loading="aiLoading === 'complete'"
              :disabled="Boolean(aiLoading)"
              @click="handleAIAssist('complete')"
            >
              AI 一键补全
            </n-button>
            <n-button
              size="small"
              secondary
              :loading="aiLoading === 'polish'"
              :disabled="Boolean(aiLoading)"
              @click="handleAIAssist('polish')"
            >
              AI 一键润色
            </n-button>
            <span class="ai-assist-tip">
              AI 会结合已填写的标题和正文（大纲或片段）补全/润色，生成后可继续手动调整
            </span>
          </div>
          <div ref="editorEl"></div>
          <p class="content-tip">
            支持 Markdown 语法，可通过工具栏或直接粘贴、拖拽上传图片（{{
              siteConfig.allowed_extensions.join("、")
            }}，单张不超过 {{ siteConfig.article_image_max_size_mb }}MB）。
          </p>
        </div>
      </n-form-item>

      <p class="save-tip">
        保存草稿只需填写标题或正文，草稿不会在前台展示；发布文章需填写标题、分类和正文。
      </p>
      <n-space>
        <n-button
          type="primary"
          :loading="submitting && submittingStatus === 1"
          :disabled="submitting && submittingStatus !== 1"
          @click="saveArticle(1)"
        >
          发布文章
        </n-button>
        <n-button
          :loading="submitting && submittingStatus === 0"
          :disabled="submitting && submittingStatus !== 0"
          @click="saveArticle(0)"
        >
          保存草稿
        </n-button>
        <n-button :disabled="submitting" @click="router.push({ name: 'articles' })">
          取消
        </n-button>
      </n-space>
    </n-form>

    <n-modal
      v-model:show="aiPromptModalVisible"
      preset="card"
      :title="aiPromptMode === 'complete' ? 'AI 一键补全' : 'AI 一键润色'"
      style="width: 520px"
      :mask-closable="false"
    >
      <p class="polish-hint">
        <template v-if="aiPromptMode === 'complete'">
          下面已填入当前系统默认补全提示词，你可以直接增删改成自己的写作要求（如更偏实战、多给代码示例、面向初学者等）；全部清空后提交将使用系统默认提示词。
        </template>
        <template v-else>
          下面已填入当前系统默认润色提示词，你可以直接增删改成自己的润色方向或要求；全部清空后提交将使用系统默认提示词。
        </template>
      </p>
      <n-input
        v-model:value="aiPromptInput"
        type="textarea"
        :placeholder="
          aiPromptMode === 'complete'
            ? '请输入补全提示词（留空使用系统默认提示词）'
            : '请输入润色提示词（留空使用系统默认提示词）'
        "
        :maxlength="siteConfig.article_ai_prompt_max_runes"
        show-count
        :autosize="{ minRows: 8, maxRows: 16 }"
      />
      <p class="polish-tip">
        {{
          aiPromptMode === "complete"
            ? "AI 补全生成的内容会追加到当前正文末尾，不会覆盖已有内容。"
            : "AI 润色会重写并替换当前正文内容，生成后可继续手动调整。"
        }}
      </p>
      <template #footer>
        <n-space justify="end">
          <n-button @click="aiPromptModalVisible = false">取消</n-button>
          <n-button
            type="primary"
            :loading="aiLoading === aiPromptMode"
            @click="confirmAIAssist"
          >
            {{ aiPromptMode === "complete" ? "开始补全" : "开始润色" }}
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </n-card>
</template>

<style scoped>
.tag-editor {
  width: 100%;
}

.tag-new {
  margin-top: 10px;
}

.tag-tip {
  margin: 6px 0 0;
  color: #a185a2;
  font-size: 12px;
}

.content-editor {
  width: 100%;
}

.ai-assist-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 8px;
}

.ai-assist-tip {
  color: #a185a2;
  font-size: 12px;
}

.content-tip {
  margin: 8px 0 0;
  color: #a185a2;
  font-size: 12px;
}

.save-tip {
  margin: 0 0 12px;
  color: #7a6078;
  font-size: 12px;
}

.polish-hint {
  margin: 0 0 10px;
  color: #5c455f;
  font-size: 13px;
  line-height: 1.6;
}

.polish-tip {
  margin: 8px 0 0;
  color: #a185a2;
  font-size: 12px;
}
</style>
