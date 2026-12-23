<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  NAlert,
  NAvatar,
  NButton,
  NCard,
  NDynamicTags,
  NForm,
  NFormItem,
  NInput,
  NSpin,
  useMessage,
} from "naive-ui";
import { fetchCategories } from "../../api/category";
import { fetchTags } from "../../api/tag";
import {
  fetchProfile,
  fetchProfileArticles,
  updateProfile,
  uploadAvatar,
} from "../../api/profile";
import { profileStore } from "../../utils/profileStore";
import { siteConfig } from "../../utils/siteConfig";
import { refreshTab, removeTab } from "../../utils/tabsStore";

const route = useRoute();
const router = useRouter();
const message = useMessage();
const tabKey = route.fullPath;

const loading = ref(false);
const saving = ref(false);
const uploading = ref(false);
const error = ref("");
const articlesError = ref("");
const ownArticles = ref([]);
const categories = ref([]);
const tags = ref([]);
const avatarInput = ref(null);

const articleFilter = ref("");
const pickerOpen = ref(false);
const expandedCategories = reactive({});

const form = reactive({
  nickname: "",
  avatar: "",
  signature: "",
  address: "",
  github: "",
  education: "",
  work_experience: "",
  social_accounts: [],
  tech_fields: [],
  hobbies: [],
  pinned_ids: [],
});

const initial = computed(() =>
  (form.nickname || "A").slice(0, 1).toUpperCase()
);

function fillForm(data) {
  form.nickname = data.nickname || "";
  profileStore.nickname = form.nickname;
  form.avatar = data.avatar || "";
  profileStore.avatar = form.avatar;
  form.signature = data.signature || "";
  form.address = data.address || "";
  form.github = data.github || "";
  form.education = data.education || "";
  form.work_experience = data.work_experience || "";
  form.social_accounts = (data.social_accounts || []).map((item) => ({
    name: item.name,
    url: item.url,
  }));
  form.tech_fields = [...(data.tech_fields || [])];
  form.hobbies = [...(data.hobbies || [])];
  form.pinned_ids = (data.pinned_articles || []).map((item) => item.id);
}

const categoryMap = computed(
  () => new Map(categories.value.map((item) => [item.id, item]))
);
const tagMap = computed(() => new Map(tags.value.map((item) => [item.id, item])));

// 取某篇文章所属分类及所有父级分类名，用于搜索。
function categoryNamesOf(categoryId) {
  const names = [];
  let current = categoryMap.value.get(categoryId);
  while (current) {
    names.push(current.name);
    current = current.parent_id
      ? categoryMap.value.get(current.parent_id)
      : null;
  }
  return names;
}

const searchKeyword = computed(() => articleFilter.value.trim().toLowerCase());
const searchResults = computed(() => {
  const key = searchKeyword.value;
  if (!key) {
    return [];
  }
  return ownArticles.value.filter((article) => {
    const parts = [
      article.title || "",
      ...categoryNamesOf(article.category_id),
      ...(article.tag_ids || []).map((id) => tagMap.value.get(id)?.name || ""),
    ];
    return parts.some((text) => text.toLowerCase().includes(key));
  });
});

// 分类树：按 parent_id 递归组装任意层级，文章挂在所属分类下。
const pickerTree = computed(() => {
  const byCategory = new Map();
  for (const category of categories.value) {
    byCategory.set(category.id, []);
  }
  const uncategorized = [];
  for (const article of ownArticles.value) {
    if (byCategory.has(article.category_id)) {
      byCategory.get(article.category_id).push(article);
    } else {
      uncategorized.push(article);
    }
  }

  const nodes = new Map();
  for (const category of categories.value) {
    nodes.set(category.id, {
      ...category,
      articles: byCategory.get(category.id) || [],
      children: [],
      total: 0,
    });
  }
  const roots = [];
  for (const category of categories.value) {
    const node = nodes.get(category.id);
    const parent = nodes.get(category.parent_id);
    if (category.parent_id > 0 && parent) {
      parent.children.push(node);
    } else {
      roots.push(node);
    }
  }

  // 递归统计每个分类及其后代的文章总数，并剪掉完全没有文章的分支。
  const build = (node) => {
    node.children = node.children.filter((child) => build(child));
    node.total =
      node.articles.length +
      node.children.reduce((sum, child) => sum + child.total, 0);
    return node.total > 0;
  };
  const visibleRoots = roots.filter((root) => build(root));

  return { roots: visibleRoots, uncategorized };
});

