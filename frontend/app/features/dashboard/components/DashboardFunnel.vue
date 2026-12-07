<template>
<<<<<<< Updated upstream
  <section
    aria-labelledby="sales-funnel-heading"
    class="bg-white dark:bg-[#111827] rounded-2xl border border-slate-200/80 dark:border-slate-800 p-4 sm:p-6 shadow-xs space-y-5 transition-colors"
  >
    <!-- Header & Controls -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div class="flex items-center gap-3">
        <div class="w-9 h-9 rounded-xl bg-amber-50 dark:bg-amber-500/10 border border-amber-200/70 dark:border-amber-500/20 flex items-center justify-center text-amber-600 dark:text-amber-400 shrink-0">
          <AppIcon name="trending-up" class="w-4 h-4" />
        </div>
        <div>
          <h3 id="sales-funnel-heading" class="font-semibold text-slate-900 dark:text-slate-100 text-base sm:text-lg leading-tight">
            Sales Funnel
          </h3>
          <p class="text-xs text-slate-500 dark:text-slate-400">
            Konversi tahapan dari Leads hingga pencairan DO
          </p>
        </div>
      </div>

      <div class="flex items-center justify-between sm:justify-end gap-2.5">
        <!-- Mobile & Tablet Segmented Period Switcher -->
        <div
          class="inline-flex lg:hidden p-1 rounded-xl bg-slate-100 dark:bg-slate-800/80 border border-slate-200/70 dark:border-slate-700/60"
          role="tablist"
          aria-label="Pilih periode funnel"
        >
          <button
            v-for="panel in panels"
            :key="panel.key"
            type="button"
            role="tab"
            :aria-selected="activeMobileTab === panel.key"
            @click="activeMobileTab = panel.key"
            class="min-h-[36px] px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors"
            :class="
              activeMobileTab === panel.key
                ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-amber-400 shadow-xs'
                : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'
            "
          >
            {{ panel.shortTitle }}
          </button>
        </div>

        <button
          type="button"
          @click="$emit('refresh')"
          :disabled="isFetching"
          class="min-h-[44px] sm:min-h-[38px] inline-flex items-center gap-1.5 text-xs font-semibold px-3.5 py-2 bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 border border-slate-200/70 dark:border-slate-700 rounded-xl transition-colors disabled:opacity-50"
        >
          <AppIcon name="refresh" class="w-3.5 h-3.5" :class="{ 'animate-spin': isFetching }" />
          <span>{{ isFetching ? 'Memuat...' : 'Refresh' }}</span>
        </button>
      </div>
    </div>

    <!-- Funnel Panels: 1 active tab on mobile/tablet, 2 side-by-side on desktop -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
      <div
        v-for="panel in panels"
        :key="panel.key"
        :class="activeMobileTab === panel.key ? 'block' : 'hidden lg:block'"
        class="bg-slate-50/90 dark:bg-slate-900/50 rounded-2xl p-4 sm:p-5 border border-slate-200/70 dark:border-slate-800/90 space-y-4"
      >
        <!-- Panel Header -->
        <div class="flex items-center justify-between gap-2 pb-3 border-b border-slate-200/70 dark:border-slate-800">
          <div>
            <h4 class="text-sm font-bold text-slate-900 dark:text-slate-100">
              {{ panel.title }}
            </h4>
            <p class="text-[11px] text-slate-500 dark:text-slate-400">
              {{ panel.subtitle }}
            </p>
          </div>
          <div class="text-right shrink-0">
            <span class="block text-[10px] font-medium text-slate-500 dark:text-slate-400 uppercase tracking-wider">
              Leads ke DO
            </span>
            <span
              class="inline-flex items-center px-2.5 py-0.5 rounded-lg text-xs font-bold tabular-nums mt-0.5"
              :class="
                panel.overallRate > 0
                  ? 'bg-emerald-100 dark:bg-emerald-500/15 text-emerald-800 dark:text-emerald-300 border border-emerald-200/80 dark:border-emerald-500/30'
                  : 'bg-slate-200/70 dark:bg-slate-800 text-slate-600 dark:text-slate-400'
              "
            >
              {{ panel.overallRate }}%
            </span>
