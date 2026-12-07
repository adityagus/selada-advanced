<template>
  <div class="space-y-6 pb-12 font-sans">
    <!-- Header -->
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold text-slate-900 dark:text-slate-100 tracking-tight">Laporan Performance Sales</h1>
        <p class="text-slate-500 dark:text-slate-400 text-sm">Monitoring realisasi aktivitas inquiry & rencana sales, tingkat konversi, dan rekapitulasi per periode.</p>
      </div>
      <div class="flex items-center gap-3">
        <button @click="exportExcel" class="inline-flex items-center gap-2 bg-emerald-600 hover:bg-emerald-700 text-white font-medium px-4 py-2.5 rounded-xl text-sm transition-all shadow-xs cursor-pointer">
          <AppIcon name="download" class="w-4 h-4 text-white" />
          Export Excel
        </button>
      </div>
    </div>

    <!-- Summary Performance Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-1 lg:grid-cols-3 gap-4">
      <div class="bg-white dark:bg-[#111827] p-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-xs transition-colors">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">Total Booking Periodik</span>
        <div class="text-2xl font-bold text-slate-900 dark:text-white mt-1 tabular-nums">{{ summaryMetrics.totalBookings }}</div>
      </div>

      <div class="bg-white dark:bg-[#111827] p-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-xs transition-colors">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">Pencairan SBG (Deal)</span>
        <div class="text-2xl font-bold text-emerald-600 dark:text-emerald-400 mt-1 tabular-nums">{{ summaryMetrics.totalSbg }}</div>
      </div>

      <div class="bg-white dark:bg-[#111827] p-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-xs transition-colors">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">Estimasi UP Terkumpul</span>
        <div class="text-xl font-bold text-blue-600 dark:text-sky-400 mt-1 tabular-nums">Rp {{ formatNum(summaryMetrics.totalEstimatedUp) }}</div>
      </div>
    </div>

    <!-- Main Report Card -->
    <div class="bg-white dark:bg-[#111827] rounded-2xl border border-slate-200/80 dark:border-slate-800 p-4 sm:p-6 shadow-xs space-y-6 transition-colors">
      <!-- Tabs -->
      <div class="flex gap-6 border-b border-slate-200 dark:border-slate-800">
        <button
          v-for="t in tabs"
          :key="t"
          @click="activeTab = t"
          class="pb-3 text-sm font-medium transition-all cursor-pointer relative"
          :class="activeTab === t ? 'text-amber-600 dark:text-amber-400 border-b-2 border-amber-500 font-semibold' : 'text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-200'"
        >
          {{ t }}
        </button>
      </div>

      <!-- Filter Controls Bar -->
      <div class="flex flex-col sm:flex-row items-end gap-4 bg-slate-50 dark:bg-slate-900/60 p-4 rounded-xl border border-slate-200 dark:border-slate-800">
        <div class="w-full sm:w-48">
          <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1" for="month-select">Bulan</label>
          <select id="month-select" v-model="inputMonth" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100">
            <option v-for="(m, idx) in months" :key="idx" :value="idx + 1">
              {{ m }}
            </option>
          </select>
        </div>

        <div class="w-full sm:w-36">
          <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1" for="year-select">Tahun</label>
          <select id="year-select" v-model="inputYear" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100">
            <option v-for="y in years" :key="y" :value="y">
              {{ y }}
            </option>
          </select>
        </div>

        <button @click="applyFilter" class="w-full sm:w-auto px-5 py-2.5 bg-amber-500 hover:bg-amber-600 text-white font-medium rounded-xl text-sm transition-all shadow-sm flex items-center justify-center gap-1.5 cursor-pointer">
          <AppIcon name="search" class="w-4 h-4" />
          Apply Filter
        </button>
      </div>

      <!-- TAB CONTENT 1: DAFTAR BOOKING -->
      <div v-if="activeTab === 'Daftar Booking'">
        <div v-if="showTable" class="overflow-x-auto border border-slate-200/80 dark:border-slate-800 rounded-xl">
          <table class="w-full text-left border-collapse text-sm">
            <thead>
              <tr class="bg-slate-50/80 dark:bg-slate-900/80 border-b border-slate-200 dark:border-slate-800 text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
                <th class="px-5 py-3.5">No</th>
                <th class="px-5 py-3.5">Nama Customer</th>
                <th class="px-5 py-3.5">Tanggal Rencana / Booking</th>
                <th class="px-5 py-3.5">Sumber Leads</th>
                <th class="px-5 py-3.5">Status Akhir</th>
                <th class="px-5 py-3.5 text-center">Aksi Detail</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-slate-700 dark:text-slate-300">
              <tr v-if="isLoading">
                <td colspan="6" class="text-center py-8">
                  <AppIcon name="loader" class="w-6 h-6 text-amber-500 animate-spin mx-auto" />
                </td>
              </tr>
              <tr v-else-if="filteredBookings.length === 0">
                <td colspan="6" class="text-center py-8 text-slate-400 dark:text-slate-500 font-medium">
                  Tidak ada data booking/rencana untuk periode yang dipilih.
                </td>
              </tr>
              <tr v-for="(row, idx) in filteredBookings" :key="idx" class="hover:bg-amber-50/30 dark:hover:bg-slate-800/40 transition-all">
                <td class="px-5 py-3.5 text-slate-500 dark:text-slate-400">{{ idx + 1 }}</td>
                <td class="px-5 py-3.5 font-semibold text-slate-800 dark:text-slate-100">{{ row.nama }}</td>
                <td class="px-5 py-3.5 text-slate-600 dark:text-slate-300 whitespace-nowrap">{{ formatDate(row.tgl_rencana) }}</td>
                <td class="px-5 py-3.5">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300">
                    {{ row.source || 'Walk In' }}
                  </span>
                </td>
                <td class="px-5 py-3.5">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold uppercase tracking-wide" :class="getStatusBadgeClass(row.status)">
                    {{ row.status }}
                  </span>
                </td>
                <td class="px-5 py-3.5 text-center">
                  <button @click="showDetail(row)" class="px-3 py-1.5 bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 border border-slate-200 dark:border-slate-700 rounded-lg text-xs font-medium transition-all inline-flex items-center gap-1 cursor-pointer">
                    Detail <AppIcon name="eye" width="12" height="12" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="text-center py-12 border-2 border-dashed border-slate-200 dark:border-slate-800 rounded-xl text-slate-400 dark:text-slate-500 font-medium">
          Silakan pilih periode Bulan & Tahun lalu klik "Apply Filter" untuk melihat data laporan.
        </div>
      </div>

      <!-- TAB CONTENT 2: RINGKASAN PERFORMANCE -->
      <div v-else class="space-y-6">
        <h3 class="text-base font-semibold text-slate-800 dark:text-slate-100">Breakdown Performa Leads Berdasarkan Sumber</h3>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div class="bg-slate-50 dark:bg-slate-900/60 p-4 rounded-xl border border-slate-200 dark:border-slate-800 space-y-3">
            <h4 class="text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Sumber Leads Breakdown</h4>
            <div class="space-y-2">
              <div class="flex justify-between text-xs font-medium text-slate-700 dark:text-slate-300">
                <span>Walk In (Kunjungan Outlet)</span>
                <span>{{ getSourceCount('Walk In') }} Leads</span>
              </div>
              <div class="w-full bg-slate-200 dark:bg-slate-800 rounded-full h-2">
                <div class="bg-amber-500 h-2 rounded-full" :style="{ width: `${getSourcePct('Walk In')}%` }"></div>
              </div>

              <div class="flex justify-between text-xs font-medium text-slate-700 dark:text-slate-300 pt-1">
                <span>Media Sosial (FB / IG / WA)</span>
                <span>{{ getSourceCount('Media Sosial') }} Leads</span>
              </div>
              <div class="w-full bg-slate-200 dark:bg-slate-800 rounded-full h-2">
                <div class="bg-blue-500 h-2 rounded-full" :style="{ width: `${getSourcePct('Media Sosial')}%` }"></div>
              </div>

              <div class="flex justify-between text-xs font-medium text-slate-700 dark:text-slate-300 pt-1">
                <span>Referensi Pelanggan</span>
                <span>{{ getSourceCount('Referensi') }} Leads</span>
              </div>
              <div class="w-full bg-slate-200 dark:bg-slate-800 rounded-full h-2">
                <div class="bg-emerald-500 h-2 rounded-full" :style="{ width: `${getSourcePct('Referensi')}%` }"></div>
              </div>
            </div>
          </div>

          <div class="bg-slate-50 dark:bg-slate-900/60 p-4 rounded-xl border border-slate-200 dark:border-slate-800 space-y-3">
            <h4 class="text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">Status Konversi</h4>
            <div class="space-y-2 text-xs">
              <div class="flex justify-between text-slate-700 dark:text-slate-300"><span>Leads Terkumpul:</span> <strong class="font-semibold text-slate-800 dark:text-white">{{ filteredBookings.length }}</strong></div>
              <div class="flex justify-between text-slate-700 dark:text-slate-300"><span>Prospek Berminat:</span> <strong class="font-semibold text-blue-600 dark:text-sky-400">{{ getStatusCount('Prospect') }}</strong></div>
              <div class="flex justify-between text-slate-700 dark:text-slate-300"><span>Hot Prospect:</span> <strong class="font-semibold text-rose-600 dark:text-rose-400">{{ getStatusCount('Hot Prospect') }}</strong></div>
              <div class="flex justify-between text-slate-700 dark:text-slate-300"><span>SBG Deal (Pencairan):</span> <strong class="font-semibold text-emerald-600 dark:text-emerald-400">{{ getStatusCount('SBG') }}</strong></div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- DETAIL MODAL -->