// 按当前展开状态把分类树压平成要渲染的列表，每一项带上层级深度。
const visiblePickerNodes = computed(() => {
  const rows = [];
  const walk = (nodes, depth) => {
    for (const node of nodes) {
      rows.push({ ...node, depth, hasChildren: node.children.length > 0 });
      if (expandedCategories[node.id]) {
        walk(node.children, depth + 1);
      }
    }
  };
  walk(pickerTree.value.roots, 0);
  return rows;
});

function toggleCategory(key) {
  expandedCategories[key] = !expandedCategories[key];
}

function onDocumentClick(event) {
  if (pickerOpen.value && !event.target.closest(".pinned-picker")) {
    pickerOpen.value = false;
  }
}

function isPinned(articleId) {
  return form.pinned_ids.includes(articleId);
}

function articleTitle(articleId) {
  return (
    ownArticles.value.find((item) => item.id === articleId)?.title ||
    `文章 #${articleId}`
  );
}

function togglePinned(articleId) {
  const index = form.pinned_ids.indexOf(articleId);
  if (index >= 0) {
    form.pinned_ids.splice(index, 1);
    return;
  }
  if (form.pinned_ids.length >= 10) {
    message.warning("最多置顶 10 篇文章");
    return;
  }
  form.pinned_ids.push(articleId);
}

function removePinned(index) {
  form.pinned_ids.splice(index, 1);
}

function addSocial() {
  if (form.social_accounts.length >= 10) {
    message.warning("最多添加 10 个社交账号");
    return;
  }
  form.social_accounts.push({ name: "", url: "" });
}

function removeSocial(index) {
  form.social_accounts.splice(index, 1);
}

async function loadData() {
  loading.value = true;
  error.value = "";
  try {
    const [profileResult, articleResult, categoryResult, tagResult] =
      await Promise.allSettled([
        fetchProfile(),
        fetchProfileArticles(),
        fetchCategories(),
        fetchTags(),
      ]);
    if (profileResult.status !== "fulfilled") {
      throw profileResult.reason;
    }
    fillForm(profileResult.value);

    if (articleResult.status === "fulfilled") {
      ownArticles.value = articleResult.value.List ?? [];
      articlesError.value = "";
    } else {
      ownArticles.value = [];
      articlesError.value = "我的文章加载失败，请刷新页面重试。";
    }
    categories.value =
      categoryResult.status === "fulfilled"
        ? categoryResult.value.List ?? []
        : [];
    tags.value =
      tagResult.status === "fulfilled" ? tagResult.value.List ?? [] : [];
  } catch (err) {
    error.value = err.message;
    message.error(err.message);
  } finally {
    loading.value = false;
  }
}

function onAvatarClick() {
  if (!uploading.value) {
    avatarInput.value?.click();
  }
}

async function onAvatarChange(event) {
  const file = event.target.files?.[0];
  event.target.value = "";
  if (!file) {
    return;
  }
  if (file.size > siteConfig.avatar_max_size_mb * 1024 * 1024) {
    message.warning(`头像大小不能超过 ${siteConfig.avatar_max_size_mb}MB`);
    return;
  }
  uploading.value = true;
  try {
    const data = await uploadAvatar(file);
    form.avatar = data.avatar;
    profileStore.avatar = data.avatar;
    message.success("头像上传成功");
  } catch (err) {
    message.error(err.message);
  } finally {
    uploading.value = false;
  }
}

async function onSubmit() {
  if (saving.value) {
    return;
  }
  const nickname = form.nickname.trim();
  if (!nickname) {
    message.warning("请输入昵称");
    return;
  }
  saving.value = true;
  try {
    await updateProfile({
      nickname,
      signature: form.signature,
      address: form.address,
      github: form.github,
      education: form.education,
      work_experience: form.work_experience,
      social_accounts: form.social_accounts.filter((item) => item.url.trim()),
      tech_fields: form.tech_fields,
      hobbies: form.hobbies,
      pinned_article_ids: form.pinned_ids,
    });
    const storedUser = JSON.parse(localStorage.getItem("user") || "{}");
    storedUser.nickname = nickname;
    localStorage.setItem("user", JSON.stringify(storedUser));
    profileStore.nickname = nickname;
    message.success("个人信息已保存");
    await router.push({ name: "profile" });
    removeTab(tabKey);
    refreshTab("/admin/profile");
  } catch (err) {
    message.error(err.message);
  } finally {
    saving.value = false;
  }
}

