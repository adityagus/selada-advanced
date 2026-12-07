<template>
  <div class="space-y-4 sm:space-y-6">
    <!-- Review Sales Controls -->
    <div
      v-if="isReview && sortedSalesList.length > 0"
      class="bg-white dark:bg-[#111827] border border-slate-200/80 dark:border-slate-800 rounded-2xl p-3.5 sm:p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3 shadow-xs transition-colors"
    >
      <div class="flex items-center gap-2 font-medium text-xs text-slate-600 dark:text-slate-300">
        <AppIcon name="user" class="w-4 h-4 text-amber-500 shrink-0" />
        <label for="review-sales-select">Pilih Sales Person:</label>
      </div>
      <div class="flex items-center gap-2.5 flex-wrap w-full sm:w-auto">
        <select
          id="review-sales-select"
          :value="selectedSalesUser"
          @change="$emit('update:selectedSalesUser', ($event.target as HTMLSelectElement).value)"
          class="w-full sm:w-auto sm:min-w-[240px] min-h-[44px] px-3.5 py-2 bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-700 rounded-xl text-xs sm:text-sm font-medium text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 transition-colors"
        >
          <option v-for="s in sortedSalesList" :key="s.username" :value="s.username">
            {{ s.nama }} - {{ s.nm_jabatan || 'SALES' }} (Omzet: Rp {{ formatNum(s.total_omzet || 0) }})
          </option>
        </select>
        <button
          type="button"
          @click="$emit('review-change')"
          :disabled="isFetching"
          class="flex-1 sm:flex-none min-h-[44px] inline-flex items-center justify-center gap-2 px-4 py-2 bg-amber-500 hover:bg-amber-600 active:scale-[0.98] text-white font-semibold text-xs sm:text-sm rounded-xl shadow-xs transition-all disabled:opacity-50"
        >
          <AppIcon name="refresh" class="w-4 h-4" :class="{ 'animate-spin': isFetching }" />
          <span>Ganti Sales</span>
        </button>
        <button
          v-if="selectedSalesUser"
          type="button"
          @click="$emit('review-reset')"
          class="min-h-[44px] px-3 py-2 text-xs text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white font-semibold rounded-xl hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
        >
          Reset
        </button>
      </div>
    </div>

    <!-- Hero & Leaderboard Row -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-4 sm:gap-5">
      <!-- Hero Incentive Card (2 cols) -->
      <div
        class="lg:col-span-2 bg-[#0f172a] dark:bg-[#0b1120] border border-slate-800/90 text-white rounded-2xl p-5 sm:p-6 md:p-7 shadow-sm flex flex-col justify-center"
      >
        <div class="flex flex-col md:flex-row justify-between items-stretch md:items-center gap-5 sm:gap-6">
          <div class="space-y-3.5 flex-1 min-w-0">
            <div class="flex items-center justify-between sm:justify-start gap-3">
              <span class="text-sm sm:text-base font-semibold text-amber-400">
                {{ isQualified ? 'Estimasi Insentif Bulan Ini' : 'Potensi Insentif Terkumpul' }}
              </span>

              <button
                @click="isPrivate = !isPrivate"
                type="button"
                :aria-pressed="isPrivate"
                :aria-label="isPrivate ? 'Tampilkan nominal insentif' : 'Sembunyikan nominal insentif'"
                :class="
                  isPrivate
                    ? 'bg-slate-800 text-slate-200 border-slate-700 hover:bg-slate-700'
                    : 'bg-amber-500/15 text-amber-300 border-amber-500/30 hover:bg-amber-500/25'
                "
                class="min-w-[44px] min-h-[44px] sm:min-w-[36px] sm:min-h-[36px] px-2.5 rounded-xl border text-xs flex items-center justify-center gap-1.5 transition-colors shrink-0"
                :title="isPrivate ? 'Tampilkan Nilai' : 'Sembunyikan Nilai'"
              >
                <AppIcon name="eye-off" v-if="isPrivate" class="w-4 h-4" />
                <AppIcon name="eye" v-else class="w-4 h-4" />
              </button>
            </div>

            <!-- Incentive Display -->
            <div class="flex items-baseline gap-2 flex-wrap">
              <span class="text-xl sm:text-2xl text-slate-400 font-normal">Rp</span>
              <h2 class="text-3xl sm:text-4xl lg:text-[2.65rem] font-bold tracking-tight text-white select-none tabular-nums break-all leading-none">
                <template v-if="isPrivate">••••••••</template>
                <template v-else>{{ formatNum(estIncentive) }}</template>
              </h2>
            </div>

            <!-- Qualification Status -->
            <div class="pt-0.5">
              <div
                v-if="isPrivate"
                class="inline-flex items-center gap-2 px-3 py-1.5 rounded-xl text-xs font-medium bg-slate-800/80 border border-slate-700/80 text-slate-400"
              >
                <AppIcon name="lock" class="w-3.5 h-3.5 text-slate-400 shrink-0" />
                <span>Nominal & status disembunyikan</span>
              </div>
              <div
                v-else
                class="inline-flex items-center gap-2 px-3 py-1.5 rounded-xl text-xs font-medium"
                :class="
                  isQualified
                    ? 'bg-emerald-500/15 border border-emerald-500/30 text-emerald-300'
                    : 'bg-slate-800 border border-slate-700 text-slate-200'
                "
              >
                <AppIcon name="check-circle" v-if="isQualified" class="w-4 h-4 text-emerald-400 shrink-0" />
                <AppIcon name="lock" v-else class="w-4 h-4 text-amber-400 shrink-0" />
                <span>
                  {{ isQualified ? 'Qualified' : 'Potensi Terkunci' }} • Grade {{ userGrade }} (Rate
                  {{ isQualified ? appliedRate : appliedRate || 25 }}%)
                </span>
              </div>
            </div>
          </div>

          <!-- Target Progress Panel -->
          <div class="w-full md:w-80 lg:w-[355px] shrink-0 bg-slate-800/60 rounded-xl p-4 sm:p-5 border border-slate-700/70 space-y-3">
            <div class="flex justify-between items-center text-xs">
              <span class="text-slate-300 font-medium">Target Progress</span>
              <span class="font-bold text-white tabular-nums">{{ pointTotal }} / {{ targetGoalPoints }} Poin</span>
            </div>

            <div class="w-full bg-slate-900 rounded-full h-2.5 overflow-hidden">
              <div
                class="bg-amber-400 h-full rounded-full transition-all duration-700 ease-out"
                :style="{ width: `${Math.min(100, Math.max(0, targetProgressPct))}%` }"
              ></div>
            </div>

            <div class="flex items-start justify-between gap-2.5 pt-0.5">
              <p class="text-xs text-slate-200 font-medium leading-relaxed">
                {{ targetDescription }}
              </p>
              <span class="text-xs font-bold text-emerald-400 tabular-nums shrink-0 bg-emerald-500/10 border border-emerald-500/20 px-2 py-0.5 rounded-md">
                {{ targetProgressPct }}%
              </span>
            </div>

            <!-- Motivation Footer -->
            <div
              class="pt-2.5 border-t border-slate-700/60 flex items-center gap-2 text-xs text-slate-300 min-h-[28px]"
              @mouseenter="pauseCarousel = true"
              @mouseleave="pauseCarousel = false"
            >
              <AppIcon :name="currentMotivationSlide.icon" class="w-4 h-4 text-amber-400 shrink-0" />
              <div class="relative flex-1 overflow-hidden">
                <Transition name="motivation-slide" mode="out-in">
                  <span :key="activeSlideIndex" class="leading-snug block">
                    {{ currentMotivationSlide.text }}
                  </span>
                </Transition>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Leaderboard / Ranking Card (1 col) -->
      <div
        class="bg-white dark:bg-[#111827] rounded-2xl p-5 sm:p-6 border border-slate-200/80 dark:border-slate-800 shadow-xs flex flex-col justify-between transition-colors"
        @mouseenter="pauseLbCarousel = true"
        @mouseleave="pauseLbCarousel = false"
      >
        <div class="space-y-4">
          <!-- Card Header with Custom Trophy / Rank Crest -->
          <div class="flex items-center justify-between gap-3">
            <div>
              <h3 class="text-xs font-semibold text-slate-500 dark:text-slate-400">
                Posisi Leaderboard
              </h3>
