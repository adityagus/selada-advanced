<template>
  <div
    v-if="totalItems > 0"
    class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 px-4 sm:px-5 py-3.5 border-t border-slate-200/80 dark:border-slate-700/80 bg-slate-50/60 dark:bg-slate-900/40 text-xs text-slate-600 dark:text-slate-300"
  >
    <div class="flex flex-wrap items-center gap-3">
      <span>
        Menampilkan
        <span class="font-semibold text-slate-800 dark:text-slate-100 tabular-nums">{{ startItem }}–{{ endItem }}</span>
        dari
        <span class="font-semibold text-slate-800 dark:text-slate-100 tabular-nums">{{ totalItems }}</span>
        {{ itemLabel }}
      </span>

      <label class="inline-flex items-center gap-1.5 text-slate-500 dark:text-slate-400">
        <span>Per halaman:</span>
        <select
          :value="pageSize"
          @change="onPageSizeChange"
          aria-label="Jumlah data per halaman"
          class="px-2 py-1 bg-white dark:bg-slate-800 border border-slate-300 dark:border-slate-700 rounded-lg text-xs font-medium text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20"
        >
          <option v-for="opt in pageSizeOptions" :key="opt" :value="opt">{{ opt }}</option>
        </select>
      </label>
    </div>

    <nav aria-label="Pagination" class="flex items-center gap-1 flex-wrap">
      <button
        type="button"
        :disabled="currentPage <= 1"
        @click="goToPage(currentPage - 1)"
        aria-label="Halaman sebelumnya"
        class="px-2.5 py-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-700 disabled:opacity-40 disabled:cursor-not-allowed transition-colors cursor-pointer font-medium"
      >
        Prev
      </button>

      <template v-for="(item, idx) in visiblePages" :key="`${item}-${idx}`">
        <span
          v-if="item === '...'"
          class="px-2 py-1 text-slate-400 dark:text-slate-500 select-none"
        >
          ...
        </span>
        <button
          v-else
          type="button"
          @click="goToPage(item)"
          :aria-current="item === currentPage ? 'page' : undefined"
          class="min-w-[32px] px-2.5 py-1.5 rounded-lg border text-xs font-semibold tabular-nums transition-colors cursor-pointer"
          :class="
            item === currentPage
              ? 'bg-amber-500 border-amber-500 text-white shadow-xs'
              : 'border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-700'
          "
        >
          {{ item }}
        </button>
      </template>

      <button
        type="button"
        :disabled="currentPage >= totalPages"
        @click="goToPage(currentPage + 1)"
        aria-label="Halaman berikutnya"
        class="px-2.5 py-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-700 disabled:opacity-40 disabled:cursor-not-allowed transition-colors cursor-pointer font-medium"
      >
        Next
      </button>
    </nav>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    currentPage: number
    pageSize: number
    totalItems: number
    pageSizeOptions?: number[]
    itemLabel?: string
  }>(),
  {
    pageSizeOptions: () => [10, 20, 50, 100],
    itemLabel: 'data',
  }
)

const emit = defineEmits<{
  (e: 'update:currentPage', page: number): void
  (e: 'update:pageSize', size: number): void
}>()

const totalPages = computed(() => Math.max(1, Math.ceil(props.totalItems / props.pageSize)))

const startItem = computed(() => {
  if (props.totalItems === 0) return 0
  return (props.currentPage - 1) * props.pageSize + 1
})

const endItem = computed(() => {
  return Math.min(props.currentPage * props.pageSize, props.totalItems)
})

const visiblePages = computed<Array<number | '...'>>(() => {
  const total = totalPages.value
  const current = props.currentPage
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1)
  }

  const pages: Array<number | '...'> = [1]
  const start = Math.max(2, current - 1)
  const end = Math.min(total - 1, current + 1)

  if (start > 2) pages.push('...')
  for (let p = start; p <= end; p++) {
    pages.push(p)
  }
  if (end < total - 1) pages.push('...')
  pages.push(total)

  return pages
})

const goToPage = (page: number) => {
  if (page < 1 || page > totalPages.value || page === props.currentPage) return
  emit('update:currentPage', page)
}

const onPageSizeChange = (e: Event) => {
  const val = Number((e.target as HTMLSelectElement).value)
  if (!Number.isNaN(val) && val > 0) {
    emit('update:pageSize', val)
  }
}
</script>
