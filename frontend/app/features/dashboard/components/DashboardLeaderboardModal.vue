<template>
  <Teleport to="body">
    <Transition name="lb-modal">
      <div
        v-if="show"
        class="fixed inset-0 z-[999] bg-slate-950/65 flex items-end sm:items-center justify-center p-0 sm:p-5 md:p-6"
        @click.self="$emit('update:show', false)"
      >
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="leaderboard-modal-title"
          class="lb-modal-card bg-white dark:bg-[#111827] rounded-t-2xl sm:rounded-2xl max-w-4xl xl:max-w-5xl w-full max-h-[92dvh] flex flex-col shadow-2xl border border-slate-200 dark:border-slate-800 overflow-hidden"
        >
          <!-- Modal Header -->
          <div class="px-4 sm:px-6 py-4 border-b border-slate-200/80 dark:border-slate-800 flex items-center justify-between gap-3 bg-slate-50/70 dark:bg-slate-900/60">
            <div class="flex items-center gap-3 min-w-0">
              <div class="w-10 h-10 rounded-xl bg-amber-500 text-white flex items-center justify-center font-bold shrink-0">
                <AppIcon name="chart" class="w-5 h-5" />
              </div>
              <div class="min-w-0">
                <div class="flex items-center gap-2 flex-wrap">
                  <h3 id="leaderboard-modal-title" class="font-bold text-slate-900 dark:text-slate-100 text-base sm:text-lg truncate">
                    Leaderboard Performa Sales
                  </h3>
                  <span class="inline-flex items-center px-2 py-0.5 rounded-md text-[11px] font-semibold bg-amber-100 dark:bg-amber-500/15 text-amber-800 dark:text-amber-300 border border-amber-200 dark:border-amber-500/30">
                    Bulan Berjalan
                  </span>
                </div>
                <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 truncate">
                  Peringkat pencairan omzet & akumulasi poin per sales
                </p>
              </div>
            </div>
            <button
              type="button"
              @click="$emit('update:show', false)"
              class="min-w-[44px] min-h-[44px] flex items-center justify-center text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-white hover:bg-slate-200/70 dark:hover:bg-slate-800 rounded-xl transition-colors shrink-0"
              title="Tutup (Esc)"
              aria-label="Tutup modal leaderboard"
            >
              <AppIcon name="close" class="w-5 h-5" />
            </button>
          </div>

          <!-- Scrollable Modal Body -->
          <div class="p-4 sm:p-6 overflow-y-auto space-y-5">
            <!-- Top 3 Podium Highlights -->
            <div v-if="topThreePerformers.length > 0" class="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <div
                v-for="(top, idx) in topThreePerformers"
                :key="top.employee_id || top.name"
                class="rounded-xl p-3.5 sm:p-4 border transition-colors flex flex-col justify-between"
                :class="
                  idx === 0
                    ? 'bg-amber-50/70 dark:bg-amber-500/10 border-amber-300 dark:border-amber-500/40'
                    : idx === 1
                      ? 'bg-slate-50 dark:bg-slate-800/50 border-slate-200 dark:border-slate-700'
                      : 'bg-orange-50/50 dark:bg-orange-500/10 border-orange-200 dark:border-orange-500/30'
                "
              >
                <div class="flex items-start justify-between gap-2 mb-2">
                  <div class="flex items-center gap-2.5 min-w-0">
                    <div class="relative shrink-0">
                      <UserAvatar
                        :src="top.avatar_url"
                        :name="top.name"
                        size="md"
                        :ring-class="idx === 0 ? 'ring-2 ring-amber-400' : ''"
                      />
                      <span
                        class="absolute -bottom-1 -right-1 w-4 h-4 rounded-full text-white font-extrabold text-[9px] flex items-center justify-center ring-2 ring-white dark:ring-slate-900"
                        :class="idx === 0 ? 'bg-amber-500' : idx === 1 ? 'bg-slate-500' : 'bg-orange-600'"
                      >
                        {{ idx + 1 }}
                      </span>
                    </div>
                    <div class="min-w-0">
                      <span
                        class="text-[10px] font-bold tracking-wider uppercase block"
                        :class="idx === 0 ? 'text-amber-700 dark:text-amber-400' : idx === 1 ? 'text-slate-500 dark:text-slate-400' : 'text-orange-700 dark:text-orange-400'"
                      >
                        {{ idx === 0 ? 'Juara 1' : `Peringkat ${idx + 1}` }}
                      </span>
                      <h4 class="font-bold text-slate-900 dark:text-slate-100 text-sm truncate" :title="top.name">
                        {{ top.name }}
                      </h4>
                    </div>
                  </div>
                  <span class="inline-flex items-center px-2 py-0.5 rounded-md text-[11px] font-bold bg-white/80 dark:bg-slate-900/70 text-slate-800 dark:text-slate-200 border border-slate-200/80 dark:border-slate-700 shrink-0 tabular-nums">
                    {{ top.displayPoints }} pts
                  </span>
                </div>
                <div class="pt-1 space-y-1 text-xs">
                  <div class="flex items-baseline justify-between">
                    <span class="text-slate-500 dark:text-slate-400 text-[11px]">{{ activePodiumAmountLabel }}:</span>
                    <span
                      class="tabular-nums"
                      :class="
                        isCategoryTab
                          ? 'font-medium text-slate-700 dark:text-slate-300'
                          : 'font-bold text-slate-900 dark:text-white'
                      "
                    >
                      Rp {{ formatNum(top.displayAmount) }}
                    </span>
                  </div>
                  <div v-if="isCategoryTab" class="flex items-baseline justify-between text-[11px]">
                    <span class="text-slate-500 dark:text-slate-400">Total Poin:</span>
                    <span class="font-semibold text-slate-700 dark:text-slate-200 tabular-nums">
                      {{ top.totalPoints }} pts
                    </span>
                  </div>
                </div>
              </div>
            </div>

            <!-- Controls Bar: Filter Tabs & Search -->
            <div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3">
              <div class="flex items-center gap-1 p-1 bg-slate-100 dark:bg-slate-800 rounded-xl overflow-x-auto">
                <button
                  v-for="f in filterOptions"
                  :key="f.key"
                  type="button"
                  @click="leaderboardActiveFilter = f.key"
                  class="min-h-[36px] px-3 py-1.5 rounded-lg text-xs font-semibold transition-colors whitespace-nowrap"
                  :class="
                    leaderboardActiveFilter === f.key
                      ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-amber-400 shadow-xs'
                      : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'
                  "
                >
                  {{ f.label }}
                </button>
              </div>

              <div class="relative w-full sm:w-64">
                <AppIcon name="search" class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
                <label for="lb-search-input" class="sr-only">Cari nama sales</label>
                <input
                  id="lb-search-input"
                  v-model="leaderboardSearch"
                  type="text"
                  placeholder="Cari nama sales..."
                  class="w-full min-h-[44px] sm:min-h-[38px] pl-9 pr-9 py-2 bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs font-medium text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 transition-colors"
                />
                <button
                  v-if="leaderboardSearch"
                  type="button"
                  @click="leaderboardSearch = ''"
                  aria-label="Hapus pencarian"
                  class="absolute right-1.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 p-1.5"
                >
                  <AppIcon name="close" class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <!-- Empty State -->
            <div
              v-if="filteredPerformers.length === 0"
              class="py-10 px-4 text-center border border-dashed border-slate-200 dark:border-slate-800 rounded-xl"
            >
              <p class="text-xs font-semibold text-slate-700 dark:text-slate-300">
                Tidak ada data sales ditemukan
              </p>
              <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">
                {{ leaderboardSearch ? `Tidak ada hasil pencarian untuk "${leaderboardSearch}"` : 'Belum ada data performa leaderboard periode ini.' }}
              </p>
              <button
                v-if="leaderboardSearch"
                type="button"
                @click="leaderboardSearch = ''"
                class="mt-3 min-h-[40px] px-4 py-2 text-xs font-semibold text-amber-700 dark:text-amber-300 bg-amber-50 dark:bg-amber-500/15 rounded-xl"
              >
                Reset Pencarian
              </button>
            </div>

            <template v-else>
              <!-- Mobile Card List (< md) -->
              <div class="md:hidden space-y-2.5">
                <div
                  v-for="p in filteredPerformers"
                  :key="p.employee_id || p.name"
                  class="p-3.5 rounded-xl border transition-colors space-y-2"
                  :class="
                    isCurrentUser(p)
                      ? 'bg-amber-50/70 dark:bg-amber-500/10 border-amber-300 dark:border-amber-500/40'
                      : 'bg-white dark:bg-slate-900/50 border-slate-200/80 dark:border-slate-800'
                  "
                >
                  <div class="flex items-center justify-between gap-2">
                    <div class="flex items-center gap-2.5 min-w-0">
                      <span
                        class="w-7 h-7 rounded-lg text-xs font-bold flex items-center justify-center shrink-0 tabular-nums"
                        :class="
                          p.tabRank === 1
                            ? 'bg-amber-100 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300'
                            : p.tabRank === 2
                              ? 'bg-slate-200 dark:bg-slate-700 text-slate-700 dark:text-slate-200'
                              : p.tabRank === 3
                                ? 'bg-orange-100 dark:bg-orange-500/20 text-orange-800 dark:text-orange-300'
                                : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400'
                        "
                      >
                        #{{ p.tabRank }}
                      </span>
                      <UserAvatar :src="p.avatar_url" :name="p.name" size="xs" />
                      <div class="min-w-0">
                        <div class="flex items-center gap-1.5">
                          <span class="text-xs font-bold text-slate-900 dark:text-slate-100 truncate">
                            {{ p.name }}
                          </span>
                          <span
                            v-if="isCurrentUser(p)"
                            class="px-1.5 py-0.5 text-[9px] font-extrabold uppercase rounded bg-amber-500 text-white shrink-0"
                          >
                            Anda
                          </span>
                        </div>
                      </div>
                    </div>

                    <span class="px-2 py-0.5 rounded-md text-xs font-bold bg-amber-50 dark:bg-amber-500/15 text-amber-800 dark:text-amber-300 border border-amber-200/70 dark:border-amber-500/30 tabular-nums shrink-0">
                      {{ p.displayPoints }} pts
                    </span>
                  </div>

                  <div
                    v-if="isCategoryTab"
                    class="grid grid-cols-3 gap-2 pt-2 border-t border-slate-200/60 dark:border-slate-800 text-[11px] tabular-nums"
                  >
                    <div>
                      <span class="block text-slate-500 dark:text-slate-400">{{ activeCategoryLabel }}</span>
                      <span class="font-medium text-slate-700 dark:text-slate-300">Rp {{ formatNum(p.displayAmount) }}</span>
                    </div>
                    <div>
                      <span class="block text-slate-500 dark:text-slate-400">{{ activePointsColumnLabel }}</span>
                      <span class="font-semibold text-amber-800 dark:text-amber-300">{{ p.displayPoints }} pts</span>
                    </div>
                    <div class="text-right">
                      <span class="block text-slate-500 dark:text-slate-400">Total Poin</span>
                      <span class="font-semibold text-slate-800 dark:text-slate-200">{{ p.totalPoints }} pts</span>
                    </div>
                  </div>
                  <div
                    v-else
                    class="grid grid-cols-3 gap-2 pt-2 border-t border-slate-200/60 dark:border-slate-800 text-[11px] tabular-nums"
                  >
                    <div>
                      <span class="block text-slate-500 dark:text-slate-400">Emas</span>
                      <span class="font-semibold text-slate-800 dark:text-slate-200">Rp {{ formatNum(p.total_emas ?? 0) }}</span>
                    </div>
                    <div>
                      <span class="block text-slate-500 dark:text-slate-400">Non Emas</span>
                      <span class="font-semibold text-slate-800 dark:text-slate-200">Rp {{ formatNum(p.total_non_emas ?? 0) }}</span>
                    </div>
                    <div class="text-right">
                      <span class="block text-slate-500 dark:text-slate-400">Total</span>
                      <span class="font-bold text-emerald-700 dark:text-emerald-400">Rp {{ formatNum(p.total_omzet ?? 0) }}</span>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Desktop & Tablet Table (md+) -->
              <div class="hidden md:block border border-slate-200/80 dark:border-slate-800 rounded-xl overflow-x-auto bg-white dark:bg-[#111827]">
                <table class="w-full text-xs text-left">
                  <thead>
                    <tr class="bg-slate-50 dark:bg-slate-900/80 border-b border-slate-200/80 dark:border-slate-800 text-slate-500 dark:text-slate-400 uppercase tracking-wider font-semibold text-[11px]">
                      <th class="w-14 px-3.5 py-3 text-center">Rank</th>
                      <th class="px-4 py-3">Nama Sales</th>
                      <th v-if="leaderboardActiveFilter !== 'nonemas'" class="px-3.5 py-3 text-right">Emas</th>
                      <th v-if="leaderboardActiveFilter !== 'emas'" class="px-3.5 py-3 text-right">
                        {{ leaderboardActiveFilter === 'nonemas' ? 'Elektronik' : 'Non Emas' }}
                      </th>
                      <th v-if="!isCategoryTab" class="px-4 py-3 text-right">Total Omzet</th>
                      <th class="w-28 px-3.5 py-3 text-right">{{ activePointsColumnLabel }}</th>
                      <th v-if="isCategoryTab" class="w-28 px-3.5 py-3 text-right">Total Poin</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-slate-100 dark:divide-slate-800">
                    <tr
                      v-for="p in filteredPerformers"
                      :key="p.employee_id || p.name"
                      class="hover:bg-slate-50/80 dark:hover:bg-slate-800/40 transition-colors"
                      :class="isCurrentUser(p) ? 'bg-amber-50/60 dark:bg-amber-500/10 font-medium' : ''"
                    >
                      <td class="px-3.5 py-3 text-center font-bold tabular-nums">
                        <span
                          v-if="p.tabRank <= 3"
                          class="inline-flex items-center justify-center w-6 h-6 rounded-lg font-extrabold text-[11px]"
                          :class="
                            p.tabRank === 1
                              ? 'bg-amber-100 dark:bg-amber-500/20 text-amber-800 dark:text-amber-300'
                              : p.tabRank === 2
                                ? 'bg-slate-200 dark:bg-slate-700 text-slate-700 dark:text-slate-200'
                                : 'bg-orange-100 dark:bg-orange-500/20 text-orange-800 dark:text-orange-300'
                          "
                        >
                          {{ p.tabRank }}
                        </span>
                        <span v-else class="text-slate-500 dark:text-slate-400 text-xs">#{{ p.tabRank }}</span>
                      </td>

                      <td class="px-4 py-3">
                        <div class="flex items-center gap-2.5">
                          <UserAvatar :src="p.avatar_url" :name="p.name" size="xs" />
                          <span class="truncate font-semibold text-slate-800 dark:text-slate-100">
                            {{ p.name }}
                          </span>
                          <span
                            v-if="isCurrentUser(p)"
                            class="px-1.5 py-0.5 text-[9px] font-extrabold uppercase rounded bg-amber-500 text-white shrink-0"
                          >
                            Anda
                          </span>
                        </div>
                      </td>

                      <td
                        v-if="leaderboardActiveFilter !== 'nonemas'"
                        class="px-3.5 py-3 text-right whitespace-nowrap tabular-nums text-slate-700 dark:text-slate-300"
                      >
                        Rp {{ formatNum(p.total_emas ?? 0) }}
                      </td>

                      <td
                        v-if="leaderboardActiveFilter !== 'emas'"
                        class="px-3.5 py-3 text-right whitespace-nowrap tabular-nums text-slate-700 dark:text-slate-300"
                      >
                        Rp {{ formatNum(p.total_non_emas ?? 0) }}
                      </td>

                      <td
                        v-if="!isCategoryTab"
                        class="px-4 py-3 text-right whitespace-nowrap tabular-nums font-bold text-slate-900 dark:text-white"
                      >
                        Rp {{ formatNum(p.total_omzet ?? 0) }}
                      </td>

                      <td class="px-3.5 py-3 text-right whitespace-nowrap tabular-nums">
                        <span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-md text-xs font-bold bg-amber-50 dark:bg-amber-500/15 text-amber-800 dark:text-amber-300 border border-amber-200/70 dark:border-amber-500/30">
                          {{ p.displayPoints }} pts
                        </span>
                      </td>

                      <td v-if="isCategoryTab" class="px-3.5 py-3 text-right whitespace-nowrap tabular-nums">
                        <span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-md text-xs font-semibold bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-200 border border-slate-200/70 dark:border-slate-700">
                          {{ p.totalPoints }} pts
                        </span>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </template>
          </div>

          <!-- Modal Footer -->
          <div class="px-4 sm:px-6 py-3.5 bg-slate-50 dark:bg-slate-900/70 border-t border-slate-200/80 dark:border-slate-800 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs">
            <div class="flex items-center gap-2.5 text-slate-600 dark:text-slate-400 flex-wrap justify-center sm:justify-start">
              <span>
                Menampilkan <strong class="font-semibold text-slate-800 dark:text-slate-200">{{ filteredPerformers.length }}</strong> dari <strong class="font-semibold text-slate-800 dark:text-slate-200">{{ leaderboard.top_performers?.length || 0 }}</strong> Sales
              </span>
              <template v-if="!isCategoryTab">
                <span aria-hidden="true">•</span>
                <span class="tabular-nums">
                  Total Omzet: <strong class="font-bold text-slate-900 dark:text-white">Rp {{ formatNum(totalLeaderboardOmzet) }}</strong>
                </span>
              </template>
            </div>
            <button
              type="button"
              @click="$emit('update:show', false)"
              class="w-full sm:w-auto min-h-[44px] sm:min-h-[38px] px-5 py-2 bg-slate-800 dark:bg-amber-500 hover:bg-slate-900 dark:hover:bg-amber-600 text-white rounded-xl text-xs font-semibold transition-colors"
            >
              Tutup
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import type { LeaderboardInfo } from '../types/dashboard.types'
import UserAvatar from '~/components/UserAvatar.vue'