<<<<<<< Updated upstream
              <div class="flex items-baseline gap-2 mt-1 tabular-nums">
=======
              <div v-if="isFetching" class="mt-1.5 space-y-1.5">
                <div class="h-8 w-28 rounded-lg bg-slate-200 dark:bg-slate-800 animate-pulse" />
                <p class="text-xs font-medium text-slate-400 dark:text-slate-500">
                  Loading...
                </p>
              </div>
              <div v-else-if="!hasLeaderboardOmzet" class="mt-1.5">
                <span class="text-lg sm:text-xl font-bold text-slate-700 dark:text-slate-200 tracking-tight leading-snug block">
                  Belum Masuk Kualifikasi
                </span>
                <p class="text-xs font-medium text-slate-500 dark:text-slate-400 mt-0.5">
                  Belum ada omzet bulan ini
                </p>
              </div>
              <div v-else class="flex items-baseline gap-2 mt-1 tabular-nums">
>>>>>>> Stashed changes
                <Transition name="rank-pop" mode="out-in">
                  <span :key="leaderboard.rank" class="text-3xl sm:text-4xl font-extrabold text-slate-900 dark:text-white tracking-tight leading-none">
                    #{{ animatedRank }}
                  </span>
                </Transition>
                <span class="text-xs font-medium text-slate-500 dark:text-slate-400">
                  dari {{ leaderboard.total_participants }} Sales
                </span>
              </div>
            </div>

            <!-- Custom Crisp Trophy SVG Crest (replaces generic sparkles) -->
            <div
              class="w-12 h-12 rounded-xl flex items-center justify-center shrink-0 border"
              :class="
