<script setup>
import { computed } from "vue";
import { RouterLink, useRouter } from "vue-router";

const props = defineProps({
  item: { type: Object, required: true },
});

const router = useRouter();

const dateFmt = new Intl.DateTimeFormat("zh-CN", {
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});

const tagList = computed(() =>
  Array.isArray(props.item.tags) ? props.item.tags : []
);

function formatDate(value) {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "" : dateFmt.format(date);
}

function goTag(tagId) {
  router.push({ name: "home", query: { tagId } });
}
</script>

<template>
  <article class="article-card">
    <RouterLink
      class="article-title"
      :to="{ name: 'article', params: { id: item.id } }"
    >
      {{ item.title }}
    </RouterLink>
    <div class="article-meta">
      <span class="meta-item">
        <svg class="meta-icon" viewBox="0 0 24 24" aria-hidden="true">
          <circle cx="12" cy="8" r="3.4" />
          <path d="M4.8 19.6c1.1-3.1 3.8-4.8 7.2-4.8s6.1 1.7 7.2 4.8" />
        </svg>
        {{ item.author }}
      </span>
      <span class="meta-item">
        <svg class="meta-icon" viewBox="0 0 24 24" aria-hidden="true">
          <rect x="3.5" y="5" width="17" height="15.5" rx="2.5" />
          <path d="M8 3v4M16 3v4M3.5 10.5h17" />
        </svg>
        {{ formatDate(item.created_at) }}
      </span>
      <span class="meta-item">
        <svg class="meta-icon" viewBox="0 0 24 24" aria-hidden="true">
          <path d="M2.8 12S6.2 5.8 12 5.8 21.2 12 21.2 12 17.8 18.2 12 18.2 2.8 12 2.8 12Z" />
          <circle cx="12" cy="12" r="2.8" />
        </svg>
        {{ item.view_count }}
      </span>
    </div>
    <div v-if="tagList.length > 0" class="article-tags">
      <svg class="meta-icon tag-icon" viewBox="0 0 24 24" aria-hidden="true">
        <path d="M3.5 11.2V4.5a1 1 0 0 1 1-1h6.7a1 1 0 0 1 .7.3l8.1 8.1a1 1 0 0 1 0 1.4l-6.7 6.7a1 1 0 0 1-1.4 0l-8.1-8.1a1 1 0 0 1-.3-.7Z" />
        <circle cx="7.8" cy="7.8" r="1.2" />
      </svg>
      <button
        v-for="tag in tagList"
        :key="tag.id"
        type="button"
        class="article-tag"
        @click="goTag(tag.id)"
      >
        {{ tag.name }}
      </button>
    </div>
  </article>
</template>