=======
  <div class="bg-white dark:bg-[#111827] rounded-3xl border border-slate-100 dark:border-slate-800 p-4 sm:p-6 shadow-xs space-y-6 transition-colors">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-2.5">
        <div class="w-7 h-7 rounded-lg bg-slate-100 dark:bg-slate-800 flex items-center justify-center text-slate-500 dark:text-slate-400">
          <AppIcon name="user" class="w-4 h-4" />
        </div>
        <h3 class="font-semibold text-slate-800 dark:text-slate-100 text-lg">Sales Funnel</h3>
      </div>
      <button
        @click="$emit('refresh')"
        :disabled="isFetching"
        class="flex items-center gap-1.5 text-xs font-semibold px-3 py-1.5 bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 rounded-xl transition-all disabled:opacity-50 cursor-pointer"
      >
        <AppIcon name="refresh" class="w-3.5 h-3.5" :class="{ 'animate-spin': isFetching }" />
        <span>{{ isFetching ? "Refetching..." : "Refresh Data" }}</span>
      </button>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <!-- Column 1: Akumulasi Keseluruhan -->
      <div class="bg-slate-50/80 dark:bg-slate-900/50 rounded-3xl p-4 sm:p-6 border border-slate-100/90 dark:border-slate-800 space-y-5">
        <h4 class="text-sm font-bold text-slate-800 dark:text-slate-100 text-center">
          Akumulasi Keseluruhan
        </h4>

        <div class="flex">
          <div class="sales-funnel" style="width: 100%; max-width: none">
            <!-- Stage 1: Leads -->
            <div class="relative flex items-center justify-between gap-3">
              <div class="flex-1 flex justify-center">
                <div
                  class="bg-[#E50000] text-white text-xs font-bold py-2.5 px-4 rounded-t-md rounded-b-3xl text-center shadow-2xs transition-all duration-300 whitespace-nowrap"
                  :style="{ width: getFunnelWidth(1, stats.leads, stats.leads) }"
                >
                  Leads - {{ stats.leads }}
                </div>
              </div>
            </div>

            <!-- Stage 2: Prospek -->
            <div class="relative flex items-center justify-between gap-3">
              <div class="flex-1 flex justify-center">
                <div
                  class="bg-[#8B0000] text-white text-xs font-bold py-2.5 px-4 rounded-b-3xl text-center shadow-2xs transition-all duration-300 whitespace-nowrap"
                  :style="{ width: getFunnelWidth(2, stats.prospect, stats.leads) }"
                >
                  Prospek - {{ stats.prospect }}
                </div>
              </div>
            </div>

            <!-- Stage 3: Hot Prospek -->
            <div class="relative flex items-center justify-between gap-3">
              <div class="flex-1 flex justify-center">
                <div
                  class="bg-[#F59E0B] text-white text-xs font-bold py-2.5 px-4 rounded-b-3xl text-center shadow-2xs transition-all duration-300 whitespace-nowrap"
                  :style="{ width: getFunnelWidth(3, stats.hotprospect, stats.prospect || stats.leads) }"
                >
                  Hot Prospek - {{ stats.hotprospect }}
                </div>
              </div>
            </div>

            <!-- Stage 4: DO -->
            <div class="relative flex items-center justify-between gap-3">
              <div class="flex-1 flex justify-center">
                <div
                  class="bg-[#00C853] text-white text-xs font-bold py-2.5 px-4 rounded-b-3xl text-center shadow-2xs transition-all duration-300 whitespace-nowrap"
                  :style="{ width: getFunnelWidth(4, stats.sbg, stats.hotprospect || stats.leads) }"
                >
                  DO - {{ stats.sbg }}
                </div>
              </div>
            </div>
          </div>
          <div class="sales-percent flex flex-col justify-around">
            <div class="w-16 text-right font-semibold text-xs text-red-500 dark:text-red-400 flex items-center justify-end gap-0.5 whitespace-nowrap">
              {{ calcDrop(stats.prospect, stats.leads) }}
            </div>
            <div class="w-16 text-right font-semibold text-xs text-amber-500 dark:text-amber-400 flex items-center justify-end gap-0.5 whitespace-nowrap">
              {{ calcDrop(stats.hotprospect, stats.prospect) }}
            </div>
            <div class="w-16 text-right font-semibold text-xs text-green-500 dark:text-emerald-400 flex items-center justify-end gap-0.5 whitespace-nowrap">
              {{ calcDrop(stats.sbg, stats.hotprospect) }}
            </div>