<<<<<<< Updated upstream
                leaderboard.rank === 1
                  ? 'bg-amber-50 dark:bg-amber-500/15 border-amber-200 dark:border-amber-500/30 text-amber-600 dark:text-amber-400'
                  : leaderboard.rank <= 3
                    ? 'bg-slate-100 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200'
                    : 'bg-slate-50 dark:bg-slate-800/60 border-slate-200/80 dark:border-slate-800 text-slate-500 dark:text-slate-400'
=======
                isFetching || !hasLeaderboardOmzet
                  ? 'bg-slate-50 dark:bg-slate-800/60 border-slate-200/80 dark:border-slate-800 text-slate-400 dark:text-slate-500'
                  : leaderboard.rank === 1
                    ? 'bg-amber-50 dark:bg-amber-500/15 border-amber-200 dark:border-amber-500/30 text-amber-600 dark:text-amber-400'
                    : leaderboard.rank <= 3
                      ? 'bg-slate-100 dark:bg-slate-800 border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200'
                      : 'bg-slate-50 dark:bg-slate-800/60 border-slate-200/80 dark:border-slate-800 text-slate-500 dark:text-slate-400'
>>>>>>> Stashed changes
              "
              aria-hidden="true"
            >
              <svg viewBox="0 0 24 24" class="w-6 h-6" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                <path d="M6 9H4.5a2.5 2.5 0 0 1 0-5H6" />
                <path d="M18 9h1.5a2.5 2.5 0 0 0 0-5H18" />
                <path d="M4 22h16" />
                <path d="M10 14.66V17c0 .55-.47.98-.97 1.21C7.85 18.75 7 20.24 7 22" />
                <path d="M14 14.66V17c0 .55.47.98.97 1.21C16.15 18.75 17 20.24 17 22" />
                <path d="M18 2H6v7a6 6 0 0 0 12 0V2Z" />
              </svg>
            </div>
          </div>

          <!-- Context Box & Carousel -->
          <div class="rounded-xl bg-slate-50 dark:bg-slate-900/60 border border-slate-200/70 dark:border-slate-800 p-3 space-y-2">
            <div class="min-h-[36px] flex items-center overflow-hidden">