interface Props {
  show?: boolean
  leaderboard?: LeaderboardInfo
  selectedSalesUser?: string
  salesName?: string
}

const props = withDefaults(defineProps<Props>(), {
  show: false,
  leaderboard: () => ({ rank: 1, total_participants: 1, gap_to_next: 0, top_performers: [] }),
  selectedSalesUser: '',
  salesName: 'Sales'
})

const emit = defineEmits<{
  (e: 'update:show', val: boolean): void
}>()

const leaderboardSearch = ref('')
const leaderboardActiveFilter = ref<'all' | 'top10' | 'emas' | 'nonemas'>('all')

const filterOptions = [
  { key: 'all' as const, label: 'Semua' },
  { key: 'top10' as const, label: 'Top 10' },
  { key: 'emas' as const, label: 'Emas Terbanyak' },
  { key: 'nonemas' as const, label: 'Elektronik' }
]

const isCurrentUser = (p: { name?: string; employee_id?: number }) => {
  if (!p) return false
  if (props.selectedSalesUser && p.name && p.name.toLowerCase().includes(props.selectedSalesUser.toLowerCase())) {
    return true
  }
  if (props.salesName && p.name && p.name.toLowerCase() === props.salesName.toLowerCase()) {
    return true
  }
  return false
}

const getInitials = (name: string) => {
  if (!name) return 'S'
  const parts = name.trim().split(/\s+/)
  if (parts.length >= 2 && parts[0] && parts[1]) {
    return (parts[0][0] + parts[1][0]).toUpperCase()
  }
  return name.slice(0, 2).toUpperCase()
}

