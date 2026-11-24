<template>
  <div
    class="rounded-full overflow-hidden flex items-center justify-center shrink-0 select-none font-bold border"
    :class="[sizeClass, hasValidImage ? 'bg-slate-100 dark:bg-slate-800 border-slate-200 dark:border-slate-700' : fallbackClass, ringClass]"
  >
    <img
      v-if="hasValidImage"
      :src="resolvedSrc"
      :alt="name || 'Avatar'"
      class="w-full h-full object-cover"
      loading="lazy"
      @error="imgFailed = true"
    />
    <span v-else class="leading-none tracking-tight">{{ initials }}</span>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'

const props = withDefaults(defineProps<{
  src?: string | null
  name?: string | null
  size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl'
  ringClass?: string
}>(), {
  src: '',
  name: '',
  size: 'md',
  ringClass: ''
})

const imgFailed = ref(false)

watch(() => props.src, () => {
  imgFailed.value = false
})

const resolvedSrc = computed(() => (props.src || '').trim())
const hasValidImage = computed(() => Boolean(resolvedSrc.value) && !imgFailed.value)

const initials = computed(() => {
  const raw = (props.name || '').trim()
  if (!raw) return 'U'
  const parts = raw.split(/\s+/).filter(Boolean)
  if (parts.length === 1) {
    return (parts[0] || 'U').slice(0, 2).toUpperCase()
  }
  const first = parts[0]?.[0] || ''
  const last = parts[parts.length - 1]?.[0] || ''
  return `${first}${last}`.toUpperCase() || 'U'
})

const sizeClass = computed(() => {
  switch (props.size) {
    case 'xs':
      return 'w-7 h-7 text-[10px]'
    case 'sm':
      return 'w-8 h-8 text-xs'
    case 'lg':
      return 'w-14 h-14 text-base'
    case 'xl':
      return 'w-24 h-24 text-2xl'
    default:
      return 'w-9 h-9 text-xs'
  }
})

const fallbackClass = computed(() => {
  const palettes = [
    'bg-amber-100 text-amber-800 border-amber-200 dark:bg-amber-500/20 dark:text-amber-300 dark:border-amber-500/30',
    'bg-emerald-100 text-emerald-800 border-emerald-200 dark:bg-emerald-500/20 dark:text-emerald-300 dark:border-emerald-500/30',
    'bg-sky-100 text-sky-800 border-sky-200 dark:bg-sky-500/20 dark:text-sky-300 dark:border-sky-500/30',
    'bg-indigo-100 text-indigo-800 border-indigo-200 dark:bg-indigo-500/20 dark:text-indigo-300 dark:border-indigo-500/30',
    'bg-rose-100 text-rose-800 border-rose-200 dark:bg-rose-500/20 dark:text-rose-300 dark:border-rose-500/30',
  ]
  const nameStr = (props.name || 'U').trim()
  let hash = 0
  for (let i = 0; i < nameStr.length; i++) {
    hash = nameStr.charCodeAt(i) + ((hash << 5) - hash)
  }
  return palettes[Math.abs(hash) % palettes.length]
})
</script>
