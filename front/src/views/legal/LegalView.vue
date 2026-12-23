<script setup>
import { computed, onMounted, ref, watchEffect } from "vue";
import { RouterLink, useRoute } from "vue-router";
import { fetchLegalDocs } from "../../api/article";
import { pageTitle } from "../../utils/siteConfig";

const route = useRoute();
const docs = ref({});
const loading = ref(true);
const loadError = ref("");

onMounted(async () => {
  try {
    const data = await fetchLegalDocs();
    docs.value = data?.docs || {};
  } catch (err) {
    loadError.value = err.message || "协议内容加载失败";
  } finally {
    loading.value = false;
  }
});

const doc = computed(
  () => docs.value[route.meta.legalDoc] || docs.value["user-agreement"] || null
);

const otherDocs = computed(() =>
  Object.values(docs.value).filter((item) => item.slug !== doc.value?.slug)
);

watchEffect(() => {
  document.title = pageTitle(doc.value?.title || "协议与规则");
});
</script>

<template>
  <main class="container legal-main">
    <article v-if="doc" class="legal-card">
      <div class="legal-head">
        <div>
          <p class="legal-eyebrow">公共聊天室 · 规则与协议</p>
          <h1 class="legal-title">{{ doc.title }}</h1>
        </div>
        <RouterLink class="back-link" to="/">← 返回首页</RouterLink>
      </div>

      <p class="legal-dates">
        更新日期：{{ doc.updatedAt }} · 生效日期：{{ doc.effectiveAt }}
      </p>

      <div class="legal-notice" role="note">{{ doc.notice }}</div>

      <section
        v-for="(section, index) in doc.sections"
        :key="index"
        :id="section.anchor || undefined"
        class="legal-section"
      >
        <h2 class="legal-heading">{{ section.heading }}</h2>
        <p v-for="(paragraph, pIndex) in section.paragraphs || []" :key="`p-${pIndex}`" class="legal-paragraph">
          {{ paragraph }}
        </p>
        <ul v-if="section.bullets?.length" class="legal-list">
          <li v-for="(bullet, bIndex) in section.bullets" :key="`b-${bIndex}`">
            {{ bullet }}
          </li>
        </ul>
        <div v-if="section.table" class="legal-table-wrap">
          <table class="legal-table">
            <thead>
              <tr>
                <th v-for="(header, hIndex) in section.table.headers" :key="`h-${hIndex}`">
                  {{ header }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(row, rIndex) in section.table.rows" :key="`r-${rIndex}`">
                <td v-for="(cell, cIndex) in row" :key="`c-${cIndex}`">
                  {{ cell }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-if="section.footnote" class="legal-footnote">{{ section.footnote }}</p>
      </section>

      <footer class="legal-footer">
        <span>其他规则：</span>
        <RouterLink v-for="item in otherDocs" :key="item.slug" :to="`/legal/${item.slug}`">
          {{ item.title }}
        </RouterLink>
      </footer>
    </article>

    <article v-else class="legal-card">
      <div class="legal-head">
        <div>
          <p class="legal-eyebrow">公共聊天室 · 规则与协议</p>
          <h1 class="legal-title">协议与规则</h1>
        </div>
        <RouterLink class="back-link" to="/">← 返回首页</RouterLink>
      </div>
      <p class="legal-paragraph">
        {{ loading ? "正在加载协议内容…" : loadError || "协议内容不存在" }}
      </p>
    </article>
  </main>
</template>

<style scoped>
.legal-main {
  max-width: 900px;
  padding-top: 30px;
  padding-bottom: 56px;
}

.legal-card {
  padding: 30px 36px 34px;
  background: var(--card-bg);
  border: 2px solid var(--pixel-line);
  border-radius: 8px;
  box-shadow: var(--pixel-shadow);
}

.legal-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.legal-eyebrow {
  margin: 0 0 6px;
  color: var(--accent-strong);
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.08em;
}

.legal-title {
  margin: 0;
  font-size: 28px;
  line-height: 1.3;
  color: var(--text);
  font-family: var(--font-display);
  font-weight: 400;
}

.legal-dates {
  margin: 10px 0 0;
  color: var(--text-tertiary);
  font-size: 12px;
}

.legal-notice {
  margin: 18px 0 8px;
  padding: 12px 14px;
  border: 2px dashed var(--border-strong);
  border-radius: 6px;
  background: var(--accent-soft);
  color: var(--text-secondary);
  font-size: 13px;
  line-height: 1.7;
}

.legal-section {
  padding-top: 8px;
}

.legal-heading {
  margin: 24px 0 10px;
  font-size: 19px;
  line-height: 1.4;
  color: var(--text);
  font-family: var(--font-display);
  font-weight: 400;
}

.legal-paragraph {
  margin: 0 0 10px;
  color: var(--text-secondary);
  font-size: 14px;
  line-height: 1.85;
}

.legal-list {
  margin: 0 0 12px;
  padding-left: 20px;
  color: var(--text-secondary);
  font-size: 14px;
  line-height: 1.85;
}

.legal-list li + li {
  margin-top: 4px;
}

.legal-footnote {
  margin: 10px 0 0;
  color: var(--text-tertiary);
  font-size: 13px;
  line-height: 1.75;
}

.legal-table-wrap {
  margin: 8px 0 14px;
  overflow-x: auto;
  border: 1px solid var(--border);
  border-radius: 10px;
}

.legal-table {
  width: 100%;
  min-width: 620px;
  border-collapse: collapse;
  font-size: 13px;
  line-height: 1.65;
}

.legal-table th,
.legal-table td {
  padding: 10px 12px;
  border-bottom: 1px solid var(--border);
  text-align: left;
  vertical-align: top;
  color: var(--text-secondary);
}

.legal-table th {
  background: var(--surface-2);
  color: var(--text);
  font-weight: 600;
  white-space: nowrap;
}

.legal-table tr:last-child td {
  border-bottom: 0;
}

.legal-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 14px;
  margin-top: 30px;
  padding-top: 16px;
  border-top: 1px dashed var(--border);
  color: var(--text-tertiary);
  font-size: 13px;
}

.legal-footer a {
  color: var(--accent-strong);
  font-weight: 600;
  text-decoration: none;
}

.legal-footer a:hover {
  text-decoration: underline;
}

@media (max-width: 640px) {
  .legal-main {
    padding-top: 16px;
    padding-bottom: 36px;
  }

  .legal-card {
    padding: 22px 18px 26px;
  }

  .legal-title {
    font-size: 22px;
  }
}
</style>