>>>>>>> Stashed changes
          </div>
        </div>

<<<<<<< Updated upstream
        <!-- Empty State -->
        <div
          v-if="panel.totalVolume === 0"
          class="py-8 px-4 text-center rounded-xl border border-dashed border-slate-200 dark:border-slate-800 bg-white/60 dark:bg-slate-900/40 space-y-2.5"
        >
          <p class="text-xs font-semibold text-slate-700 dark:text-slate-300">
            Belum ada data funnel {{ panel.shortTitle.toLowerCase() }}
          </p>
          <p class="text-[11px] text-slate-500 dark:text-slate-400 max-w-xs mx-auto">
            Tambahkan leads baru atau perbarui progres prospek di halaman Inquiry untuk melihat konversi.
          </p>
          <NuxtLink
            to="/inquiry"
            class="inline-flex items-center justify-center min-h-[44px] px-4 py-2 rounded-xl bg-amber-500 hover:bg-amber-600 text-white text-xs font-semibold transition-colors"
          >
            Buka Inquiry & Rencana
          </NuxtLink>
        </div>

        <!-- Funnel Stages -->
        <div v-else class="space-y-2.5">
          <template v-for="(stage, idx) in panel.stages" :key="stage.key">
            <div class="bg-white dark:bg-[#161f30] rounded-xl p-3 sm:p-3.5 border border-slate-200/70 dark:border-slate-800 space-y-2">
              <div class="flex items-center justify-between gap-2">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="w-2.5 h-2.5 rounded-sm shrink-0" :class="stage.dotClass"></span>
                  <span class="text-xs sm:text-sm font-semibold text-slate-800 dark:text-slate-100 truncate">
                    {{ stage.label }}
                  </span>
=======
      <!-- Column 2: Bulan ini -->
      <div class="bg-slate-50/80 dark:bg-slate-900/50 rounded-3xl p-4 sm:p-6 border border-slate-100/90 dark:border-slate-800 space-y-5">
        <h4 class="text-sm font-bold text-slate-800 dark:text-slate-100 text-center">
          Bulan ini
        </h4>

        <div class="flex">
          <div class="sales-funnel" style="width: 100%; max-width: none">
            <!-- Stage 1: Leads -->
            <div class="relative flex items-center justify-between gap-3">
              <div class="flex-1 flex justify-center">
                <div
                  class="bg-[#E50000] text-white text-xs font-bold py-2.5 px-4 rounded-t-md rounded-b-3xl text-center shadow-2xs transition-all duration-300 whitespace-nowrap"
                  :style="{ width: getFunnelWidth(1, monthlyFunnel.leads, monthlyFunnel.leads) }"
                >
                  Leads - {{ monthlyFunnel.leads }}
>>>>>>> Stashed changes
                </div>

                <div class="flex items-center gap-2 shrink-0 tabular-nums">
                  <span class="text-xs text-slate-500 dark:text-slate-400 font-medium">
                    {{ stage.shareOfLeads }}%
                  </span>
                  <span class="text-sm sm:text-base font-bold text-slate-900 dark:text-white min-w-[2.25rem] text-right">
                    {{ formatNum(stage.count) }}
                  </span>
                </div>
              </div>

              <!-- Centered Proportional Funnel Bar -->
              <div class="w-full h-3 rounded-lg bg-slate-100 dark:bg-slate-800/90 flex items-center justify-center overflow-hidden p-0.5">
                <div
                  class="h-full rounded-md transition-all duration-500 ease-out"
                  :class="stage.barClass"
                  :style="{ width: `${stage.barWidth}%` }"
                ></div>
              </div>
            </div>