onMounted(() => {
  loadData();
  document.addEventListener("click", onDocumentClick);
});

onBeforeUnmount(() => {
  document.removeEventListener("click", onDocumentClick);
});
</script>

<template>
  <div class="profile-edit-page">
    <div class="profile-edit-bar">
      <n-button quaternary @click="router.push({ name: 'profile' })">
        ← 返回个人资料
      </n-button>
    </div>

    <n-spin :show="loading">
      <n-alert v-if="error" type="error" class="profile-edit-alert">
        {{ error }}
      </n-alert>

      <n-card title="编辑个人资料">
        <n-form label-placement="top">
          <n-form-item label="昵称">
            <n-input
              v-model:value="form.nickname"
              maxlength="30"
              show-count
              placeholder="请输入昵称"
            />
          </n-form-item>

          <n-form-item label="头像">
            <div class="avatar-editor">
              <n-avatar
                v-if="form.avatar"
                round
                :size="88"
                :src="form.avatar"
                class="avatar-preview"
              />
              <n-avatar v-else round :size="88" class="avatar-preview">
                {{ initial }}
              </n-avatar>
              <div class="avatar-actions">
                <n-button :loading="uploading" @click="onAvatarClick">
                  上传头像
                </n-button>
                <input
                  ref="avatarInput"
                  class="file-input-hidden"
                  type="file"
                  accept="image/png,image/jpeg,image/webp,image/gif"
                  :disabled="uploading"
                  @change="onAvatarChange"
                />
                <p class="field-hint">
                  支持 {{ siteConfig.allowed_extensions.join("、") }}，大小不超过
                  {{ siteConfig.avatar_max_size_mb }}MB。
                </p>
              </div>
            </div>
          </n-form-item>

          <n-form-item label="个性签名">
            <n-input
              v-model:value="form.signature"
              maxlength="120"
              show-count
              placeholder="一句话介绍自己"
            />
          </n-form-item>

          <div class="field-row">
            <n-form-item label="现居地址">
              <n-input
                v-model:value="form.address"
                maxlength="100"
                placeholder="例如：上海"
              />
            </n-form-item>
            <n-form-item label="GitHub 账号">
              <n-input
                v-model:value="form.github"
                maxlength="120"
                placeholder="用户名或主页链接"
              />
            </n-form-item>
          </div>

          <n-form-item label="个人履历（工作经历与就业情况）">
            <n-input
              v-model:value="form.work_experience"
              type="textarea"
              :rows="5"
              placeholder="例如：2025.07 至今 某公司 后端开发工程师，负责…"
            />
          </n-form-item>

          <n-form-item label="毕业院校 / 求学经历">
            <n-input
              v-model:value="form.education"
              type="textarea"
              :rows="4"
              placeholder="例如：2022 - 2026 某某大学 计算机科学与技术 本科"
            />
          </n-form-item>

          <n-form-item label="技术领域">
            <div class="field-block">
              <n-dynamic-tags v-model:value="form.tech_fields" :max="20" />
              <p class="field-hint">最多 20 项，每项不超过 30 个字。</p>
            </div>
          </n-form-item>

          <n-form-item label="兴趣爱好">
            <div class="field-block">
              <n-dynamic-tags v-model:value="form.hobbies" :max="20" />
              <p class="field-hint">最多 20 项，每项不超过 30 个字。</p>
            </div>
          </n-form-item>

          <n-form-item label="个人置顶（最多 10 篇）">
            <div class="field-block">
              <div v-if="form.pinned_ids.length > 0" class="pinned-selected">
                <div
                  v-for="(id, index) in form.pinned_ids"
                  :key="id"
                  class="pinned-selected-item"
                >
                  <span class="pinned-order">{{ index + 1 }}</span>
                  <span class="pinned-selected-title">
                    {{ articleTitle(id) }}
                  </span>
                  <n-button
                    size="tiny"
                    quaternary
                    type="error"
                    @click="removePinned(index)"
                  >
                    移除
                  </n-button>
                </div>
              </div>
              <p v-else class="field-hint">尚未选择置顶文章。</p>

              <p v-if="articlesError" class="field-hint error-text">
                {{ articlesError }}
              </p>

              <div class="pinned-picker">
                <n-button @click="pickerOpen = !pickerOpen">
                  {{ pickerOpen ? "收起选择面板" : "选择置顶文章" }}
                  （{{ form.pinned_ids.length }}/10）
                </n-button>

                <div v-if="pickerOpen" class="pinned-picker-panel">
                  <n-input
                    v-model:value="articleFilter"
                    clearable
                    placeholder="输入文章标题、标签或分类搜索…"
                  />

                  <div v-if="articlesError" class="field-hint error-text">
                    {{ articlesError }}
                  </div>
                  <div
                    v-else-if="ownArticles.length === 0"
                    class="field-hint"
                  >
                    你还没有自己的文章。
                  </div>
                  <div v-else-if="searchKeyword" class="picker-search">
                    <p
                      v-if="searchResults.length === 0"
                      class="field-hint"
                    >
                      没有匹配的文章。
                    </p>
                    <template v-else>
                      <p class="field-hint">
                        找到 {{ searchResults.length }} 篇文章，点击标题加入置顶
                      </p>
                      <div class="picker-article-list">
                        <button
                          v-for="article in searchResults"
                          :key="article.id"
                          type="button"
                          class="picker-article"
                          :class="{ 'is-pinned': isPinned(article.id) }"
                          :disabled="
                            !isPinned(article.id) &&
                            form.pinned_ids.length >= 10
                          "
                          @click="togglePinned(article.id)"
                        >
                          <span class="picker-article-title">
                            {{ article.title }}
                          </span>
                          <span class="picker-article-action">
                            {{ isPinned(article.id) ? "已置顶" : "置顶" }}
                          </span>
                        </button>
                      </div>
                    </template>
                  </div>
                  <div v-else class="picker-tree">
                    <div
                      v-for="node in visiblePickerNodes"
                      :key="node.id"
                      class="picker-node"
                    >
                      <button
                        type="button"
                        class="picker-category"
                        :style="{ paddingLeft: `${8 + node.depth * 16}px` }"
                        @click="toggleCategory(node.id)"
                      >
                        <span class="picker-caret">
                          {{
                            node.hasChildren
                              ? expandedCategories[node.id]
                                ? "▾"
                                : "▸"
                              : ""
                          }}
                        </span>
                        <span class="picker-name">{{ node.name }}</span>
                        <span class="picker-count">{{ node.total }} 篇</span>
                      </button>
                      <div
                        v-if="
                          expandedCategories[node.id] &&
                          node.articles.length > 0
                        "
                        class="picker-article-list"
                        :style="{ paddingLeft: `${24 + node.depth * 16}px` }"
                      >
                        <button
                          v-for="article in node.articles"
                          :key="article.id"
                          type="button"
                          class="picker-article"
                          :class="{ 'is-pinned': isPinned(article.id) }"
                          :disabled="
                            !isPinned(article.id) &&
                            form.pinned_ids.length >= 10
                          "
                          @click="togglePinned(article.id)"
                        >
                          <span class="picker-article-title">
                            {{ article.title }}
                          </span>
                          <span class="picker-article-action">
                            {{ isPinned(article.id) ? "已置顶" : "置顶" }}
                          </span>
                        </button>
                      </div>
                    </div>

                    <div
                      v-if="pickerTree.uncategorized.length > 0"
                      class="picker-node"
                    >
                      <button
                        type="button"
                        class="picker-category"
                        @click="toggleCategory('uncategorized')"
                      >
                        <span class="picker-caret">
                          {{
                            expandedCategories.uncategorized ? "▾" : "▸"
                          }}
                        </span>
                        <span class="picker-name">未分类</span>
                        <span class="picker-count">
                          {{ pickerTree.uncategorized.length }} 篇
                        </span>
                      </button>
                      <div
                        v-if="expandedCategories.uncategorized"
                        class="picker-article-list"
                      >
                        <button
                          v-for="article in pickerTree.uncategorized"
                          :key="article.id"
                          type="button"
                          class="picker-article"
                          :class="{ 'is-pinned': isPinned(article.id) }"
                          :disabled="
                            !isPinned(article.id) &&
                            form.pinned_ids.length >= 10
                          "
                          @click="togglePinned(article.id)"
                        >
                          <span class="picker-article-title">
                            {{ article.title }}
                          </span>
                          <span class="picker-article-action">
                            {{ isPinned(article.id) ? "已置顶" : "置顶" }}
                          </span>
                        </button>
                      </div>
                    </div>
                  </div>

                  <div class="picker-footer">
                    <span>已选 {{ form.pinned_ids.length }} / 10</span>
                    <n-button
                      type="primary"
                      size="small"
                      @click="pickerOpen = false"
                    >
                      完成
                    </n-button>
                  </div>
                </div>
              </div>

              <p class="field-hint">
                支持按文章标题、标签或分类搜索；点击文章即可加入置顶，再次点击可取消，最多 10 篇。
              </p>
            </div>
          </n-form-item>

          <n-form-item label="社交账号展示栏">
            <div class="field-block">
              <div
                v-for="(item, index) in form.social_accounts"
                :key="index"
                class="social-row"
              >
                <n-input
                  v-model:value="item.name"
                  maxlength="30"
                  placeholder="平台名称，如 微博"
                />
                <n-input
                  v-model:value="item.url"
                  maxlength="255"
                  placeholder="账号或主页信息，如微信号、QQ 号"
                />
                <n-button type="error" secondary @click="removeSocial(index)">
                  删除
                </n-button>
              </div>
              <n-button dashed @click="addSocial">
                + 添加社交账号
              </n-button>
              <p class="field-hint">
                最多 10 个，仅作展示，未填写内容的条目会被忽略。
              </p>
            </div>
          </n-form-item>
        </n-form>

        <template #footer>
          <div class="profile-edit-actions">
            <n-button @click="router.push({ name: 'profile' })">取消</n-button>
            <n-button
              type="primary"
              :loading="saving"
              :disabled="uploading"
              @click="onSubmit"
            >
              保存
            </n-button>
          </div>
        </template>
      </n-card>
    </n-spin>
  </div>