<<<<<<< Updated upstream
              <Transition name="motivation-slide" mode="out-in">
=======
              <p v-if="isFetching" class="text-xs text-slate-500 dark:text-slate-400 animate-pulse">
                Memuat data leaderboard...
              </p>
              <Transition v-else name="motivation-slide" mode="out-in">
>>>>>>> Stashed changes
                <p
                  :key="activeLbSlideIndex"
                  class="text-xs text-slate-600 dark:text-slate-300 leading-relaxed"
                >
                  <template v-if="activeLbSlideIndex === 0">
<<<<<<< Updated upstream
                    <template v-if="leaderboard.rank === 1">
=======
                    <template v-if="!hasLeaderboardOmzet">
                      Belum ada omzet pencairan bulan ini. Mulai transaksi pertama untuk masuk peringkat Leaderboard.
                    </template>
                    <template v-else-if="leaderboard.rank === 1">
>>>>>>> Stashed changes
                      <strong class="text-emerald-600 dark:text-emerald-400 font-semibold">Memimpin #1!</strong> Pertahankan posisi puncak Anda bulan ini.
                    </template>
                    <template v-else>
                      Butuh
                      <strong class="text-emerald-600 dark:text-emerald-400 font-semibold tabular-nums">Rp {{ formatNum(animatedGap) }}</strong>
                      omzet lagi untuk menyalip ke peringkat #{{ Math.max(1, leaderboard.rank - 1) }}.
                    </template>
                  </template>
                  <template v-else-if="activeLbSlideIndex === 1 && topPerformerOne">
                    <span class="inline-flex items-center gap-1.5 align-middle">
                      <span>Peringkat #1:</span>
                      <UserAvatar :src="topPerformerOne.avatar_url" :name="topPerformerOne.name" size="xs" class="inline-flex" />
                      <strong class="text-amber-700 dark:text-amber-400 font-semibold">{{ topPerformerOne.name }}</strong>
                      <span>(Rp {{ formatNum(topPerformerOne.total_omzet) }})</span>
                    </span>
                  </template>
                  <template v-else>
                    <strong class="text-amber-700 dark:text-amber-400 font-semibold">Kejar terus transaksi</strong>
                    untuk naik peringkat di Leaderboard cabang.
                  </template>
                </p>
              </Transition>
            </div>

            <div class="flex items-center justify-between pt-1 border-t border-slate-200/60 dark:border-slate-800">
              <span class="text-[11px] font-medium text-slate-500 dark:text-slate-400">
<<<<<<< Updated upstream
                {{ leaderboard.rank === 1 ? 'Top Performer' : `Target #${Math.max(1, leaderboard.rank - 1)}` }}
=======
                {{
                  isFetching
                    ? 'Memuat...'
                    : !hasLeaderboardOmzet
                      ? 'Belum Kualifikasi'
                      : leaderboard.rank === 1
                        ? 'Top Performer'
                        : `Target #${Math.max(1, leaderboard.rank - 1)}`
                }}