<<<<<<< Updated upstream
            <!-- Stage-to-Stage Conversion Connector -->
            <div
              v-if="idx < panel.stages.length - 1"
              class="flex items-center justify-between px-3 py-0.5 text-[11px] text-slate-500 dark:text-slate-400"
            >
              <span class="flex items-center gap-1.5">
                <span class="w-px h-3 bg-slate-300 dark:bg-slate-700 ml-1"></span>
                <span>Konversi ke {{ panel.stages[idx + 1]?.label }}</span>
              </span>
              <span
                class="font-semibold tabular-nums px-2 py-0.5 rounded-md"
                :class="
                  panel.stages[idx + 1]!.stepConversion > 0
                    ? 'text-slate-700 dark:text-slate-200 bg-slate-200/60 dark:bg-slate-800'
                    : 'text-slate-400 dark:text-slate-500'
                "
              >
                {{ panel.stages[idx + 1]?.stepConversion }}%
              </span>
            </div>
          </template>
=======
            <!-- Stage 2: Prospek -->
            <div class="relative flex items-center justify-between gap-3">
              <div class="flex-1 flex justify-center">
                <div
                  class="bg-[#8B0000] text-white text-xs font-bold py-2.5 px-4 rounded-b-3xl text-center shadow-2xs transition-all duration-300 whitespace-nowrap"
                  :style="{ width: getFunnelWidth(2, monthlyFunnel.prospect, monthlyFunnel.leads) }"
                >
                  Prospek - {{ monthlyFunnel.prospect }}
                </div>
              </div>
            </div>

            <!-- Stage 3: Hot Prospek -->
            <div class="relative flex items-center justify-between gap-3">
              <div class="flex-1 flex justify-center">
                <div
                  class="bg-[#F59E0B] text-white text-xs font-bold py-2.5 px-4 rounded-b-3xl text-center shadow-2xs transition-all duration-300 whitespace-nowrap"
                  :style="{ width: getFunnelWidth(3, monthlyFunnel.hotprospect, monthlyFunnel.prospect || monthlyFunnel.leads) }"
                >
                  Hot Prospek - {{ monthlyFunnel.hotprospect }}
                </div>
              </div>
            </div>

            <!-- Stage 4: DO -->
            <div class="relative flex items-center justify-between gap-3">
              <div class="flex-1 flex justify-center">
                <div
                  class="bg-[#00C853] text-white text-xs font-bold py-2.5 px-4 rounded-b-3xl text-center shadow-2xs transition-all duration-300 whitespace-nowrap"
                  :style="{ width: getFunnelWidth(4, monthlyFunnel.sbg, monthlyFunnel.hotprospect || monthlyFunnel.leads) }"
                >
                  DO - {{ monthlyFunnel.sbg }}
                </div>
              </div>
            </div>
          </div>
          <div class="sales-percent flex flex-col justify-around">
            <div class="w-16 text-right font-semibold text-xs text-red-500 dark:text-red-400 flex items-center justify-end gap-0.5 whitespace-nowrap">
              {{ calcDrop(monthlyFunnel.prospect, monthlyFunnel.leads) }}
            </div>
            <div class="w-16 text-right font-semibold text-xs text-amber-500 dark:text-amber-400 flex items-center justify-end gap-0.5 whitespace-nowrap">
              {{ calcDrop(monthlyFunnel.hotprospect, monthlyFunnel.prospect) }}
            </div>
            <div class="w-16 text-right font-semibold text-xs text-green-500 dark:text-emerald-400 flex items-center justify-end gap-0.5 whitespace-nowrap">
              {{ calcDrop(monthlyFunnel.sbg, monthlyFunnel.hotprospect) }}
            </div>
          </div>
