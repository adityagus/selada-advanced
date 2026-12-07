<template>
  <ClientOnly>
    <Teleport to="body">
      <div
        aria-live="polite"
        aria-atomic="true"
        class="fixed top-4 right-4 z-[10050] flex flex-col gap-2.5 w-[calc(100vw-2rem)] max-w-sm pointer-events-none"
      >
        <TransitionGroup name="simple-alert">
          <div
            v-for="item in alerts"
            :key="item.id"
            role="alert"
            class="pointer-events-auto flex items-start gap-3 px-4 py-3 rounded-xl border shadow-lg backdrop-blur-xs text-xs sm:text-sm font-medium transition-all"
            :class="alertClasses(item.type)"
          >
            <AppIcon :name="alertIcon(item.type)" class="w-4 h-4 shrink-0 mt-0.5" />
            <span class="flex-1 leading-relaxed break-words">{{ item.message }}</span>
            <button
              type="button"
              @click="dismissAlert(item.id)"
              aria-label="Tutup notifikasi"
              class="shrink-0 opacity-70 hover:opacity-100 p-0.5 rounded-md transition-opacity cursor-pointer"
            >
              <AppIcon name="close" class="w-3.5 h-3.5" />
            </button>
          </div>
        </TransitionGroup>
      </div>
    </Teleport>
  </ClientOnly>
</template>

<script setup lang="ts">
import { useAlert, type AlertType } from '~/composables/useAlert'

const { alerts, dismissAlert } = useAlert()

const alertClasses = (type: AlertType): string => {
  switch (type) {
    case 'success':
      return 'bg-emerald-50/95 dark:bg-emerald-950/90 border-emerald-200 dark:border-emerald-700/70 text-emerald-800 dark:text-emerald-200'
    case 'warning':
      return 'bg-amber-50/95 dark:bg-amber-950/90 border-amber-200 dark:border-amber-700/70 text-amber-900 dark:text-amber-200'
    case 'error':
      return 'bg-rose-50/95 dark:bg-rose-950/90 border-rose-200 dark:border-rose-700/70 text-rose-800 dark:text-rose-200'
    default:
      return 'bg-white/95 dark:bg-slate-900/95 border-slate-200 dark:border-slate-700 text-slate-800 dark:text-slate-100'
  }
}

const alertIcon = (type: AlertType): string => {
  switch (type) {
    case 'success':
      return 'check-circle'
    case 'warning':
    case 'error':
      return 'alert'
    default:
      return 'info'
  }
}
</script>

<style scoped>
.simple-alert-enter-active,
.simple-alert-leave-active {
  transition: all 0.22s ease;
}
.simple-alert-enter-from {
  opacity: 0;
  transform: translateY(-8px) scale(0.97);
}
.simple-alert-leave-to {
  opacity: 0;
  transform: translateX(16px);
}
</style>
