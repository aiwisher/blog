<script setup>
import { computed } from "vue";
import { RouterLink } from "vue-router";

const props = defineProps({
  item: { type: Object, required: true },
});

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
</script>

<template>
  <RouterLink
    class="article-card"
    :to="{ name: 'article', params: { id: item.id } }"
  >
    <h2 class="article-title">{{ item.title }}</h2>
    <div class="article-meta">
      <span>作者：{{ item.author }}</span>
      <span>{{ formatDate(item.created_at) }}</span>
      <span>阅读 {{ item.view_count }}</span>
    </div>
    <div v-if="tagList.length > 0" class="tags">
      <span v-for="tag in tagList" :key="tag.id" class="tag">
        {{ tag.name }}
      </span>
    </div>
  </RouterLink>
</template>
