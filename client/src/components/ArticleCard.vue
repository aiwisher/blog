<script setup>
import { computed } from "vue";
import { RouterLink, useRouter } from "vue-router";
import PixelIcon from "./PixelIcon.vue";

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
        <PixelIcon name="user" :size="14" />
        {{ item.author }}
      </span>
      <span class="meta-item">
        <PixelIcon name="calendar" :size="14" />
        {{ formatDate(item.created_at) }}
      </span>
      <span class="meta-item">
        <PixelIcon name="eye" :size="14" />
        {{ item.view_count }}
      </span>
    </div>
    <div v-if="tagList.length > 0" class="article-tags">
      <PixelIcon class="tag-icon" name="tag" :size="14" />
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