<<<<<<< Updated upstream
    <div v-if="selectedItem" class="fixed inset-0 bg-slate-950/65 z-50 flex items-center justify-center p-4">
      <div class="bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 rounded-2xl max-w-md w-full p-6 shadow-2xl space-y-4">
        <div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
          <h3 class="font-semibold text-slate-800 dark:text-slate-100 text-base">Detail Laporan Booking</h3>
          <button @click="selectedItem = null" class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-1"><AppIcon name="close" class="w-4 h-4" /></button>
        </div>
        <div class="space-y-3 text-sm">
          <div class="flex justify-between py-1 border-b border-slate-100 dark:border-slate-800"><span class="text-slate-500 dark:text-slate-400 font-medium">Customer:</span> <span class="font-semibold text-slate-800 dark:text-slate-100">{{ selectedItem.nama }}</span></div>
          <div class="flex justify-between py-1 border-b border-slate-100 dark:border-slate-800"><span class="text-slate-500 dark:text-slate-400 font-medium">Status:</span> <span class="font-semibold" :class="getStatusBadgeClass(selectedItem.status)">{{ selectedItem.status }}</span></div>
          <div class="flex justify-between py-1 border-b border-slate-100 dark:border-slate-800"><span class="text-slate-500 dark:text-slate-400 font-medium">Sumber:</span> <span class="text-slate-700 dark:text-slate-300">{{ selectedItem.source || 'Walk In' }}</span></div>
          <div class="flex justify-between py-1 border-b border-slate-100 dark:border-slate-800"><span class="text-slate-500 dark:text-slate-400 font-medium">Tanggal:</span> <span class="text-slate-700 dark:text-slate-300">{{ formatDate(selectedItem.tgl_rencana) }}</span></div>
          <div class="py-1">
            <span class="text-slate-500 dark:text-slate-400 font-medium block mb-1">Catatan Keterangan:</span>
            <p class="p-3 bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl text-slate-700 dark:text-slate-300 text-xs leading-relaxed whitespace-pre-wrap">{{ selectedItem.keterangan || '-' }}</p>
          </div>
        </div>
        <div class="flex justify-end pt-2">
          <button @click="selectedItem = null" class="px-5 py-2 border border-slate-300 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 rounded-xl text-sm font-medium">Tutup</button>
