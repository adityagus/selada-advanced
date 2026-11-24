<template>
  <div class="grid grid-cols-1 lg:grid-cols-3 gap-4 sm:gap-6">
    <!-- Daily Pacing Chart (2 cols) -->
    <div
      class="lg:col-span-2 bg-white dark:bg-[#111827] rounded-2xl border border-slate-200/80 dark:border-slate-800 p-4 sm:p-6 shadow-xs flex flex-col justify-between transition-colors"
    >
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2 mb-3">
        <div>
          <h3 class="font-semibold text-slate-900 dark:text-slate-100 text-base sm:text-lg">
            Grafik Pacing Harian
          </h3>
          <p class="text-xs text-slate-500 dark:text-slate-400">
            Booking Selada vs Sopiga Pro bulan ini (ketuk tanggal untuk detail)
          </p>
        </div>
        <div class="flex items-center gap-4 text-xs font-medium">
          <div class="flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-full bg-emerald-500"></span>
            <span class="text-slate-600 dark:text-slate-300">Selada</span>
          </div>
          <div class="flex items-center gap-1.5">
            <span class="w-2.5 h-2.5 rounded-full bg-sky-500"></span>
            <span class="text-slate-600 dark:text-slate-300">Sopiga Pro</span>
          </div>
        </div>
      </div>

      <!-- Touch-friendly Selected Day Summary Strip -->
      <div class="mb-3 px-3 py-2 rounded-xl bg-slate-50 dark:bg-slate-900/70 border border-slate-200/70 dark:border-slate-800 flex flex-wrap items-center justify-between gap-2 text-xs">
        <span class="font-semibold text-slate-800 dark:text-slate-200">
          Tgl {{ selectedDay }} {{ selectedDay === currentDay ? '(Hari Ini)' : '' }}
        </span>
        <div class="flex items-center gap-3 sm:gap-4 tabular-nums">
          <span class="text-emerald-700 dark:text-emerald-400 font-semibold">
            Selada: Rp {{ formatNum(getPacingVal(selectedDay, 'selada')) }}
          </span>
          <span class="text-sky-700 dark:text-sky-400 font-semibold">
            Sopiga: Rp {{ formatNum(getPacingVal(selectedDay, 'sopiga')) }}
          </span>
        </div>
      </div>

      <!-- Pacing Chart Bars (horizontally scrollable on very narrow screens if needed) -->
      <div class="overflow-x-auto pb-1">
        <div class="h-40 sm:h-44 min-w-[340px] flex items-end justify-between gap-[3px] sm:gap-1 pt-3 pb-1 px-0.5 relative">
          <button
            v-for="d in daysInMonth"
            :key="d"
            type="button"
            @click="selectedDay = d"
            :aria-label="`Tanggal ${d}: Selada Rp ${formatNum(getPacingVal(d, 'selada'))}, Sopiga Pro Rp ${formatNum(getPacingVal(d, 'sopiga'))}`"
            :aria-pressed="selectedDay === d"
            class="flex-1 h-full flex flex-col justify-end items-center relative group rounded-t-sm transition-colors focus-visible:outline-amber-500"
            :class="[
              selectedDay === d
                ? 'bg-amber-500/10 ring-1 ring-amber-500 z-10'
                : d === currentDay
                  ? 'ring-1 ring-amber-400/70'
                  : 'hover:bg-slate-100/70 dark:hover:bg-slate-800/50'
            ]"
          >
            <!-- Dual Bar -->
            <div class="w-full flex items-end justify-center gap-[1.5px] h-full px-[1px]">
              <div
                class="w-1/2 rounded-t-sm transition-all duration-300"
                :class="
                  getPacingVal(d, 'selada') > 0
                    ? 'bg-emerald-500'
                    : d <= currentDay
                      ? 'bg-emerald-200/70 dark:bg-emerald-900/40'
                      : 'bg-slate-200/70 dark:bg-slate-800'
                "
                :style="{
                  height: `${getPacingHeight(d, 'selada')}%`,
                  opacity: d <= currentDay ? 1 : 0.45
                }"
              ></div>
              <div
                class="w-1/2 rounded-t-sm transition-all duration-300"
                :class="
                  getPacingVal(d, 'sopiga') > 0
                    ? 'bg-sky-500'
                    : d <= currentDay
                      ? 'bg-sky-200/70 dark:bg-sky-900/40'
                      : 'bg-slate-200/70 dark:bg-slate-800'
                "
                :style="{
                  height: `${getPacingHeight(d, 'sopiga')}%`,
                  opacity: d <= currentDay ? 1 : 0.45
                }"
              ></div>
            </div>
          </button>
        </div>
      </div>

      <div class="flex justify-between items-center text-[11px] text-slate-500 dark:text-slate-400 pt-2 tabular-nums">
        <span>Tgl 1</span>
        <span>Tgl 15</span>
        <span>Tgl {{ daysInMonth }}</span>
      </div>
    </div>

    <!-- Live Feed (1 col) -->
    <div class="bg-white dark:bg-[#111827] rounded-2xl border border-slate-200/80 dark:border-slate-800 p-4 sm:p-6 shadow-xs flex flex-col transition-colors">
      <div class="flex items-center justify-between mb-4">
        <h3 class="font-semibold text-slate-900 dark:text-slate-100 text-base sm:text-lg flex items-center gap-2">
          <span>Live Insentif</span>
          <span class="w-2 h-2 rounded-full bg-emerald-500 inline-block" aria-hidden="true"></span>
        </h3>
        <span class="text-[11px] text-slate-500 dark:text-slate-400 tabular-nums">
          {{ liveFeeds.length }} item
        </span>
      </div>

      <!-- Empty State -->
      <div
        v-if="liveFeeds.length === 0"
        class="flex-1 py-8 px-4 text-center rounded-xl border border-dashed border-slate-200 dark:border-slate-800 flex flex-col items-center justify-center gap-2"
      >
        <p class="text-xs font-semibold text-slate-700 dark:text-slate-300">
          Belum ada insentif tercatat
        </p>
        <p class="text-[11px] text-slate-500 dark:text-slate-400">
          Realisasi pencairan atau bonus terbaru akan muncul di sini.
        </p>
      </div>

      <div v-else class="flex-1 space-y-2.5 overflow-y-auto max-h-[320px] pr-1">
        <div
          v-for="(feed, idx) in liveFeeds"
          :key="idx"
          @click="selectedFeed = feed"
          class="p-3 rounded-xl bg-slate-50 dark:bg-slate-900/60 border border-slate-200/70 dark:border-slate-800 hover:border-amber-300 dark:hover:border-amber-500/50 hover:bg-amber-50/30 dark:hover:bg-amber-950/20 flex items-center justify-between gap-3 cursor-pointer transition-all group"
        >
          <div class="flex items-center gap-3 min-w-0">
            <div
              class="w-9 h-9 rounded-xl flex items-center justify-center border shrink-0"
              :class="getFeedBadgeClass(feed)"
            >
              <AppIcon name="coin" v-if="getFeedCategory(feed) === 'emas'" class="w-4 h-4" />
              <AppIcon name="monitor" v-else-if="getFeedCategory(feed) === 'nonemas'" class="w-4 h-4" />
              <AppIcon name="user-plus" v-else-if="getFeedCategory(feed) === 'cif'" class="w-4 h-4" />
              <AppIcon name="star" v-else class="w-4 h-4" />
            </div>
            <div class="min-w-0">
              <p class="text-xs font-semibold text-slate-800 dark:text-slate-100 truncate group-hover:text-amber-600 dark:group-hover:text-amber-400 transition-colors">
                {{ feed.type }}
              </p>
              <p class="text-[10px] text-slate-500 dark:text-slate-400 uppercase tracking-tight font-medium truncate">
                {{ feed.code }} • {{ feed.customer }}
              </p>
            </div>
          </div>
          <div class="flex items-center gap-2 shrink-0">
            <div class="text-right tabular-nums">
              <p class="text-xs font-bold text-emerald-600 dark:text-emerald-400">
                +Rp {{ formatNum(feed.amount) }}
              </p>
              <p class="text-[10px] text-amber-700 dark:text-amber-400 font-medium">
                {{ feed.sub }}
              </p>
            </div>
            <button
              type="button"
              @click.stop="selectedFeed = feed"
              title="Lihat Detail"
              aria-label="Lihat Detail Live Feed"
              class="w-7 h-7 rounded-lg bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-slate-400 group-hover:text-amber-600 dark:group-hover:text-amber-400 group-hover:border-amber-300 flex items-center justify-center transition-colors"
            >
              <AppIcon name="eye" class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Live Feed Detail Modal -->
    <Teleport to="body">
      <div
        v-if="selectedFeed"
        class="fixed inset-0 z-[999] bg-slate-950/60 flex items-center justify-center p-4"
        @click.self="selectedFeed = null"
      >
        <div
          role="dialog"
          aria-modal="true"
          class="bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 rounded-2xl max-w-md w-full p-5 shadow-2xl space-y-4"
        >
          <div class="flex items-start justify-between gap-3 border-b border-slate-100 dark:border-slate-800 pb-3">
            <div class="flex items-center gap-3 min-w-0">
              <div
                class="w-10 h-10 rounded-xl flex items-center justify-center border shrink-0"
                :class="getFeedBadgeClass(selectedFeed)"
              >
                <AppIcon name="coin" v-if="getFeedCategory(selectedFeed) === 'emas'" class="w-5 h-5" />
                <AppIcon name="monitor" v-else-if="getFeedCategory(selectedFeed) === 'nonemas'" class="w-5 h-5" />
                <AppIcon name="user-plus" v-else-if="getFeedCategory(selectedFeed) === 'cif'" class="w-5 h-5" />
                <AppIcon name="star" v-else class="w-5 h-5" />
              </div>
              <div class="min-w-0">
                <h3 class="text-sm font-bold text-slate-900 dark:text-white truncate">
                  {{ selectedFeed.type }}
                </h3>
                <p class="text-xs font-mono text-slate-500 dark:text-slate-400 truncate">
                  {{ selectedFeed.code }}
                </p>
              </div>
            </div>
            <button
              type="button"
              @click="selectedFeed = null"
              class="p-1.5 rounded-lg text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800"
              aria-label="Tutup modal detail"
            >
              <AppIcon name="close" class="w-4 h-4" />
            </button>
          </div>

          <div class="bg-emerald-50/70 dark:bg-emerald-950/30 border border-emerald-200/80 dark:border-emerald-800/60 rounded-xl p-3.5 flex items-center justify-between">
            <span class="text-xs font-semibold text-emerald-800 dark:text-emerald-300">Estimasi Insentif</span>
            <span class="text-lg font-extrabold text-emerald-700 dark:text-emerald-400 tabular-nums">
              +Rp {{ formatNum(selectedFeed.amount) }}
            </span>
          </div>

          <div class="grid grid-cols-2 gap-3 text-xs bg-slate-50 dark:bg-slate-900/60 border border-slate-200/70 dark:border-slate-800 rounded-xl p-3.5">
            <div class="min-w-0">
              <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Customer</span>
              <span class="font-semibold text-slate-800 dark:text-slate-100 block truncate mt-0.5">{{ selectedFeed.customer || '-' }}</span>
            </div>
            <div class="min-w-0">
              <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Tanggal</span>
              <span class="font-medium text-slate-700 dark:text-slate-200 block truncate mt-0.5">{{ selectedFeed.date || '-' }}</span>
            </div>
            <div class="min-w-0">
              <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Nominal Pinjaman (UP)</span>
              <span class="font-bold text-slate-800 dark:text-slate-100 tabular-nums block mt-0.5">
                Rp {{ formatNum(selectedFeed.loan_amount ?? 0) }}
              </span>
            </div>
            <div class="min-w-0">
              <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Perolehan Poin</span>
              <span class="font-bold text-amber-600 dark:text-amber-400 tabular-nums block mt-0.5">
                {{ selectedFeed.poin ?? 0 }} pts
              </span>
            </div>
            <div class="col-span-2 min-w-0 pt-2 border-t border-slate-200/70 dark:border-slate-800">
              <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Keterangan</span>
              <span class="text-slate-700 dark:text-slate-300 block mt-0.5">{{ selectedFeed.sub || '-' }}</span>
            </div>
          </div>

          <div class="flex justify-end pt-1">
            <button
              type="button"
              @click="selectedFeed = null"
              class="px-5 py-2 rounded-xl bg-slate-900 dark:bg-amber-500 hover:bg-slate-800 dark:hover:bg-amber-600 text-white text-xs font-semibold transition-colors cursor-pointer"
            >
              Tutup
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import type { LiveFeedItem } from '../types/dashboard.types'