>>>>>>> Stashed changes
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'

interface FunnelCounts {
  leads?: number
  prospect?: number
  hotprospect?: number
  sbg?: number
  [key: string]: any
}

interface Props {
  stats: FunnelCounts
  monthlyFunnel: {
    leads: number
    prospect: number
    hotprospect: number
    sbg: number
  }
  isFetching?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  isFetching: false
})

defineEmits<{
  (e: 'refresh'): void
}>()

const activeMobileTab = ref<'monthly' | 'overall'>('monthly')

const calcRate = (curr: number, base: number) => {
  if (!base || base <= 0 || !curr || curr <= 0) return 0
  return Math.min(100, Math.round((curr / base) * 100))
}

const buildStages = (source: FunnelCounts) => {
  const leads = Math.max(0, Number(source.leads ?? 0))
  const prospect = Math.max(0, Number(source.prospect ?? 0))
  const hotprospect = Math.max(0, Number(source.hotprospect ?? 0))
  const sbg = Math.max(0, Number(source.sbg ?? 0))
  const maxCount = Math.max(leads, prospect, hotprospect, sbg, 1)

  const raw = [
    {
      key: 'leads',
      label: 'Leads',
      count: leads,
      prev: leads,
      dotClass: 'bg-slate-600 dark:bg-slate-400',
      barClass: 'bg-slate-700 dark:bg-slate-400'
    },
    {
      key: 'prospect',
      label: 'Prospek',
      count: prospect,
      prev: leads,
      dotClass: 'bg-amber-500',
      barClass: 'bg-amber-500'
    },
    {
      key: 'hotprospect',
      label: 'Hot Prospek',
      count: hotprospect,
      prev: prospect,
      dotClass: 'bg-orange-600 dark:bg-orange-500',
      barClass: 'bg-orange-600 dark:bg-orange-500'
    },
    {
      key: 'sbg',
      label: 'DO (Pencairan)',
      count: sbg,
      prev: hotprospect,
      dotClass: 'bg-emerald-600 dark:bg-emerald-500',
      barClass: 'bg-emerald-600 dark:bg-emerald-500'
    }
  ]

  return raw.map((item) => {
    const ratio = item.count > 0 ? Math.max(6, Math.round((item.count / maxCount) * 100)) : 0
    return {
      ...item,
      barWidth: ratio,
      shareOfLeads: leads > 0 ? calcRate(item.count, leads) : 0,
      stepConversion: calcRate(item.count, item.prev)
    }
  })
}

const panels = computed(() => {
  const monthlyStages = buildStages(props.monthlyFunnel)
  const overallStages = buildStages(props.stats)

  const monthlyLeads = Number(props.monthlyFunnel.leads ?? 0)
  const monthlySbg = Number(props.monthlyFunnel.sbg ?? 0)
  const overallLeads = Number(props.stats.leads ?? 0)
  const overallSbg = Number(props.stats.sbg ?? 0)

  return [
    {
      key: 'monthly' as const,
      shortTitle: 'Bulan Ini',
      title: 'Bulan Ini',
      subtitle: 'Aktivitas funnel periode berjalan',
      stages: monthlyStages,
      overallRate: calcRate(monthlySbg, monthlyLeads),
      totalVolume: monthlyStages.reduce((sum, s) => sum + s.count, 0)
    },
    {
      key: 'overall' as const,
      shortTitle: 'Keseluruhan',
      title: 'Akumulasi Keseluruhan',
      subtitle: 'Total riwayat funnel tercatat',
      stages: overallStages,
      overallRate: calcRate(overallSbg, overallLeads),
      totalVolume: overallStages.reduce((sum, s) => sum + s.count, 0)
    }
  ]
})

const formatNum = (val: number) => {
  return new Intl.NumberFormat('id-ID').format(val || 0)
}
</script>