=======
    <ClientOnly>
      <Teleport to="body">
        <div
          v-if="selectedItem"
          class="fixed inset-0 w-screen h-screen min-h-screen top-0 left-0 right-0 bottom-0 z-[9999] bg-slate-950/65 flex items-center justify-center p-4 !mt-0 overflow-y-auto"
          @click.self="closeDetailModal"
        >
          <div
            class="bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 rounded-2xl max-w-2xl w-full shadow-2xl flex flex-col max-h-[90vh] overflow-hidden my-auto"
            @click.stop
          >
            <div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
              <div>
                <h3 class="font-semibold text-slate-800 dark:text-slate-100 text-base">Detail Laporan Booking</h3>
                <span class="text-xs text-slate-400">ID Rencana: #{{ selectedItem.id_rencana || selectedItem.id_customer || '-' }}</span>
              </div>
              <button
                type="button"
                @click="closeDetailModal"
                class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-1.5 rounded-lg hover:bg-slate-100 dark:hover:bg-slate-800 transition-all cursor-pointer"
                title="Tutup (ESC)"
              >
                <AppIcon name="close" class="w-4 h-4" />
              </button>
            </div>

            <div class="p-6 overflow-y-auto space-y-5 text-xs sm:text-sm">
              <div class="grid grid-cols-2 sm:grid-cols-3 gap-4 border-b border-slate-100 dark:border-slate-800 pb-5">
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">Nama Customer</span>
                  <span class="font-semibold text-slate-800 dark:text-slate-100">{{ selectedItem.nama }}</span>
                </div>
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">No. Handphone</span>
                  <span class="font-medium text-slate-700 dark:text-slate-300">{{ selectedItem.hp || '-' }}</span>
                </div>
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">Status</span>
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-md text-xs font-semibold" :class="getStatusBadgeClass(selectedItem.status)">
                    {{ selectedItem.status }}
                  </span>
                </div>
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">Sumber Lead</span>
                  <span class="text-slate-700 dark:text-slate-300">{{ selectedItem.source || 'Walk In' }}</span>
                </div>
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">Tanggal Rencana</span>
                  <span class="text-slate-700 dark:text-slate-300">{{ formatDate(selectedItem.tgl_rencana) }}</span>
                </div>
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">Jam Rencana</span>
                  <span class="text-slate-700 dark:text-slate-300">{{ selectedItem.jam_rencana ? selectedItem.jam_rencana + ' WIB' : '-' }}</span>
                </div>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-3 gap-4 border-b border-slate-100 dark:border-slate-800 pb-5">
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">SOA</span>
                  <span class="font-medium text-slate-800 dark:text-slate-100">{{ parseSoaText(selectedItem.soa || selectedItem.SOA || selectedItem.id_sumbercust, dynamicSoaList) }}</span>
                </div>
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">Aktifitas</span>
                  <span class="font-medium text-slate-800 dark:text-slate-100">{{ parseAktifitasText(selectedItem.aktifitas, dynamicAktifitasList) }}</span>
                </div>
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">Jenis Aplikasi</span>
                  <span class="font-medium text-slate-800 dark:text-slate-100">{{ parseJenisAplikasiText(selectedItem.jenis_aplikasi || selectedItem.jenisAplikasi || selectedItem.jenis, dynamicJenisList) }}</span>
                </div>
                <div class="sm:col-span-2">
                  <span class="text-xs text-slate-400 block mb-0.5">Alamat</span>
                  <span class="text-slate-700 dark:text-slate-300">{{ selectedItem.alamat || '-' }}</span>
                </div>
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">RT / RW</span>
                  <span class="text-slate-700 dark:text-slate-300">{{ selectedItem.rt || '-' }} / {{ selectedItem.rw || '-' }}</span>
                </div>
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">Kelurahan</span>
                  <span class="text-slate-700 dark:text-slate-300">{{ selectedItem.kelurahan || '-' }}</span>
                </div>
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">Kecamatan</span>
                  <span class="text-slate-700 dark:text-slate-300">{{ selectedItem.kecamatan || '-' }}</span>
                </div>
                <div>
                  <span class="text-xs text-slate-400 block mb-0.5">Kota</span>
                  <span class="text-slate-700 dark:text-slate-300">{{ selectedItem.kota || '-' }}</span>
                </div>
              </div>

              <div class="space-y-4 border-b border-slate-100 dark:border-slate-800 pb-5">
                <div>
                  <span class="text-xs text-slate-400 block mb-1">Keterangan Barang Jaminan</span>
                  <div class="p-3 bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl text-slate-800 dark:text-slate-200 text-xs">
                    {{ selectedItem.keterangan_barang || '-' }}
                  </div>
                </div>

                <div>
                  <span class="text-xs text-slate-400 block mb-1">Catatan Keterangan Progres</span>
                  <div class="p-3 bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-xl text-slate-700 dark:text-slate-300 text-xs leading-relaxed whitespace-pre-wrap">
                    {{ selectedItem.keterangan || selectedItem.ket || '-' }}
                  </div>
                </div>
              </div>

              <div>
                <span class="text-xs text-slate-400 block mb-1.5">Foto Barang Jaminan</span>
                <div v-if="detailFotoUrl" class="inline-block">
                  <img
                    :src="detailFotoUrl"
                    alt="Foto Barang Jaminan"
                    @click="openLightbox"
                    class="max-h-56 rounded-xl border border-slate-200 dark:border-slate-700 object-contain cursor-pointer hover:opacity-90 transition-opacity bg-slate-50 dark:bg-slate-900 p-1"
                    title="Klik untuk memperbesar foto"
                  />
                  <span class="block text-[11px] text-slate-400 mt-1 cursor-pointer" @click="openLightbox">
                    Klik foto untuk melihat ukuran penuh
                  </span>
                </div>
                <div v-else class="text-xs text-slate-400 italic">
                  Tidak ada foto terlampir.
                </div>
              </div>
            </div>

            <div class="px-6 py-4 border-t border-slate-100 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/50 flex justify-end">
              <button
                type="button"
                @click="closeDetailModal"
                class="px-5 py-2 border border-slate-300 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 rounded-xl text-sm font-medium cursor-pointer"
              >
                Tutup
              </button>
            </div>
          </div>
        </div>
      </Teleport>
    </ClientOnly>

    <!-- LIGHTBOX PREVIEW FOTO FULLSCREEN -->
    <ClientOnly>
      <Teleport to="body">
        <div
          v-if="showLightbox && detailFotoUrl"
          class="fixed inset-0 w-screen h-screen top-0 left-0 right-0 bottom-0 z-[10000] bg-slate-950/90 flex items-center justify-center p-4 !mt-0"
          @click="closeLightbox"
        >
          <button
            type="button"
            @click="closeLightbox"
            class="absolute top-4 right-4 text-white/80 hover:text-white bg-slate-900/70 hover:bg-slate-800 p-2 rounded-full transition-all cursor-pointer"
            title="Tutup Preview (ESC)"
          >
            <AppIcon name="close" class="w-5 h-5" />
          </button>
          <img
            :src="detailFotoUrl"
            alt="Preview Foto Barang Fullscreen"
            class="max-w-full max-h-[90vh] rounded-xl shadow-2xl object-contain"
            @click.stop
          />
