<template>
  <ClientOnly>
    <Teleport to="body">
      <Transition name="confirm-fade">
        <div
          v-if="confirmState.show"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="titleId"
          class="fixed inset-0 w-screen h-screen top-0 left-0 right-0 bottom-0 z-[10060] bg-slate-950/60 backdrop-blur-[2px] flex items-center justify-center p-4 !mt-0"
          @click.self="resolveConfirm(false)"
        >
          <div
            class="bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 rounded-2xl max-w-md w-full p-6 shadow-2xl space-y-5"
            @click.stop
          >
            <div class="flex items-start gap-3.5">
              <div
                class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0 border"
                :class="iconBoxClass"
              >
                <AppIcon :name="confirmState.variant === 'info' ? 'info' : 'alert'" class="w-5 h-5" />
              </div>
              <div class="min-w-0 flex-1">
                <h3 :id="titleId" class="font-semibold text-slate-900 dark:text-slate-100 text-base">
                  {{ confirmState.title }}
                </h3>
                <p class="mt-1 text-xs sm:text-sm text-slate-600 dark:text-slate-300 leading-relaxed">
                  {{ confirmState.message }}
                </p>
              </div>
            </div>

            <div class="flex items-center justify-end gap-2.5 pt-2 border-t border-slate-100 dark:border-slate-800">
              <button
                type="button"
                @click="resolveConfirm(false)"
                class="px-4 py-2 rounded-xl border border-slate-300 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 text-xs sm:text-sm font-medium transition-colors cursor-pointer"
              >
                {{ confirmState.cancelText }}
              </button>
              <button
                type="button"
                @click="resolveConfirm(true)"
                class="px-4 py-2 rounded-xl text-white text-xs sm:text-sm font-semibold shadow-xs transition-all active:scale-95 cursor-pointer"
                :class="confirmBtnClass"
              >
                {{ confirmState.confirmText }}
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </ClientOnly>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { useConfirm } from '~/composables/useConfirm'

const titleId = 'selada-confirm-dialog-title'
const { confirmState, resolveConfirm } = useConfirm()

const iconBoxClass = computed(() => {
  switch (confirmState.value.variant) {
    case 'danger':
      return 'bg-rose-50 dark:bg-rose-500/15 border-rose-200 dark:border-rose-500/30 text-rose-600 dark:text-rose-400'
    case 'info':
      return 'bg-sky-50 dark:bg-sky-500/15 border-sky-200 dark:border-sky-500/30 text-sky-600 dark:text-sky-400'
    default:
      return 'bg-amber-50 dark:bg-amber-500/15 border-amber-200 dark:border-amber-500/30 text-amber-600 dark:text-amber-400'
  }
})

const confirmBtnClass = computed(() => {
  switch (confirmState.value.variant) {
    case 'danger':
      return 'bg-rose-600 hover:bg-rose-700'
    case 'info':
      return 'bg-sky-600 hover:bg-sky-700'
    default:
      return 'bg-amber-500 hover:bg-amber-600'
  }
})

const handleKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape' && confirmState.value.show) {
    resolveConfirm(false)
  }
}

onMounted(() => {
  if (typeof window !== 'undefined') {
    window.addEventListener('keydown', handleKeydown)
  }
})

onUnmounted(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleKeydown)
  }
})
</script>

<style scoped>
.confirm-fade-enter-active,
.confirm-fade-leave-active {
  transition: opacity 0.18s ease;
}
.confirm-fade-enter-from,
.confirm-fade-leave-to {
  opacity: 0;
}
</style>
