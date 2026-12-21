<template>
  <span
    class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold border"
    :class="badgeClass"
  >
    {{ label || status || '-' }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { getStatusBadgeClass } from '~/utils/statusBadge'

const props = defineProps<{
  status: string
  label?: string
}>()

const badgeClass = computed(() => getStatusBadgeClass(props.status))
</script>