>>>>>>> Stashed changes
        </div>
      </Teleport>
    </ClientOnly>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { useApi } from '~/composables/useApi'
import { useAlert } from '~/composables/useAlert'
import { getRencanaDetails } from '~/utils/rencanaDetails'
import { parseSoaText, parseAktifitasText, parseJenisAplikasiText } from '~/utils/soa'
import { getFotoBarang } from '~/utils/imageStorage'

const tabs = ['Daftar Booking', 'Ringkasan Performance']
const activeTab = ref('Daftar Booking')
const isLoading = ref(false)
const selectedItem = ref<any>(null)
const detailFotoUrl = ref<string | null>(null)
const showLightbox = ref(false)

const dynamicSoaList = ref<any[]>([])
const dynamicAktifitasList = ref<any[]>([])
const dynamicJenisList = ref<any[]>([])

const months = [
  'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
  'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'
]
const currentYear = new Date().getFullYear()
const years = Array.from({ length: 5 }, (_, i) => currentYear - i)

const inputMonth = ref(new Date().getMonth() + 1)
const inputYear = ref(currentYear)
const inputStatus = ref('SBG')

const showTable = ref(true)
const allBookings = ref<any[]>([])
const filteredBookings = ref<any[]>([])

const summaryMetrics = reactive({
  totalBookings: 0,
  totalSbg: 0,
  conversionRate: 0,
  totalEstimatedUp: 0
})

