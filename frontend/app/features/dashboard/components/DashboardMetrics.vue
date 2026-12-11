<template>
  <div class="grid grid-cols-1 min-[420px]:grid-cols-2 lg:grid-cols-4 gap-3.5 sm:gap-5">
    <!-- Omzet Cards: Emas & Elektronik (with bonus progress) -->
    <div class="bg-white dark:bg-[#111827] p-4 sm:p-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-xs transition-colors flex flex-col justify-between">
      <div class="space-y-2.5">
        <div class="flex items-center justify-between gap-2">
          <h4 class="font-semibold text-slate-600 dark:text-slate-300 text-xs sm:text-sm">
            Emas
          </h4>
          <span class="inline-flex items-center gap-1 bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border border-emerald-200/70 dark:border-emerald-500/30 font-semibold text-[11px] px-2 py-0.5 rounded-md tabular-nums">
            {{ gramasiEmas }}g
          </span>
        </div>

        <p class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white tracking-tight tabular-nums">
          Rp {{ formatNum(stats.emas) }}
        </p>
      </div>

      <div v-if="!isSecurity" class="pt-4 space-y-1.5">
        <div class="flex items-center justify-between text-xs">
          <span class="font-medium text-slate-500 dark:text-slate-400">Target {{ emasCard.target_emas_g }}g</span>
          <span class="font-bold text-amber-600 dark:text-amber-400 tabular-nums">{{ emasCard.pct_emas }}%</span>
        </div>
        <div class="w-full bg-slate-100 dark:bg-slate-800 rounded-full h-2 overflow-hidden">
          <div
            class="h-full rounded-full transition-all duration-700"
            :class="emasCard.is_emas_bonus_done ? 'bg-emerald-500' : 'bg-amber-500'"
            :style="{ width: `${Math.min(100, Math.max(0, emasCard.pct_emas))}%` }"
          ></div>
        </div>
        <p class="text-[11px] text-slate-500 dark:text-slate-400 font-medium truncate">{{ emasCard.bonus_emas_title }}</p>
      </div>
    </div>

    <div class="bg-white dark:bg-[#111827] p-4 sm:p-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-xs transition-colors flex flex-col justify-between">
      <div class="space-y-2.5">
        <div class="flex items-center justify-between gap-2">
          <h4 class="font-semibold text-slate-600 dark:text-slate-300 text-xs sm:text-sm">
            Elektronik
          </h4>
          <span
            v-if="!isSecurity"
            class="inline-flex items-center bg-amber-50 dark:bg-amber-500/15 text-amber-800 dark:text-amber-300 border border-amber-200/70 dark:border-amber-500/30 font-semibold text-[11px] px-2 py-0.5 rounded-md"
          >
            Target 50 Jt
          </span>
        </div>

        <p class="text-xl sm:text-2xl font-bold text-slate-900 dark:text-white tracking-tight tabular-nums">
          Rp {{ formatNum(stats.nonemas) }}
        </p>
      </div>

      <div v-if="!isSecurity" class="pt-4 space-y-1.5">
        <div class="flex items-center justify-between text-xs">
          <span class="font-medium text-slate-500 dark:text-slate-400">Pencapaian UP</span>
          <span class="font-bold text-amber-600 dark:text-amber-400 tabular-nums">{{ nonEmasCard.pct_nonemas }}%</span>
        </div>
        <div class="w-full bg-slate-100 dark:bg-slate-800 rounded-full h-2 overflow-hidden">
          <div
            class="h-full rounded-full transition-all duration-700"
            :class="nonEmasCard.is_nonemas_bonus_done ? 'bg-emerald-500' : 'bg-amber-500'"
            :style="{ width: `${Math.min(100, Math.max(0, nonEmasCard.pct_nonemas))}%` }"
          ></div>
        </div>
        <p class="text-[11px] text-slate-500 dark:text-slate-400 font-medium truncate">{{ nonEmasCard.bonus_title }}</p>
      </div>
    </div>

    <!-- Volume Cards: New CIF & New Leads (distinct compact layout with real MoM comparison) -->
    <div class="bg-slate-50/90 dark:bg-[#0f172a] p-4 sm:p-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-xs transition-colors flex flex-col justify-between">
      <div class="flex items-center justify-between gap-2">
        <h4 class="font-semibold text-slate-600 dark:text-slate-300 text-xs sm:text-sm">
          New CIF (Nasabah Baru)
        </h4>
        <div class="w-8 h-8 rounded-lg bg-white dark:bg-slate-800 text-slate-700 dark:text-amber-400 border border-slate-200/80 dark:border-slate-700 flex items-center justify-center shrink-0">
          <AppIcon name="user-plus" class="w-4 h-4" />
        </div>
      </div>

      <div class="py-3 flex items-baseline justify-between gap-2">
        <span class="text-3xl sm:text-4xl font-extrabold text-slate-900 dark:text-white tracking-tight tabular-nums leading-none">
          {{ formatNum(stats.newcif) }}
        </span>
        <span
          class="inline-flex items-center gap-1 text-xs font-semibold px-2 py-0.5 rounded-md tabular-nums"
          :class="deltaClass(cifDelta)"
        >
          {{ formatDelta(cifDelta) }}
        </span>
      </div>

      <div class="pt-2 border-t border-slate-200/70 dark:border-slate-800 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
        <span>Bulan lalu</span>
        <span class="font-semibold text-slate-700 dark:text-slate-300 tabular-nums">{{ formatNum(lastMonthCif) }} CIF</span>
      </div>
    </div>

    <div class="bg-slate-50/90 dark:bg-[#0f172a] p-4 sm:p-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-xs transition-colors flex flex-col justify-between">
      <div class="flex items-center justify-between gap-2">
        <h4 class="font-semibold text-slate-600 dark:text-slate-300 text-xs sm:text-sm">
          New Leads
        </h4>
        <div class="w-8 h-8 rounded-lg bg-white dark:bg-slate-800 text-amber-600 dark:text-amber-400 border border-slate-200/80 dark:border-slate-700 flex items-center justify-center shrink-0">
          <AppIcon name="document" class="w-4 h-4" />
        </div>
      </div>

      <div class="py-3 flex items-baseline justify-between gap-2">
        <span class="text-3xl sm:text-4xl font-extrabold text-slate-900 dark:text-white tracking-tight tabular-nums leading-none">
          {{ formatNum(monthlyFunnel.leads) }}
        </span>
        <span
          class="inline-flex items-center gap-1 text-xs font-semibold px-2 py-0.5 rounded-md tabular-nums"
          :class="deltaClass(leadsDelta)"
        >
          {{ formatDelta(leadsDelta) }}
        </span>
      </div>

      <div class="pt-2 border-t border-slate-200/70 dark:border-slate-800 flex items-center justify-between text-xs text-slate-500 dark:text-slate-400">
        <span>Bulan lalu</span>
        <span class="font-semibold text-slate-700 dark:text-slate-300 tabular-nums">{{ formatNum(lastMonthLeads) }} Leads</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { EmasCardInfo, NonEmasCardInfo } from '../types/dashboard.types'
