<!-- Знак WEXUS: узел с тремя подключёнными устройствами (из брендборда) -->
<script setup lang="ts">
withDefaults(defineProps<{ color?: string; label?: string }>(), { color: 'currentColor', label: '' })
</script>

<template>
  <svg viewBox="14.8 10.8 70.4 60.4" :role="label ? 'img' : undefined" :aria-label="label || undefined" :aria-hidden="label ? undefined : 'true'">
    <circle cx="50" cy="50" r="9" fill="#00C2B8" />
    <circle cx="50" cy="14" r="3.2" :fill="color" />
    <circle cx="82" cy="68" r="3.2" :fill="color" />
    <circle cx="18" cy="68" r="3.2" :fill="color" />
    <line x1="50" y1="50" x2="50" y2="18" :stroke="color" stroke-width="2.4" />
    <line x1="50" y1="50" x2="79" y2="66" :stroke="color" stroke-width="2.4" />
    <line x1="50" y1="50" x2="21" y2="66" :stroke="color" stroke-width="2.4" />
  </svg>
</template>