const fetchDynamicSoaOptions = async () => {
  try {
    const { data } = await useApi<any>('/master/soa-options')
    if (data) {
      if (Array.isArray(data.soa) && data.soa.length > 0) {
        dynamicSoaList.value = data.soa.map((s: any) => ({
          id: s.id,
          code: s.code || s.kd_ref_cust,
          name: s.name || s.nm_ref_cust,
          application_source_id: s.application_source_id ?? null
        }))
      }
      if (Array.isArray(data.aktifitas) && data.aktifitas.length > 0) {
        dynamicAktifitasList.value = data.aktifitas.map((a: any) => ({
          id: a.id,
          code: a.kd_ref_cust || a.code,
          name: a.nm_ref_cust || a.name,
          application_source_id: a.application_source_id ?? null
        }))
      }
      if (Array.isArray(data.jenis_aplikasi) && data.jenis_aplikasi.length > 0) {
        dynamicJenisList.value = data.jenis_aplikasi.map((j: any) => ({
          id: j.id,
          code: j.code,
          name: j.name,
          application_source_id: j.application_source_id ?? null
        }))
      }
    }
  } catch (e) {
    console.error('Failed to load dynamic SOA options:', e)
  }
}

const handleKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    if (showLightbox.value) {
      closeLightbox()
    } else if (selectedItem.value) {
      closeDetailModal()
    }
  }
}