</template>

<style scoped>
.profile-edit-page {
  max-width: 860px;
}

.profile-edit-bar {
  margin-bottom: 12px;
}

.profile-edit-alert {
  margin-bottom: 16px;
}

.avatar-editor {
  display: flex;
  align-items: center;
  gap: 20px;
}

.avatar-preview {
  flex-shrink: 0;
  border: 3px solid #fff;
  box-shadow: 0 0 0 1px #f0c9dc, 0 8px 20px rgba(15, 23, 42, 0.1);
}

.avatar-actions {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
}

.file-input-hidden {
  display: none;
}

.field-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 16px;
}

.field-block {
  width: 100%;
}

.field-hint {
  margin: 6px 0 0;
  color: #a185a2;
  font-size: 12px;
}

.error-text {
  color: #d9436b;
}

.pinned-selected {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-bottom: 8px;
}

.pinned-selected-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 10px;
  border: 1px solid #f0c9dc;
  border-radius: 8px;
}

.pinned-order {
  width: 22px;
  height: 22px;
  display: grid;
  place-items: center;
  border-radius: 6px;
  background: #ffe2ee;
  color: #dd4a86;
  font-size: 12px;
  font-weight: 700;
}

.pinned-selected-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
}

.pinned-picker {
  position: relative;
}