const isCategoryTab = computed(() =>
  leaderboardActiveFilter.value === 'emas' || leaderboardActiveFilter.value === 'nonemas'
)

const activeCategoryLabel = computed(() => {
  if (leaderboardActiveFilter.value === 'emas') return 'Emas'
  if (leaderboardActiveFilter.value === 'nonemas') return 'Elektronik'
  return 'Total Omzet'
})

const activePodiumAmountLabel = computed(() => {
  if (leaderboardActiveFilter.value === 'emas') return 'Emas'
  if (leaderboardActiveFilter.value === 'nonemas') return 'Elektronik'
  return 'Total Omzet'
})

const activePointsColumnLabel = computed(() => {
  if (leaderboardActiveFilter.value === 'emas') return 'Poin Emas'
  if (leaderboardActiveFilter.value === 'nonemas') return 'Poin Elektronik'
  return 'Poin'
})

const totalLeaderboardOmzet = computed(() => {
  const list = props.leaderboard.top_performers || []
  return list.reduce((acc, curr) => acc + (Number(curr.total_omzet) || 0), 0)
})

const roundOneDecimal = (val: number) => Math.round(val * 10) / 10

const tabSortedPerformers = computed(() => {
  const list = (props.leaderboard.top_performers || []).map((p) => {
    const emasPoints = roundOneDecimal((Number(p.total_emas) || 0) / 15000000)
    const nonEmasPoints = roundOneDecimal((Number(p.total_non_emas) || 0) / 2000000)
    const totalPoints = Number(p.points) || roundOneDecimal(emasPoints + nonEmasPoints)
    const displayPoints =
      leaderboardActiveFilter.value === 'emas'
        ? emasPoints
        : leaderboardActiveFilter.value === 'nonemas'
          ? nonEmasPoints
          : totalPoints
    const displayAmount =
      leaderboardActiveFilter.value === 'emas'
        ? (Number(p.total_emas) || 0)
        : leaderboardActiveFilter.value === 'nonemas'
          ? (Number(p.total_non_emas) || 0)
          : (Number(p.total_omzet) || 0)
    return {
      ...p,
      emasPoints,
      nonEmasPoints,
      totalPoints,
      displayPoints,
      displayAmount,
    }
  })

  if (leaderboardActiveFilter.value === 'emas') {
    list.sort((a, b) =>
      (Number(b.total_emas) || 0) - (Number(a.total_emas) || 0) ||
      (Number(b.total_omzet) || 0) - (Number(a.total_omzet) || 0) ||
      (Number(b.points) || 0) - (Number(a.points) || 0)
    )
  } else if (leaderboardActiveFilter.value === 'nonemas') {
    list.sort((a, b) =>
      (Number(b.total_non_emas) || 0) - (Number(a.total_non_emas) || 0) ||
      (Number(b.total_omzet) || 0) - (Number(a.total_omzet) || 0) ||
      (Number(b.points) || 0) - (Number(a.points) || 0)
    )
  } else {
    list.sort((a, b) =>
      (Number(b.total_omzet) || 0) - (Number(a.total_omzet) || 0) ||
      (Number(b.points) || 0) - (Number(a.points) || 0) ||
      (Number(a.rank) || 9999) - (Number(b.rank) || 9999)
    )
  }

  const sliced = leaderboardActiveFilter.value === 'top10' ? list.slice(0, 10) : list
  return sliced.map((p, idx) => ({
    ...p,
    tabRank: idx + 1,
  }))
})