onMounted(async () => {
  await fetchDynamicSoaOptions()
  applyFilter()
  if (typeof window !== 'undefined') {
    window.addEventListener('keydown', handleKeydown)
  }
})

onUnmounted(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleKeydown)
  }
})

const applyFilter = async () => {
  showTable.value = true
  isLoading.value = true

  const { data } = await useApi('/inquiry/filter', {
    params: { start: 0, length: 300 }
  })
  isLoading.value = false

  const rawList = Array.isArray(data) ? data : (data?.data || [])

  if (rawList) {
    const list = rawList.map((row: any) => {
      const source = parseSoaText(row.id_sumbercust, dynamicSoaList.value)
      const details = getRencanaDetails(row)
      const rawAkt = details.aktifitas || row.aktivitas || '-'
      return {
        ...row,
        id_customer: row.id_customer || row.id_rencana,
        nama: row.nama || row.nm_customer || row.name || 'Customer',
        hp: row.hp || row.phone || row.no_hp || '-',
        status: row.nama_hslaktiv || row.status || 'Leads',
        source: source === '-' ? (row.nm_ref_cust || row.source || 'Walk In') : source,
        foto: row.url_img || row.foto || row.gambar || '',
        ...details,
        aktivitas: parseAktifitasText(rawAkt, dynamicAktifitasList.value),
        keterangan_aktivitas: row.ket_aktivitas || details.keterangan_aktivitas || '',
        keterangan: row.ket_aktivitas || details.keterangan_aktivitas || row.ket_rencana || row.keterangan || '-'
      }
    })
    allBookings.value = list
    filteredBookings.value = list.filter((row: any) => {
      if (!row.tgl_rencana) return false
      const d = new Date(row.tgl_rencana)
      const matchDate = (d.getMonth() + 1 === inputMonth.value && d.getFullYear() === inputYear.value)
      const matchStatus = inputStatus.value === 'all' || (row.status || '').toLowerCase() === inputStatus.value.toLowerCase()
      return matchDate && matchStatus
    })

    // Calculate Summary Metrics
    summaryMetrics.totalBookings = filteredBookings.value.length
    summaryMetrics.totalSbg = filteredBookings.value.filter(r => (r.status || '').toLowerCase().includes('sbg')).length
    summaryMetrics.conversionRate = summaryMetrics.totalBookings > 0 ? Math.round((summaryMetrics.totalSbg / summaryMetrics.totalBookings) * 100) : 0
    summaryMetrics.totalEstimatedUp = summaryMetrics.totalSbg * 5500000 // Estimated average UP
  } else {
    filteredBookings.value = []
    summaryMetrics.totalBookings = 0
    summaryMetrics.totalSbg = 0
    summaryMetrics.conversionRate = 0
    summaryMetrics.totalEstimatedUp = 0
  }
}

const showDetail = (item: any) => {
  selectedItem.value = item
  detailFotoUrl.value =
    item.foto ||
    item.url_img ||
    getFotoBarang(item.id_rencana) ||
    getFotoBarang(item.id_customer) ||
    null
}

const closeDetailModal = () => {
  selectedItem.value = null
  detailFotoUrl.value = null
}

const openLightbox = () => {
  if (detailFotoUrl.value) {
    showLightbox.value = true
  }
}

const closeLightbox = () => {
  showLightbox.value = false
}

const { showAlert } = useAlert()