.pinned-picker-panel {
  margin-top: 8px;
  padding: 12px;
  border: 1px solid #f0c9dc;
  border-radius: 8px;
  background: #fff;
}

.picker-search {
  margin-top: 8px;
}

.picker-article-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-top: 6px;
}

.picker-node {
  margin-top: 4px;
}

.picker-category,
.picker-article {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 8px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  font: inherit;
  font-size: 13px;
  text-align: left;
  cursor: pointer;
}

.picker-category:hover,
.picker-article:hover:not(:disabled) {
  background: #ffeef6;
}

.picker-category.is-sub {
  padding-left: 24px;
}

.picker-caret {
  width: 14px;
  color: #7a6078;
}

.picker-name {
  flex: 1;
  min-width: 0;
}

.picker-count {
  color: #a185a2;
  font-size: 12px;
}

.picker-children {
  margin-left: 12px;
  padding-left: 8px;
  border-left: 1px solid #f0c9dc;
}

.picker-article-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.picker-article-action {
  color: #dd4a86;
  font-size: 12px;
  white-space: nowrap;
}

.picker-article.is-pinned {
  background: #ffeef6;
}

.picker-article.is-pinned .picker-article-action {
  color: #7a6078;
}

.picker-article:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

.picker-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid #f6d3e3;
  color: #7a6078;
  font-size: 12px;
}

.social-row {
  display: grid;
  grid-template-columns: 160px minmax(0, 1fr) auto;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.profile-edit-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

@media (max-width: 768px) {
  .field-row,
  .social-row {
    grid-template-columns: 1fr;
  }
}
</style>
