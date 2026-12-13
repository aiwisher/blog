<script setup>
defineProps({
  items: { type: Array, default: () => [] },
  error: { type: String, default: "" },
});
</script>

<template>
  <section class="panel">
    <h3 class="panel-title">标签</h3>
    <p v-if="error" class="panel-hint error">{{ error }}</p>
    <p v-else-if="items.length === 0" class="panel-hint">暂无标签</p>
    <div v-else class="tag-cloud">
      <span v-for="tag in items" :key="tag.id" class="tag">{{ tag.name }}</span>
    </div>
  </section>
</template>