const exportExcel = () => {
  if (!filteredBookings.value.length) {
    showAlert('Tidak ada data untuk diexport pada periode ini.', 'warning')
    return
  }

  const monthName = months[inputMonth.value - 1] || `Bulan_${inputMonth.value}`
  const fileName = `Laporan_Sales_${monthName}_${inputYear.value}.xls`

  let tableHtml = `
    <html xmlns:o="urn:schemas-microsoft-com:office:office" xmlns:x="urn:schemas-microsoft-com:office:excel" xmlns="http://www.w3.org/TR/REC-html40">
    <head>
      <meta charset="utf-8">
      <!--[if gte mso 9]>
      <xml>
        <x:ExcelWorkbook>
          <x:ExcelWorksheets>
            <x:ExcelWorksheet>
              <x:Name>Laporan Sales</x:Name>
              <x:WorksheetOptions><x:DisplayGridlines/></x:WorksheetOptions>
            </x:ExcelWorksheet>
          </x:ExcelWorksheets>
        </x:ExcelWorkbook>
      </xml>
      <![endif]-->
      <style>
        table { border-collapse: collapse; width: 100%; font-family: Arial, sans-serif; font-size: 12px; }
        th { background-color: #d97706; color: #ffffff; font-weight: bold; text-align: center; border: 1px solid #b45309; padding: 8px; }
        td { border: 1px solid #d1d5db; padding: 6px; }
        .text-center { text-align: center; }
        .title { font-size: 16px; font-weight: bold; margin-bottom: 5px; }
        .subtitle { font-size: 12px; color: #4b5563; margin-bottom: 15px; }
      </style>
    </head>
    <body>
      <div class="title">LAPORAN PERFORMANCE SALES - SELADA CRM</div>
      <div class="subtitle">Periode: ${monthName} ${inputYear.value} | Total Leads/Booking: ${filteredBookings.value.length}</div>
      <table>
        <thead>
          <tr>
            <th>No</th>
            <th>Nama Customer</th>
            <th>Tanggal Rencana / Booking</th>
            <th>Sumber Leads</th>
            <th>Status Akhir</th>
            <th>Keterangan</th>
          </tr>
        </thead>
        <tbody>
  `

  filteredBookings.value.forEach((row, idx) => {
    tableHtml += `
      <tr>
        <td class="text-center">${idx + 1}</td>
        <td>${row.nama || '-'}</td>
        <td class="text-center">${formatDate(row.tgl_rencana)}</td>
        <td>${row.source || 'Walk In'}</td>
        <td class="text-center"><b>${row.status || '-'}</b></td>
        <td>${row.keterangan || '-'}</td>
      </tr>
    `
  })

  tableHtml += `
        </tbody>
      </table>
    </body>
    </html>
  `

  const blob = new Blob([tableHtml], { type: 'application/vnd.ms-excel;charset=utf-8;' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = fileName
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}

const getSourceCount = (src: string) => {
  return filteredBookings.value.filter(b => (b.source || 'Walk In').toLowerCase() === src.toLowerCase()).length
}

const getSourcePct = (src: string) => {
  if (!filteredBookings.value.length) return 0
  return Math.round((getSourceCount(src) / filteredBookings.value.length) * 100)
}

const getStatusCount = (st: string) => {
  return filteredBookings.value.filter(b => (b.status || '').toLowerCase().includes(st.toLowerCase())).length
}

const getStatusBadgeClass = (status: string) => {
  switch (status) {
    case 'Leads': return 'bg-amber-100 text-amber-800 border border-amber-200'
    case 'Prospect': return 'bg-blue-100 text-blue-800 border border-blue-200'
    case 'Hot Prospect': return 'bg-rose-100 text-rose-800 border border-rose-200'
    case 'SBG': return 'bg-emerald-100 text-emerald-800 border border-emerald-200'
    case 'Batal': return 'bg-slate-100 text-slate-600 border border-slate-200'
    default: return 'bg-slate-100 text-slate-600'
  }
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return d.toLocaleDateString('id-ID', { day: '2-digit', month: '2-digit', year: 'numeric' })
}

const formatNum = (val: number) => {
  if (!val && val !== 0) return '0'
  return new Intl.NumberFormat('id-ID').format(val)
}
</script>
