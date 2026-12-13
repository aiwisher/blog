<script setup>
import { computed } from "vue";

const props = defineProps({
  items: { type: Array, default: () => [] },
  error: { type: String, default: "" },
  activeId: { type: Number, default: 0 },
});

const emit = defineEmits(["select"]);

const tree = computed(() => {
  const roots = props.items.filter((item) => item.parent_id === 0);
  return roots.map((root) => ({
    ...root,
    children: props.items.filter((item) => item.parent_id === root.id),
  }));
});

function select(categoryId) {
  emit("select", categoryId);
}
</script>

<template>
  <section class="panel">
    <h3 class="panel-title">分类</h3>
    <p v-if="error" class="panel-hint error">{{ error }}</p>
    <template v-else>
      <button
        type="button"
        class="category-btn all"
        :class="{ active: activeId === 0 }"
        @click="select(0)"
      >
        全部
      </button>
      <p v-if="items.length === 0" class="panel-hint">暂无分类</p>
      <ul v-else class="category-list">
        <li v-for="root in tree" :key="root.id" class="category-group">
          <button
            type="button"
            class="category-btn is-root"
            :class="{ active: activeId === root.id }"
            @click="select(root.id)"
          >
            {{ root.name }}
          </button>
          <ul v-if="root.children.length > 0" class="category-children">
            <li v-for="child in root.children" :key="child.id">
              <button
                type="button"
                class="category-btn"
                :class="{ active: activeId === child.id }"
                @click="select(child.id)"
              >
                {{ child.name }}
              </button>
            </li>
          </ul>
        </li>
      </ul>
    </template>
  </section>
</template>