>>>>>>> Stashed changes
              </span>
              <div class="flex items-center gap-1">
                <button
                  v-for="idx in lbSlideCount"
                  :key="idx"
                  type="button"
                  @click="activeLbSlideIndex = idx - 1"
                  class="p-1.5 rounded-full flex items-center justify-center"
                  :aria-label="`Tampilkan info leaderboard ${idx}`"
                >
                  <span
                    class="h-1.5 rounded-full transition-all duration-300 block"
                    :class="activeLbSlideIndex === idx - 1 ? 'w-4 bg-amber-500' : 'w-1.5 bg-slate-300 dark:bg-slate-700'"
                  />
                </button>
              </div>
            </div>
          </div>
        </div>

        <button
          type="button"
          @click="$emit('open-leaderboard')"
          class="mt-4 min-h-[44px] px-4 py-2.5 text-xs font-semibold bg-amber-500 hover:bg-amber-600 active:scale-[0.98] text-white rounded-xl shadow-xs transition-all flex items-center justify-center gap-2 w-full"
        >
          <AppIcon name="chart" class="w-4 h-4" />
          <span>Lihat Leaderboard Lengkap</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import type { LeaderboardInfo } from '../types/dashboard.types'
import UserAvatar from '~/components/UserAvatar.vue'

interface Props {
  isReview?: boolean
  selectedSalesUser?: string
  sortedSalesList?: any[]
  isFetching?: boolean
  estIncentive?: number
  isQualified?: boolean
  userGrade?: string
  appliedRate?: number
  pointTotal?: number
  targetGoalPoints?: number
  targetProgressPct?: number
  targetDescription?: string
  motivationText?: string
  labelPoint?: { icon: string; text: string }
  labelLeaderboard?: { icon: string; text: string }
  emasSubText?: string
  nonEmasSubText?: string
  leaderboard?: LeaderboardInfo
}

const props = withDefaults(defineProps<Props>(), {
  isReview: false,
  selectedSalesUser: '',
  sortedSalesList: () => [],
  isFetching: false,
  estIncentive: 0,
  isQualified: false,
  userGrade: 'JUNIOR',
  appliedRate: 25,
  pointTotal: 0,
  targetGoalPoints: 25,
  targetProgressPct: 0,
  targetDescription: 'Mengejar Qualified 1 (Target: 25 Poin)',
  motivationText: 'Semangat! Kejar Poin untuk Bonus Insentif!',
  labelPoint: undefined,
  labelLeaderboard: undefined,
  emasSubText: '',
  nonEmasSubText: '',
  leaderboard: () => ({ rank: 1, total_participants: 1, gap_to_next: 0, top_performers: [] })
})

defineEmits<{
  (e: 'update:selectedSalesUser', val: string): void
  (e: 'review-change'): void
  (e: 'review-reset'): void
  (e: 'open-leaderboard'): void
}>()

const hasLeaderboardOmzet = computed(() => Number(props.leaderboard?.total_omzet ?? 0) > 0)

const isPrivate = ref(true)
const activeSlideIndex = ref(0)
const pauseCarousel = ref(false)

