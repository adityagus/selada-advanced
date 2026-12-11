<template>
  <div ref="containerRef" class="relative">
    <button
      type="button"
      :disabled="disabled"
      @click="toggleOpen"
      class="w-full min-h-[44px] px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-left flex items-center justify-between gap-2 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all disabled:bg-slate-100 dark:disabled:bg-slate-800/50 disabled:cursor-not-allowed"
    >
      <span v-if="selectedLabel" class="font-medium text-slate-800 dark:text-slate-100 truncate">
        {{ selectedLabel }}
      </span>
      <span v-else class="text-slate-400 dark:text-slate-500 truncate">
        {{ placeholder }}
      </span>
      <AppIcon name="chevron-down" class="w-4 h-4 text-slate-400 shrink-0" />
    </button>

    <div
      v-if="isOpen && !disabled"
      class="absolute left-0 right-0 top-full mt-1 bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-700 rounded-xl shadow-xl z-50 overflow-hidden"
    >
      <div class="p-2 border-b border-slate-100 dark:border-slate-800">
        <div class="relative">
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Cari nama atau username sales..."
            class="w-full pl-8 pr-3 py-2 bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-lg text-xs text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500"
          />
          <AppIcon name="search" class="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-2.5" />
        </div>
      </div>

      <div class="max-h-52 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800">
        <div v-if="isLoading" class="p-3 text-center text-xs text-slate-400">
          Memuat daftar sales...
        </div>
        <div v-else-if="filteredSales.length === 0" class="p-3 text-center text-xs text-slate-400">
          Sales tidak ditemukan.
        </div>
        <button
          v-for="s in filteredSales"
          :key="s.username"
          type="button"
          @click="selectSales(s)"
          class="w-full min-h-[44px] px-3.5 py-2.5 text-left hover:bg-amber-50 dark:hover:bg-slate-800 flex items-center justify-between gap-2 text-xs transition-colors cursor-pointer"
        >
          <div class="min-w-0">
            <span class="font-semibold text-slate-800 dark:text-slate-100 block truncate">
              {{ s.nama }}
            </span>
            <span class="text-[11px] text-slate-400 font-mono">
              {{ s.username }}
            </span>
          </div>
          <span class="text-[11px] px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 shrink-0">
            {{ s.nm_jabatan || 'Sales' }}
          </span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useMasterSales } from '~/features/master-sales/composables/useMasterSales'
import type { MasterSalesUser } from '~/features/master-sales/types/masterSales.types'

const props = withDefaults(defineProps<{
  modelValue: string
  disabled?: boolean
  placeholder?: string
}>(), {
  disabled: false,
  placeholder: '- Pilih & Cari Sales -',
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
}>()

const { sortedSalesList, isLoading, fetchSalesList } = useMasterSales()
const isOpen = ref(false)
const searchQuery = ref('')
const containerRef = ref<HTMLElement | null>(null)

const selectedLabel = computed(() => {
  if (!props.modelValue) return ''
  const found = sortedSalesList.value.find(
    (s) => s.username.toLowerCase() === props.modelValue.toLowerCase()
  )
  if (found) {
    return `${found.nama} (${found.nm_jabatan || 'Sales'})`
  }
  return props.modelValue
})

const filteredSales = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return sortedSalesList.value
  return sortedSalesList.value.filter((s) => {
    const nama = (s.nama || '').toLowerCase()
    const uname = (s.username || '').toLowerCase()
    const jab = (s.nm_jabatan || '').toLowerCase()
    return nama.includes(q) || uname.includes(q) || jab.includes(q)
  })
})

const toggleOpen = () => {
  if (props.disabled) return
  isOpen.value = !isOpen.value
  if (isOpen.value) {
    fetchSalesList()
  }
}

const selectSales = (s: MasterSalesUser) => {
  emit('update:modelValue', s.username)
  isOpen.value = false
  searchQuery.value = ''
}

const onOutsideClick = (e: MouseEvent) => {
  if (!containerRef.value) return
  if (!containerRef.value.contains(e.target as Node)) {
    isOpen.value = false
  }
}

onMounted(() => {
  fetchSalesList()
  if (import.meta.client) {
    document.addEventListener('click', onOutsideClick)
  }
})

onUnmounted(() => {
  if (import.meta.client) {
    document.removeEventListener('click', onOutsideClick)
  }
})
</script>
