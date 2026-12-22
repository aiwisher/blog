<script setup>
import { theme, toggleTheme } from "../utils/theme";
import PixelIcon from "./PixelIcon.vue";
</script>

<template>
  <button
    class="theme-toggle"
    type="button"
    role="switch"
    :aria-checked="theme === 'dark'"
    :aria-label="theme === 'dark' ? '切换到日间模式' : '切换到夜间模式'"
    :title="theme === 'dark' ? '切换到日间模式' : '切换到夜间模式'"
    @click="toggleTheme"
  >
    <span class="theme-toggle-track" :class="{ 'is-dark': theme === 'dark' }">
      <span class="theme-toggle-thumb">
        <PixelIcon :name="theme === 'dark' ? 'moon' : 'sun'" :size="14" />
      </span>
    </span>
    <span class="theme-toggle-label">{{ theme === "dark" ? "NIGHT" : "DAY" }}</span>
  </button>
</template>