const topThreePerformers = computed(() => {
  return tabSortedPerformers.value.slice(0, 3)
})

const filteredPerformers = computed(() => {
  const query = leaderboardSearch.value.trim().toLowerCase()
  if (!query) return tabSortedPerformers.value
  return tabSortedPerformers.value.filter((p) => (p.name || '').toLowerCase().includes(query))
})

const handleGlobalKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape' && props.show) {
    emit('update:show', false)
  }
}

watch(() => props.show, (isOpen) => {
  if (typeof document !== 'undefined') {
    document.body.style.overflow = isOpen ? 'hidden' : ''
  }
})

onMounted(() => {
  if (typeof window !== 'undefined') {
    window.addEventListener('keydown', handleGlobalKeydown)
  }
})

onUnmounted(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleGlobalKeydown)
  }
  if (typeof document !== 'undefined') {
    document.body.style.overflow = ''
  }
})

const formatNum = (val?: number) => {
  if (!val && val !== 0) return '0'
  return new Intl.NumberFormat('id-ID').format(val)
}
</script>

<style scoped>
.lb-modal-enter-active,
.lb-modal-leave-active {
  transition: opacity 0.2s ease;
}
.lb-modal-enter-from,
.lb-modal-leave-to {
  opacity: 0;
}
.lb-modal-enter-active .lb-modal-card {
  animation: modalPopIn 0.25s cubic-bezier(0.16, 1, 0.3, 1);
}
.lb-modal-leave-active .lb-modal-card {
  transition: transform 0.15s ease, opacity 0.15s ease;
  transform: scale(0.97) translateY(8px);
  opacity: 0;
}

@keyframes modalPopIn {
  0% {
    opacity: 0;
    transform: scale(0.96) translateY(12px);
  }
  100% {
    opacity: 1;
    transform: scale(1) translateY(0);
  }
}
</style>
