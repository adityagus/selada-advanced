<template>
  <div>
    <label
      v-if="label"
      :for="forId"
      class="block text-xs font-semibold text-slate-600 dark:text-slate-400 uppercase tracking-wider mb-1"
    >
      {{ label }}
      <span v-if="required" class="text-rose-500">*</span>
    </label>
    <slot />
    <p v-if="error" class="mt-1 text-xs font-medium text-rose-600 dark:text-rose-400">
      {{ error }}
    </p>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  label?: string
  forId?: string
  required?: boolean
  error?: string
}>()
</script>