const motivationSlides = computed(() => {
  const slides: Array<{ icon: string; text: string }> = []

  if (props.motivationText) {
    slides.push({ icon: 'bolt', text: props.motivationText })
  }
  if (props.labelPoint?.text) {
    slides.push({ icon: 'star', text: props.labelPoint.text })
  } else {
    const remainingPts = Math.max(0, (props.targetGoalPoints || 25) - (props.pointTotal || 0))
    if (props.isQualified) {
      slides.push({
        icon: 'check-circle',
        text: 'Target Qualified Tercapai! Tambah transaksi untuk raih insentif maksimal.'
      })
    } else {
      slides.push({
        icon: 'star',
        text: `Kejar ${remainingPts} Poin lagi sebelum akhir bulan agar insentif cair!`
      })
    }
  }

<<<<<<< Updated upstream
  if (props.labelLeaderboard?.text) {
=======
  if (props.isFetching) {
    slides.push({ icon: 'chart', text: 'Memuat data posisi Leaderboard...' })
  } else if (!hasLeaderboardOmzet.value) {
    slides.push({
      icon: 'chart',
      text: 'Belum masuk kualifikasi Leaderboard. Mulai transaksi untuk meraih peringkat!'
    })
  } else if (props.labelLeaderboard?.text) {
>>>>>>> Stashed changes
    slides.push({ icon: 'chart', text: props.labelLeaderboard.text })
  } else if (props.leaderboard?.rank) {
    slides.push({
      icon: 'chart',
      text:
        props.leaderboard.rank === 1
          ? 'Peringkat #1 Leaderboard! Pertahankan posisimu di puncak bulan ini.'
          : `Peringkat #${props.leaderboard.rank}! Tambah pencairan untuk naik posisi di Leaderboard.`
    })
  }

  if (props.emasSubText) {
    slides.push({ icon: 'coin', text: `Gadai Emas: ${props.emasSubText}` })
  }

  return slides
})

const currentMotivationSlide = computed(() => {
  const list = motivationSlides.value
  if (!list.length) return { icon: 'bolt', text: props.motivationText }
  return list[activeSlideIndex.value % list.length] || list[0]
})

const activeLbSlideIndex = ref(0)
const pauseLbCarousel = ref(false)
const animatedRank = ref(props.leaderboard?.rank || 1)
const animatedGap = ref(props.leaderboard?.gap_to_next || 0)

const topPerformerOne = computed(() => {
  return (props.leaderboard?.top_performers || [])[0] || null
})

const lbSlideCount = computed(() => {
  return topPerformerOne.value ? 3 : 2
})

const animateNumber = (from: number, to: number, duration: number, onUpdate: (val: number) => void) => {
  if (typeof window === 'undefined') {
    onUpdate(to)
    return
  }
  const start = performance.now()
  const step = (now: number) => {
    const progress = Math.min(1, (now - start) / duration)
    const eased = 1 - Math.pow(1 - progress, 3)
    onUpdate(Math.round(from + (to - from) * eased))
    if (progress < 1) {
      requestAnimationFrame(step)
    }
  }
  requestAnimationFrame(step)
}

watch(
  () => [props.leaderboard?.rank, props.leaderboard?.gap_to_next],
  ([newRank, newGap]) => {
    animateNumber(animatedRank.value, Number(newRank) || 1, 500, (v) => (animatedRank.value = v))
    animateNumber(animatedGap.value, Number(newGap) || 0, 700, (v) => (animatedGap.value = v))
  },
  { immediate: true }
)

let carouselTimer: ReturnType<typeof setInterval> | null = null
let tickerTimer: ReturnType<typeof setInterval> | null = null

onMounted(() => {
  carouselTimer = setInterval(() => {
    if (!pauseCarousel.value && motivationSlides.value.length > 1) {
      activeSlideIndex.value = (activeSlideIndex.value + 1) % motivationSlides.value.length
    }
  }, 4500)

  tickerTimer = setInterval(() => {
    if (!pauseLbCarousel.value && lbSlideCount.value > 1) {
      activeLbSlideIndex.value = (activeLbSlideIndex.value + 1) % lbSlideCount.value
    }
  }, 4000)
})

onUnmounted(() => {
  if (carouselTimer) clearInterval(carouselTimer)
  if (tickerTimer) clearInterval(tickerTimer)
})

const formatNum = (val?: number) => {
  if (!val && val !== 0) return '0'
  return new Intl.NumberFormat('id-ID').format(val)
}
</script>

<style scoped>
.motivation-slide-enter-active,
.motivation-slide-leave-active {
  transition: all 0.3s cubic-bezier(0.16, 1, 0.3, 1);
}
.motivation-slide-enter-from {
  opacity: 0;
  transform: translateY(8px);
}
.motivation-slide-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}

.rank-pop-enter-active,
.rank-pop-leave-active {
  transition: all 0.25s cubic-bezier(0.34, 1.56, 0.64, 1);
}
.rank-pop-enter-from {
  opacity: 0;
  transform: scale(0.85) translateY(4px);
}
.rank-pop-leave-to {
  opacity: 0;
  transform: scale(1.08) translateY(-4px);
}
</style>