import { useUserRole } from '~/composables/useUserRole'

const { isSecurity } = useUserRole()

interface Props {
  stats: {
    emas?: number
    nonemas?: number
    newcif?: number
    [key: string]: any
  }
  emasCard: EmasCardInfo
  nonEmasCard: NonEmasCardInfo
  gramasiEmas?: number
  lastMonthCif?: number
  lastMonthLeads?: number
  monthlyFunnel: {
    leads: number
    [key: string]: any
  }
}

const props = withDefaults(defineProps<Props>(), {
  gramasiEmas: 0,
  lastMonthCif: 0,
  lastMonthLeads: 0
})

const cifDelta = computed(() => Number(props.stats.newcif ?? 0) - Number(props.lastMonthCif ?? 0))
const leadsDelta = computed(() => Number(props.monthlyFunnel.leads ?? 0) - Number(props.lastMonthLeads ?? 0))

const formatDelta = (delta: number) => {
  if (delta > 0) return `+${delta} vs bln lalu`
  if (delta < 0) return `${delta} vs bln lalu`
  return 'Sama'
}

const deltaClass = (delta: number) => {
  if (delta > 0) return 'bg-emerald-100/80 dark:bg-emerald-500/15 text-emerald-800 dark:text-emerald-300'
  if (delta < 0) return 'bg-rose-100/80 dark:bg-rose-500/15 text-rose-800 dark:text-rose-300'
  return 'bg-slate-200/70 dark:bg-slate-800 text-slate-600 dark:text-slate-400'
}

const formatNum = (val?: number) => {
  if (!val && val !== 0) return '0'
  return new Intl.NumberFormat('id-ID').format(val)
}
</script>