interface Props {
  pacingSelada?: Record<number, number>
  pacingSopiga?: Record<number, number>
  liveFeeds?: LiveFeedItem[]
}

const props = withDefaults(defineProps<Props>(), {
  pacingSelada: () => ({}),
  pacingSopiga: () => ({}),
  liveFeeds: () => []
})

const now = new Date()
const currentDay = now.getDate()
const daysInMonth = new Date(now.getFullYear(), now.getMonth() + 1, 0).getDate()
const selectedDay = ref(currentDay)
const selectedFeed = ref<LiveFeedItem | null>(null)

const getPacingVal = (day: number, type: 'selada' | 'sopiga') => {
  const data = type === 'selada' ? props.pacingSelada : props.pacingSopiga
  return data[day] || 0
}

const getPacingHeight = (day: number, type: 'selada' | 'sopiga') => {
  const val = getPacingVal(day, type)
  const maxVal = 5000000
  if (day > currentDay) return 8
  if (val === 0) return 12
  return Math.min(100, Math.max(15, (val / maxVal) * 85 + 15))
}

const getFeedCategory = (feed: any) => {
  if (feed.isBonus || feed.is_bonus || (feed.type && feed.type.toLowerCase().includes('bonus'))) {
    return 'bonus'
  }
  const typeStr = (feed.type || '').toLowerCase()
  const iconStr = (feed.iconText || '').toLowerCase()
  if (typeStr.includes('cif') || typeStr.includes('nasabah') || iconStr === 'cif') {
    return 'cif'
  }
  if (typeStr.includes('elektronik') || typeStr.includes('laptop') || typeStr.includes('hp') || iconStr === 'el' || typeStr.includes('non emas')) {
    return 'nonemas'
  }
  return 'emas'
}

const getFeedBadgeClass = (feed: any) => {
  const cat = getFeedCategory(feed)
  if (cat === 'bonus') return 'bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border-amber-200/80 dark:border-amber-500/30'
  if (cat === 'cif') return 'bg-blue-50 dark:bg-blue-500/15 text-blue-700 dark:text-blue-300 border-blue-200/80 dark:border-blue-500/30'
  if (cat === 'nonemas') return 'bg-sky-50 dark:bg-sky-500/15 text-sky-700 dark:text-sky-300 border-sky-200/80 dark:border-sky-500/30'
  return 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-200/80 dark:border-emerald-500/30'
}

const formatNum = (val?: number) => {
  if (!val && val !== 0) return '0'
  return new Intl.NumberFormat('id-ID').format(val)
}
</script>
