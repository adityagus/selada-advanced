<template>
  <div class="space-y-6 pb-12 font-sans">
    <!-- Header Section -->
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold text-slate-900 dark:text-slate-100 tracking-tight">Inquiry & Rencana Aktivitas</h1>
        <p class="text-slate-500 dark:text-slate-400 text-sm">Kelola pipeline sales, update status prospek, dan catat janji temu customer.</p>
      </div>
      <div class="flex items-center gap-3">
        <button @click="openModal = true" class="inline-flex items-center gap-2 bg-amber-500 hover:bg-amber-600 active:scale-95 text-white font-medium px-5 py-2.5 rounded-xl text-sm transition-all shadow-xs cursor-pointer">
          <AppIcon name="plus" class="w-4 h-4" />
          Add Leads Baru
        </button>
      </div>
    </div>

    <!-- Summary Metrics Bar -->
    <div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
<<<<<<< Updated upstream
      <div @click="selectedStatus = 'Leads'; fetchInquiries()" class="bg-white dark:bg-[#111827] p-4 rounded-xl border border-slate-200/80 dark:border-slate-800 shadow-xs hover:border-amber-400 transition-all cursor-pointer" :class="{ 'ring-2 ring-amber-400 bg-amber-50/20 dark:bg-amber-500/10': selectedStatus === 'Leads' }">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">Leads</span>
        <div class="text-2xl font-bold text-amber-600 dark:text-amber-400 mt-1">{{ summaryCounts.leads }}</div>
      </div>
      <div @click="selectedStatus = 'Prospect'; fetchInquiries()" class="bg-white dark:bg-[#111827] p-4 rounded-xl border border-slate-200/80 dark:border-slate-800 shadow-xs hover:border-blue-400 transition-all cursor-pointer" :class="{ 'ring-2 ring-blue-400 bg-blue-50/20 dark:bg-sky-500/10': selectedStatus === 'Prospect' }">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">Prospect</span>
        <div class="text-2xl font-bold text-blue-600 dark:text-sky-400 mt-1">{{ summaryCounts.prospect }}</div>
      </div>
      <div @click="selectedStatus = 'Hot Prospect'; fetchInquiries()" class="bg-white dark:bg-[#111827] p-4 rounded-xl border border-slate-200/80 dark:border-slate-800 shadow-xs hover:border-rose-400 transition-all cursor-pointer" :class="{ 'ring-2 ring-rose-400 bg-rose-50/20 dark:bg-rose-500/10': selectedStatus === 'Hot Prospect' }">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">Hot Prospect</span>
        <div class="text-2xl font-bold text-rose-600 dark:text-rose-400 mt-1">{{ summaryCounts.hotProspect }}</div>
      </div>
      <div @click="selectedStatus = 'all'; fetchInquiries()" class="bg-white dark:bg-[#111827] p-4 rounded-xl border border-slate-200/80 dark:border-slate-800 shadow-xs hover:border-emerald-400 transition-all cursor-pointer" :class="{ 'ring-2 ring-emerald-400 bg-emerald-50/20 dark:bg-emerald-500/10': selectedStatus === 'all' }">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">Semua Active</span>
        <div class="text-2xl font-bold text-emerald-600 dark:text-emerald-400 mt-1">{{ summaryCounts.leads + summaryCounts.prospect + summaryCounts.hotProspect }}</div>
=======
      <div @click="selectedStatus = 'all'; resetAndFetchInquiries()" class="bg-white dark:bg-[#111827] p-4 rounded-xl border border-slate-200/80 dark:border-slate-800 shadow-xs hover:border-emerald-400 transition-all cursor-pointer" :class="{ 'ring-2 ring-emerald-400 bg-emerald-50/20 dark:bg-emerald-500/10': selectedStatus === 'all' }">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">Semua Active</span>
        <div class="text-2xl font-bold text-emerald-600 dark:text-emerald-400 mt-1">{{ summaryCounts.leads + summaryCounts.prospect + summaryCounts.hotProspect }}</div>
      </div>
      <div @click="selectedStatus = 'Leads'; resetAndFetchInquiries()" class="bg-white dark:bg-[#111827] p-4 rounded-xl border border-slate-200/80 dark:border-slate-800 shadow-xs hover:border-amber-400 transition-all cursor-pointer" :class="{ 'ring-2 ring-amber-400 bg-amber-50/20 dark:bg-amber-500/10': selectedStatus === 'Leads' }">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">Leads</span>
        <div class="text-2xl font-bold text-amber-600 dark:text-amber-400 mt-1">{{ summaryCounts.leads }}</div>
      </div>
      <div @click="selectedStatus = 'Prospect'; resetAndFetchInquiries()" class="bg-white dark:bg-[#111827] p-4 rounded-xl border border-slate-200/80 dark:border-slate-800 shadow-xs hover:border-blue-400 transition-all cursor-pointer" :class="{ 'ring-2 ring-blue-400 bg-blue-50/20 dark:bg-sky-500/10': selectedStatus === 'Prospect' }">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">Prospect</span>
        <div class="text-2xl font-bold text-blue-600 dark:text-sky-400 mt-1">{{ summaryCounts.prospect }}</div>
      </div>
      <div @click="selectedStatus = 'Hot Prospect'; resetAndFetchInquiries()" class="bg-white dark:bg-[#111827] p-4 rounded-xl border border-slate-200/80 dark:border-slate-800 shadow-xs hover:border-rose-400 transition-all cursor-pointer" :class="{ 'ring-2 ring-rose-400 bg-rose-50/20 dark:bg-rose-500/10': selectedStatus === 'Hot Prospect' }">
        <span class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">Hot Prospect</span>
        <div class="text-2xl font-bold text-rose-600 dark:text-rose-400 mt-1">{{ summaryCounts.hotProspect }}</div>
>>>>>>> Stashed changes
      </div>
    </div>

    <!-- Search & Filter Card -->
    <div class="bg-white dark:bg-[#111827] p-5 rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-xs flex flex-col md:flex-row gap-4 justify-between items-end transition-colors">
      <div class="flex-1 w-full md:w-auto">
        <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1.5">Cari Customer / Kontak</label>
        <div class="relative">
          <input
            v-model="searchQuery"
            @input="debounceFetch"
            type="text"
            placeholder="Ketik nama atau nomor handphone..."
            class="w-full pl-10 pr-4 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all"
          />
          <AppIcon name="search" class="w-4 h-4 text-slate-400 absolute left-3.5 top-3.5" />
        </div>
      </div>

      <div class="w-full md:w-56">
        <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1.5">Filter Status</label>
<<<<<<< Updated upstream
        <select v-model="selectedStatus" @change="fetchInquiries" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all">
=======
        <select v-model="selectedStatus" @change="resetAndFetchInquiries" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all">
>>>>>>> Stashed changes
          <option value="all">Semua Status Aktif</option>
          <option value="Leads">Leads</option>
          <option value="Prospect">Prospect</option>
          <option value="Hot Prospect">Hot Prospect</option>
        </select>
      </div>

      <div class="w-full md:w-48">
        <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1.5">Sumber Leads</label>
<<<<<<< Updated upstream
        <select v-model="selectedSource" @change="fetchInquiries" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all">
=======
        <select v-model="selectedSource" @change="resetAndFetchInquiries" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all">
>>>>>>> Stashed changes
          <option value="all">Semua Sumber</option>
          <option v-for="s in sourcesList" :key="s" :value="s">{{ s }}</option>
        </select>
      </div>
    </div>

    <!-- Data Table Card -->
    <div class="bg-white dark:bg-[#111827] rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-xs overflow-hidden transition-colors">
<<<<<<< Updated upstream
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse text-sm">
          <thead>
            <tr class="bg-slate-50/80 dark:bg-slate-900/80 border-b border-slate-200 dark:border-slate-800 text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
              <th class="px-5 py-3.5">Tanggal</th>
              <th class="px-5 py-3.5">Nama Customer</th>
              <th class="px-5 py-3.5 text-center">Sumber</th>
              <th class="px-5 py-3.5 text-center">Status</th>
              <th class="px-5 py-3.5">Aktivitas Terakhir</th>
              <th class="px-5 py-3.5">Keterangan Barang</th>
              <th class="px-5 py-3.5 text-center">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-slate-700 dark:text-slate-300">
            <tr v-if="isLoadingTable">
              <td colspan="7" class="text-center py-8">
                <AppIcon name="loader" class="w-6 h-6 text-amber-500 animate-spin mx-auto" />
              </td>
            </tr>
            <tr v-else-if="inquiries.length === 0">
              <td colspan="7" class="text-center py-8 text-slate-400 dark:text-slate-500 font-medium">
                Tidak ada data inquiry ditemukan.
              </td>
            </tr>
            <tr v-for="item in inquiries" :key="item.id_rencana" v-show="!isLoadingTable" class="hover:bg-amber-50/30 dark:hover:bg-slate-800/40 transition-all">
              <td class="px-5 py-3.5 whitespace-nowrap text-slate-500 dark:text-slate-400">{{ formatDate(item.tgl_rencana) }}</td>
              <td class="px-5 py-3.5 font-semibold text-slate-800 dark:text-slate-100">
                {{ item.nama }}
              </td>
              <td class="px-5 py-3.5">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300">
                  {{ item.source }}
                </span>
              </td>
              <td class="px-5 py-3.5 text-center">
                <span class="inline-flex items-center px-3 py-1 rounded-full text-xs font-semibold uppercase tracking-wider" :class="getStatusBadgeClass(item.status)">
                  {{ item.status }}
                </span>
              </td>
              <td class="px-5 py-3.5">
                <div class="flex flex-col gap-1 max-w-xs">
                  <p v-if="item.keterangan_aktivitas || item.ket_aktivitas" class="text-xs text-slate-600 dark:text-slate-300 line-clamp-2 leading-relaxed font-normal" :title="item.keterangan_aktivitas || item.ket_aktivitas">
                    {{ item.keterangan_aktivitas || item.ket_aktivitas }}
                  </p>
                  <span v-else-if="!item.aktivitas || item.aktivitas === '-'" class="text-xs text-slate-400 dark:text-slate-500">-</span>
                </div>
              </td>
              <td class="px-5 py-3.5">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold uppercase tracking-wide text-slate-700 dark:text-slate-200">
                  {{ item.keterangan_barang || '-' }}
                </span>
              </td>
              <td class="px-5 py-3.5 text-center">
                <div class="inline-flex items-center gap-1.5" >
                  <NuxtLink :to="`/input-sbg?id=${item.id_rencana || item.id_customer}`" class="p-1.5 text-emerald-600 dark:text-emerald-400 hover:bg-emerald-50 dark:hover:bg-emerald-500/15 rounded-lg border border-emerald-200 dark:border-emerald-500/30 transition-all" title="Submit SBG" v-if="item.id_hslaktiv == 3">
                    <AppIcon name="check-circle" class="w-4 h-4" />
                  </NuxtLink>
                  <NuxtLink :to="`/input-rencana?id=${item.id_rencana || item.id_customer}`" class="p-1.5 text-amber-600 dark:text-amber-400 hover:bg-amber-50 dark:hover:bg-amber-500/15 rounded-lg border border-amber-200 dark:border-amber-500/30 transition-all" title="Buka Halaman Progress & Form SBG" v-if="item.id_hslaktiv != 3">
                    <AppIcon name="edit" class="w-4 h-4" />
                  </NuxtLink>
                  <button @click="showDetail(item)" class="p-1.5 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 rounded-lg border border-slate-200 dark:border-slate-700 transition-all" title="Detail">
                    <AppIcon name="eye" class="w-4 h-4" />
                  </button>
                  <button @click="handleDelete(item.id_rencana)" class="p-1.5 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-500/15 rounded-lg border border-rose-200 dark:border-rose-500/30 transition-all" title="Hapus">
                    <AppIcon name="trash" class="w-4 h-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
=======
      <!-- Loading State -->
      <div v-if="isLoadingTable" class="py-12 px-4 text-center">
        <AppIcon name="loader" class="w-7 h-7 text-amber-500 animate-spin mx-auto mb-2" />
        <span class="text-xs font-medium text-slate-400">Memuat data inquiry...</span>
>>>>>>> Stashed changes
      </div>

      <!-- Empty State -->
      <div v-else-if="inquiries.length === 0" class="py-12 px-4 text-center text-slate-400 dark:text-slate-500 text-sm font-medium">
        Tidak ada data inquiry ditemukan.
      </div>

      <template v-else>
        <!-- Mobile & Tablet Card List (< lg) -->
        <div class="lg:hidden divide-y divide-slate-100 dark:divide-slate-800">
          <div
            v-for="(item, idx) in inquiries"
            :key="item.id_rencana || idx"
            class="p-4 space-y-3 hover:bg-amber-50/20 dark:hover:bg-slate-800/30 transition-colors"
          >
            <div class="flex items-start justify-between gap-2.5">
              <div class="min-w-0">
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="text-[11px] font-semibold text-slate-400 tabular-nums">#{{ (currentPage - 1) * pageSize + idx + 1 }}</span>
                  <span class="text-[11px] text-slate-500 dark:text-slate-400">{{ formatDate(item.tgl_rencana) }}</span>
                </div>
                <button
                  type="button"
                  @click="showDetail(item)"
                  class="mt-1 text-sm font-bold text-slate-800 dark:text-slate-100 hover:text-amber-600 dark:hover:text-amber-400 text-left cursor-pointer block truncate max-w-full"
                >
                  {{ item.nama }}
                </button>
              </div>
              <span
                class="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-semibold uppercase tracking-wider shrink-0 whitespace-nowrap"
                :class="getStatusBadgeClass(item.status)"
              >
                {{ item.status }}
              </span>
            </div>

            <div class="grid grid-cols-2 gap-x-3 gap-y-2 text-xs bg-slate-50 dark:bg-slate-900/50 rounded-xl p-3 border border-slate-100 dark:border-slate-800">
              <div class="min-w-0">
                <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Sumber</span>
                <span class="font-medium text-slate-700 dark:text-slate-200 truncate block">{{ item.source }}</span>
              </div>
              <div class="min-w-0">
                <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Keterangan Barang</span>
                <span class="font-semibold uppercase text-slate-700 dark:text-slate-200 truncate block">{{ item.keterangan_barang || '-' }}</span>
              </div>
              <div class="col-span-2 min-w-0">
                <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Aktivitas Terakhir</span>
                <span class="text-slate-600 dark:text-slate-300 line-clamp-2 leading-relaxed">
                  {{ item.keterangan_aktivitas || item.ket_aktivitas || '-' }}
                </span>
              </div>
            </div>

            <div class="flex items-center justify-end gap-1.5 pt-0.5">
              <NuxtLink
                v-if="item.id_hslaktiv == 3"
                :to="`/input-sbg?id=${item.id_rencana || item.id_customer}`"
                class="min-h-[38px] px-3 py-1.5 bg-emerald-50 hover:bg-emerald-100 dark:bg-emerald-500/15 dark:hover:bg-emerald-500/25 text-emerald-700 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-500/30 rounded-xl text-xs font-semibold transition-all inline-flex items-center gap-1.5 whitespace-nowrap"
              >
                <AppIcon name="check-circle" class="w-3.5 h-3.5" />
                <span>Submit SBG</span>
              </NuxtLink>
              <NuxtLink
                v-else
                :to="`/input-rencana?id=${item.id_rencana || item.id_customer}`"
                class="min-h-[38px] px-3 py-1.5 bg-amber-50 hover:bg-amber-100 dark:bg-amber-500/15 dark:hover:bg-amber-500/25 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-500/30 rounded-xl text-xs font-semibold transition-all inline-flex items-center gap-1.5 whitespace-nowrap"
              >
                <AppIcon name="edit" class="w-3.5 h-3.5" />
                <span>Progress</span>
              </NuxtLink>
              <button
                type="button"
                @click="showDetail(item)"
                class="min-h-[38px] px-3 py-1.5 bg-slate-50 hover:bg-slate-100 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 border border-slate-200 dark:border-slate-700 rounded-xl text-xs font-semibold transition-all inline-flex items-center gap-1.5 cursor-pointer whitespace-nowrap"
              >
                <AppIcon name="eye" class="w-3.5 h-3.5" />
                <span>Detail</span>
              </button>
              <button
                type="button"
                @click="handleDelete(item.id_rencana)"
                title="Hapus"
                aria-label="Hapus inquiry"
                class="min-h-[38px] min-w-[38px] p-2 bg-rose-50 hover:bg-rose-100 dark:bg-rose-500/15 dark:hover:bg-rose-500/25 text-rose-600 dark:text-rose-400 border border-rose-200 dark:border-rose-500/30 rounded-xl transition-all flex items-center justify-center cursor-pointer"
              >
                <AppIcon name="trash" class="w-4 h-4" />
              </button>
            </div>
          </div>
        </div>

        <!-- Desktop Table (lg+) -->
        <div class="hidden lg:block overflow-x-auto">
          <table class="w-full text-left border-collapse text-sm">
            <thead>
              <tr class="bg-slate-50/80 dark:bg-slate-900/80 border-b border-slate-200 dark:border-slate-800 text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider">
                <th class="px-5 py-3.5">Tanggal</th>
                <th class="px-5 py-3.5">Nama Customer</th>
                <th class="px-5 py-3.5 text-center">Sumber</th>
                <th class="px-5 py-3.5 text-center">Status</th>
                <th class="px-5 py-3.5">Aktivitas Terakhir</th>
                <th class="px-5 py-3.5">Keterangan Barang</th>
                <th class="px-5 py-3.5 text-center">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-800 text-slate-700 dark:text-slate-300">
              <tr v-for="item in inquiries" :key="item.id_rencana" class="hover:bg-amber-50/30 dark:hover:bg-slate-800/40 transition-all">
                <td class="px-5 py-3.5 whitespace-nowrap text-slate-500 dark:text-slate-400">{{ formatDate(item.tgl_rencana) }}</td>
                <td class="px-5 py-3.5 font-semibold text-slate-800 dark:text-slate-100">
                  {{ item.nama }}
                </td>
                <td class="px-5 py-3.5">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300">
                    {{ item.source }}
                  </span>
                </td>
                <td class="px-5 py-3.5 text-center">
                  <span class="inline-flex items-center px-3 py-1 rounded-full text-xs font-semibold uppercase tracking-wider" :class="getStatusBadgeClass(item.status)">
                    {{ item.status }}
                  </span>
                </td>
                <td class="px-5 py-3.5">
                  <div class="flex flex-col gap-1 max-w-xs">
                    <p v-if="item.keterangan_aktivitas || item.ket_aktivitas" class="text-xs text-slate-600 dark:text-slate-300 line-clamp-2 leading-relaxed font-normal" :title="item.keterangan_aktivitas || item.ket_aktivitas">
                      {{ item.keterangan_aktivitas || item.ket_aktivitas }}
                    </p>
                    <span v-else-if="!item.aktivitas || item.aktivitas === '-'" class="text-xs text-slate-400 dark:text-slate-500">-</span>
                  </div>
                </td>
                <td class="px-5 py-3.5">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold uppercase tracking-wide text-slate-700 dark:text-slate-200">
                    {{ item.keterangan_barang || '-' }}
                  </span>
                </td>
                <td class="px-5 py-3.5 text-center">
                  <div class="inline-flex items-center gap-1.5" >
                    <NuxtLink :to="`/input-sbg?id=${item.id_rencana || item.id_customer}`" class="p-1.5 text-emerald-600 dark:text-emerald-400 hover:bg-emerald-50 dark:hover:bg-emerald-500/15 rounded-lg border border-emerald-200 dark:border-emerald-500/30 transition-all" title="Submit SBG" v-if="item.id_hslaktiv == 3">
                      <AppIcon name="check-circle" class="w-4 h-4" />
                    </NuxtLink>
                    <NuxtLink :to="`/input-rencana?id=${item.id_rencana || item.id_customer}`" class="p-1.5 text-amber-600 dark:text-amber-400 hover:bg-amber-50 dark:hover:bg-amber-500/15 rounded-lg border border-amber-200 dark:border-amber-500/30 transition-all" title="Buka Halaman Progress & Form SBG" v-if="item.id_hslaktiv != 3">
                      <AppIcon name="edit" class="w-4 h-4" />
                    </NuxtLink>
                    <button @click="showDetail(item)" class="p-1.5 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 rounded-lg border border-slate-200 dark:border-slate-700 transition-all" title="Detail">
                      <AppIcon name="eye" class="w-4 h-4" />
                    </button>
                    <button @click="handleDelete(item.id_rencana)" class="p-1.5 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-500/15 rounded-lg border border-rose-200 dark:border-rose-500/30 transition-all" title="Hapus">
                      <AppIcon name="trash" class="w-4 h-4" />
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
      <TablePagination
        v-if="!isLoadingTable"
        :current-page="currentPage"
        :page-size="pageSize"
        :total-items="totalInquiries"
        item-label="inquiry"
        @update:current-page="onPageChange"
        @update:page-size="onPageSizeChange"
      />
    </div>

    <!-- MODAL: BUAT RENCANA LEADS BARU -->
    <ClientOnly>
      <Teleport to="body">
        <div v-if="openModal" class="fixed inset-0 w-screen h-screen min-h-screen top-0 left-0 right-0 bottom-0 z-[9999] bg-slate-950/65 flex items-center justify-center p-4 !mt-0 overflow-y-auto">
          <div class="bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 rounded-2xl max-w-lg w-full p-6 shadow-2xl space-y-4 max-h-[90vh] overflow-y-auto my-auto">
            <div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
              <h3 class="font-semibold text-slate-800 dark:text-slate-100 text-base">Buat Rencana Leads Baru</h3>
              <button @click="closeFormModal" class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-1 cursor-pointer"><AppIcon name="close" class="w-4 h-4" /></button>
            </div>

            <form @submit.prevent="handleSubmitRencana" class="space-y-4">
              <div>
                <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1.5">Tipe Customer</label>
                <div class="grid grid-cols-2 gap-3">
                  <label class="flex items-center gap-2 p-3 border rounded-xl cursor-pointer transition-all" :class="form.cust === 'Baru' ? 'border-amber-500 bg-amber-50/50 dark:bg-amber-500/10 text-amber-900 dark:text-amber-300 font-semibold' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'">
                    <input type="radio" v-model="form.cust" value="Baru" class="text-amber-500 focus:ring-amber-400" />
                    <span class="text-xs">Customer Baru</span>
                  </label>
                  <label class="flex items-center gap-2 p-3 border rounded-xl cursor-pointer transition-all" :class="form.cust === 'Lama' ? 'border-amber-500 bg-amber-50/50 dark:bg-amber-500/10 text-amber-900 dark:text-amber-300 font-semibold' : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'">
                    <input type="radio" v-model="form.cust" value="Lama" class="text-amber-500 focus:ring-amber-400" />
                    <span class="text-xs">Pelanggan Lama</span>
                  </label>
                </div>
              </div>

              <template v-if="form.cust === 'Baru'">
                <div>
                  <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">Nama Lengkap</label>
                  <input v-model="form.nm" type="text" placeholder="Masukkan nama lengkap customer" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100" required />
                </div>
                <div>
                  <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">No. Handphone / WA</label>
                  <input v-model="form.hp" type="text" placeholder="08xxxxxxxxxx" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100" required />
                </div>
              </template>

              <template v-else>
                <div>
                  <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">Pilih Customer Existing</label>
                  <select v-model="form.custlama" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100" required>
                    <option value="">- Pilih Customer -</option>
                    <option v-for="c in existingCustomers" :key="c.id_customer" :value="c.id_customer">
                      {{ c.nama }} ({{ c.hp }})
                    </option>
                  </select>
                </div>
              </template>
              <div class="space-y-4 pt-1">
                <div>
                  <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                    SOA <span class="text-rose-500">*</span>
                  </label>
                  <select v-model="form.soa" @change="onSoaChange" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm font-medium text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all" required>
                    <option value="">- Pilih SOA -</option>
                    <option v-for="soaOpt in soaList" :key="soaOpt.id || soaOpt.code || soaOpt.name" :value="String(soaOpt.id || soaOpt.code || soaOpt.name)">
                      {{ soaOpt.name || soaOpt.nm_ref_cust || soaOpt.code }}
                    </option>
                  </select>
                </div>

                <div>
                  <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                    Aktifitas <span class="text-rose-500">*</span>
                  </label>
                  <select v-model="form.aktifitas" :disabled="!form.soa" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm font-medium text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all disabled:bg-slate-100 dark:disabled:bg-slate-800/50 disabled:cursor-not-allowed" required>
                    <option value="">- Pilih Aktifitas -</option>
                    <option v-for="aktOpt in availableAktifitasOptions" :key="aktOpt.id || aktOpt.code || aktOpt.name" :value="String(aktOpt.id || aktOpt.code || aktOpt.name)">
                      {{ aktOpt.name || aktOpt.nm_ref_cust || aktOpt.code }}
                    </option>
                  </select>
                </div>

                <div>
                  <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                    Jenis Aplikasi <span class="text-rose-500">*</span>
                  </label>
                  <select v-model="form.jenisAplikasi" :disabled="!form.soa" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm font-medium text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all disabled:bg-slate-100 dark:disabled:bg-slate-800/50 disabled:cursor-not-allowed" required>
                    <option value="">- Pilih Jenis Aplikasi -</option>
                    <option v-for="jenisOpt in availableJenisAplikasiOptions" :key="jenisOpt.id || jenisOpt.code || jenisOpt.name" :value="String(jenisOpt.id || jenisOpt.code || jenisOpt.name)">
                      {{ jenisOpt.name || jenisOpt.code }}
                    </option>
                  </select>
                </div>
              </div>

              <div v-if="modalError" class="p-3 bg-rose-50 dark:bg-rose-500/15 border border-rose-200 dark:border-rose-500/30 rounded-xl text-xs text-rose-600 dark:text-rose-300">
                {{ modalError }}
              </div>

              <div class="flex justify-end gap-3 pt-2">
                <button type="button" @click="closeFormModal" class="px-4 py-2 border border-slate-300 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 rounded-xl text-sm font-medium cursor-pointer">Batal</button>
                <button type="submit" class="px-5 py-2 bg-amber-500 hover:bg-amber-600 text-white rounded-xl text-sm font-medium shadow-sm cursor-pointer" :disabled="isSubmitting">
                  <span v-if="isSubmitting">Menyimpan...</span>
                  <span v-else>Simpan Rencana</span>
                </button>
              </div>
            </form>
          </div>
        </div>
      </Teleport>
    </ClientOnly>

    <!-- MODAL: DETAIL INQUIRY -->
    <ClientOnly>
      <Teleport to="body">
        <div
          v-if="selectedItem"
          class="fixed inset-0 w-screen h-screen min-h-screen top-0 left-0 right-0 bottom-0 z-[9999] bg-slate-950/65 flex items-center justify-center p-4 !mt-0 overflow-y-auto"
          @click.self="closeDetailModal"
        >
          <div
            class="bg-white dark:bg-[#111827] rounded-2xl max-w-2xl w-full shadow-2xl border border-slate-200 dark:border-slate-800 flex flex-col max-h-[90vh] overflow-hidden my-auto"
            @click.stop
          >
            <div class="px-6 py-4 border-b border-slate-100 dark:border-slate-800 flex items-center justify-between">
              <div>
                <h3 class="font-semibold text-slate-800 dark:text-slate-100 text-base">Detail Aktivitas</h3>
                <span class="text-xs text-slate-400">ID Rencana: #{{ selectedItem.id_rencana || selectedItem.id_customer }}</span>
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
                  <span class="font-medium text-slate-800 dark:text-slate-100">{{ parseAktifitasText(selectedItem.aktifitas || selectedItem.aktivitas, dynamicAktifitasList) }}</span>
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

            <div class="px-6 py-3.5 border-t border-slate-100 dark:border-slate-800 bg-slate-50/50 dark:bg-slate-900/60 flex justify-end">
              <button
                type="button"
                @click="closeDetailModal"
                class="px-5 py-2 border border-slate-300 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 rounded-xl text-xs font-semibold transition-all cursor-pointer"
              >
                Tutup
              </button>
            </div>
          </div>
        </div>
      </Teleport>
    </ClientOnly>

    <!-- FULLSCREEN IMAGE PREVIEW -->
    <ClientOnly>
      <Teleport to="body">
        <div
          v-if="showLightbox && detailFotoUrl"
          class="fixed inset-0 w-screen h-screen min-h-screen top-0 left-0 right-0 bottom-0 z-[10000] bg-slate-950/85 backdrop-blur-xs flex flex-col justify-between p-4 sm:p-6 select-none"
          @click.self="closeLightbox"
        >
          <div class="flex items-center justify-between text-white max-w-4xl mx-auto w-full">
            <span class="text-sm font-medium text-slate-200 truncate">
              Foto Barang: {{ selectedItem?.nama }}
            </span>
            <button
              type="button"
              @click="closeLightbox"
              class="p-1.5 text-slate-300 hover:text-white rounded-lg hover:bg-white/10 transition-all cursor-pointer"
              title="Tutup (ESC)"
            >
              <AppIcon name="close" class="w-5 h-5" />
            </button>
          </div>

          <div class="flex-1 flex items-center justify-center p-2" @click="closeLightbox">
            <img
              :src="detailFotoUrl"
              alt="Foto Barang Jaminan"
              class="max-w-[90vw] max-h-[82vh] object-contain rounded-xl shadow-2xl"
              @click.stop
            />
          </div>

          <div class="text-center text-xs text-slate-400">
            Klik di luar gambar atau tekan ESC untuk menutup
          </div>
        </div>
      </Teleport>
    </ClientOnly>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { useApi } from '~/composables/useApi'
import { useAlert } from '~/composables/useAlert'
import { useConfirm } from '~/composables/useConfirm'
import { getRencanaDetails } from '~/utils/rencanaDetails'
import { getAktifitasOptions, getJenisAplikasiOptions, parseSoaText, parseAktifitasText, parseJenisAplikasiText } from '~/utils/soa'
import { getFotoBarang } from '~/utils/imageStorage'

const inquiries = ref<any[]>([])
const searchQuery = ref('')
const selectedStatus = ref('all')
const selectedSource = ref('all')
const currentPage = ref(1)
const pageSize = ref(10)
const totalInquiries = ref(0)
const isLoadingTable = ref(false)
const openModal = ref(false)
const isSubmitting = ref(false)
const modalError = ref('')
const existingCustomers = ref<any[]>([])
const selectedItem = ref<any>(null)

// Detail Modal & Photo State
const detailFotoUrl = ref<string | null>(null)
const showLightbox = ref(false)

const summaryCounts = reactive({
  leads: 0,
  prospect: 0,
  hotProspect: 0,
  sbg: 0
})

const form = reactive({
  cust: 'Baru',
  custlama: '',
  nm: '',
  hp: '',
  sumbercust: '',
  hslaktiv: 1,
  katcust: '1',
  ket: '',
  aktiv: 1,
  soa: '',
  aktifitas: '',
  jenisAplikasi: ''
})

const dynamicSoaList = ref<any[]>([])
const dynamicAktifitasList = ref<any[]>([])
const dynamicJenisList = ref<any[]>([])

const soaList = computed(() => dynamicSoaList.value)
const availableAktifitasOptions = computed(() => getAktifitasOptions(form.soa, dynamicAktifitasList.value, dynamicSoaList.value))
const availableJenisAplikasiOptions = computed(() => getJenisAplikasiOptions(form.soa, dynamicJenisList.value, dynamicSoaList.value))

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
        sourcesList.value = dynamicSoaList.value.map((s: any) => s.name)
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

const onSoaChange = () => {
  form.aktifitas = ''
  form.jenisAplikasi = ''
}

<<<<<<< Updated upstream
const sourcesList = ref<string[]>(DEFAULT_SOA_ITEMS.map((s) => s.name))
=======
const sourcesList = ref<string[]>([])
>>>>>>> Stashed changes

onMounted(async () => {
  await fetchDynamicSoaOptions()
  fetchSummaryCounts()
  fetchInquiries()
  fetchExistingCustomers()
  if (typeof window !== 'undefined') {
    window.addEventListener('keydown', handleKeydown)
  }
})

onUnmounted(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleKeydown)
  }
})

const fetchSummaryCounts = async () => {
  try {
    const { data } = await useApi('/inquiry/counts')
    if (data) {
      summaryCounts.leads = data.leads || 0
      summaryCounts.prospect = data.prospect || 0
      summaryCounts.hotProspect = data.hotprospect || 0
      summaryCounts.sbg = data.sbg || 0
    }
  } catch (e) {
    console.error('Failed to fetch inquiry counts:', e)
  }
}

<<<<<<< Updated upstream
=======
const getSelectedSourceKeys = (): string => {
  if (selectedSource.value === 'all') return ''
  const matched = dynamicSoaList.value.find(
    (s: any) =>
      String(s.name || '').toLowerCase() === selectedSource.value.toLowerCase() ||
      String(s.code || '').toLowerCase() === selectedSource.value.toLowerCase() ||
      String(s.id || '').toLowerCase() === selectedSource.value.toLowerCase()
  )
  if (!matched) return selectedSource.value
  return [matched.id, matched.code, matched.name]
    .map(v => (v === undefined || v === null ? '' : String(v).trim()))
    .filter(Boolean)
    .join(',')
}

>>>>>>> Stashed changes
const fetchInquiries = async () => {
  isLoadingTable.value = true
  const statusParam = selectedStatus.value === 'all' ? '' : selectedStatus.value
  const sourceKeys = getSelectedSourceKeys()

  try {
    const { data, error, unauthorized } = await useApi('/inquiry/filter', {
      params: {
        status: statusParam,
        status_filter: statusParam,
        search: searchQuery.value || '',
        exclude_sbg: selectedStatus.value !== 'SBG' ? 'true' : 'false',
        ...(sourceKeys ? { source_keys: sourceKeys } : {}),
        start: (currentPage.value - 1) * pageSize.value,
        length: pageSize.value
      }
    })

    // Session expired: useApi already redirects to /login, so keep the current list as-is
    if (unauthorized) return
    if (error) {
      console.error('Failed to fetch inquiries:', error)
      return
    }

    const rawList = Array.isArray(data) ? data : (data?.data || [])
    const serverTotal = Number(data?.recordsTotal ?? rawList.length)
    totalInquiries.value = Number.isNaN(serverTotal) ? rawList.length : serverTotal

    if (rawList && rawList.length >= 0) {
      let list = rawList.map((i: any) => {
        const source = parseSoaText(i.id_sumbercust, dynamicSoaList.value)
        const statusName = i.nama_hslaktiv || (Number(i.id_hslaktiv) === 1 ? 'Leads' : Number(i.id_hslaktiv) === 2 ? 'Prospect' : Number(i.id_hslaktiv) === 3 ? 'Hot Prospect' : Number(i.id_hslaktiv) === 7 ? 'SBG' : 'Leads')
        const details = getRencanaDetails(i)
        const rawAkt = details.aktifitas || i.aktivitas || '-'
        return {
          ...i,
          id_customer: i.id_customer || i.id_rencana,
          nama: i.nama || i.nm_customer || i.name || 'Customer',
          hp: i.hp || i.phone || i.no_hp || '-',
          status: statusName,
          source: source === '-' ? 'Walk In' : source,
          foto: i.url_img || i.foto || i.gambar || '',
          ...details,
          aktivitas: parseAktifitasText(rawAkt, dynamicAktifitasList.value),
          keterangan_aktivitas: i.ket_aktivitas || details.keterangan_aktivitas || '',
          keterangan: i.ket_aktivitas || details.keterangan_aktivitas || '-',
        }
      })

      inquiries.value = list

      // Recalculate summary metrics if summaryCounts are 0
      if (summaryCounts.leads === 0 && summaryCounts.prospect === 0 && summaryCounts.hotProspect === 0) {
        summaryCounts.leads = rawList.filter((i: any) => Number(i.id_hslaktiv) === 1 || (i.nama_hslaktiv || '').toLowerCase().includes('lead')).length
        summaryCounts.prospect = rawList.filter((i: any) => Number(i.id_hslaktiv) === 2 || (i.nama_hslaktiv || '').toLowerCase() === 'prospect').length
        summaryCounts.hotProspect = rawList.filter((i: any) => Number(i.id_hslaktiv) === 3 || (i.nama_hslaktiv || '').toLowerCase().includes('hot')).length
        summaryCounts.sbg = rawList.filter((i: any) => Number(i.id_hslaktiv) === 7 || (i.nama_hslaktiv || '').toLowerCase().includes('sbg')).length
      }
    } else {
      inquiries.value = []
      totalInquiries.value = 0
    }
  } catch (err) {
    console.error('Failed to fetch inquiries:', err)
  } finally {
    isLoadingTable.value = false
  }
}

const resetAndFetchInquiries = () => {
  currentPage.value = 1
  fetchInquiries()
}

const onPageChange = (page: number) => {
  currentPage.value = page
  fetchInquiries()
}

const onPageSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1
  fetchInquiries()
}

const fetchExistingCustomers = async () => {
  const { data } = await useApi('/customer/select')
  if (data && Array.isArray(data) && data.length > 0) {
    existingCustomers.value = data.map((c: any) => ({
      id_customer: c.id,
      nama: c.text,
      hp: ''
    }))
  } else {
    const { data: inqData } = await useApi('/inquiry/filter', {
      params: { start: 0, length: 100 }
    })
    if (inqData && inqData.data) {
      const map = new Map()
      for (const item of inqData.data) {
        map.set(item.nama, { id_customer: item.id_customer || item.id_rencana, nama: item.nama, hp: item.id_sumbercust || 'Walk In' })
      }
      existingCustomers.value = Array.from(map.values())
    }
  }
}

let debounceTimer: any = null
const debounceFetch = () => {
  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    currentPage.value = 1
    fetchInquiries()
  }, 400)
}

const handleSubmitRencana = async () => {
  isSubmitting.value = true
  modalError.value = ''

  if (!form.soa || !form.aktifitas || !form.jenisAplikasi) {
    modalError.value = 'Silakan lengkapi pilihan SOA, Aktifitas, dan Jenis Aplikasi terlebih dahulu.'
    isSubmitting.value = false
    return
  }

  if (form.cust === 'Lama' && form.custlama) {
    const custId = Number(form.custlama)
    const existingCount = inquiries.value.filter(
      (i: any) => Number(i.id_customer) === custId
    ).length
    if (existingCount >= 2) {
      modalError.value = 'Batas maksimal rencana / leads per customer hanya boleh 2. Customer ini sudah memiliki 2 rencana.'
      isSubmitting.value = false
      return
    }
  }

  const payload: any = {
    cust: form.cust,
    sumbercust: form.soa,
    hslaktiv: 1,
    katcust: '1',
    ket: form.ket,
    aktiv: form.aktiv,
    soa: form.soa,
    aktifitas: form.aktifitas,
    jenis_aplikasi: form.jenisAplikasi
  }

  if (form.cust === 'Lama') {
    payload.custlama = Number(form.custlama)
  } else {
    payload.nm = form.nm
    payload.hp = form.hp
  }

  const { data, error } = await useApi('/rencana/input', {
    method: 'POST',
    body: payload
  })

  isSubmitting.value = false

  if (error) {
    modalError.value = typeof error === 'string' ? error : (error.message || 'Gagal menyimpan rencana')
    showAlert(modalError.value, 'error')
    return
  }

  showAlert('Rencana Leads baru berhasil disimpan.', 'success')
  fetchSummaryCounts()
  fetchInquiries()
  closeFormModal()
}

const { showAlert } = useAlert()
const { showConfirm } = useConfirm()

const handleDelete = async (id: number) => {
  const confirmed = await showConfirm({
    title: 'Hapus Rencana Aktivitas',
    message: 'Apakah Anda yakin ingin menghapus rencana aktivitas ini? Data yang dihapus tidak dapat dikembalikan.',
    confirmText: 'Ya, Hapus',
    cancelText: 'Batal',
    variant: 'danger'
  })
  if (!confirmed) return

  const { error } = await useApi(`/rencana/${id}`, { method: 'DELETE' })
  if (!error) {
    showAlert('Rencana aktivitas berhasil dihapus.', 'success')
    fetchSummaryCounts()
    fetchInquiries()
  } else {
    showAlert('Gagal menghapus rencana aktivitas.', 'error')
  }
}

const showDetail = (item: any) => {
  selectedItem.value = item

  // Load photo from database (tb_img url_img), item object, or client storage
  const photo =
    item.url_img ||
    item.foto ||
    item.gambar ||
    getFotoBarang(item.id_rencana) ||
    getFotoBarang(item.id_customer) ||
    null

  detailFotoUrl.value = photo
}

const closeDetailModal = () => {
  selectedItem.value = null
  showLightbox.value = false
}

const openLightbox = () => {
  showLightbox.value = true
}

const closeLightbox = () => {
  showLightbox.value = false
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

const closeFormModal = () => {
  openModal.value = false
  modalError.value = ''
  form.cust = 'Baru'
  form.custlama = ''
  form.nm = ''
  form.hp = ''
  form.ket = ''
  form.soa = ''
  form.aktifitas = ''
  form.jenisAplikasi = ''
}

const getStatusBadgeClass = (status: string) => {
  switch (status) {
    case 'Leads': return 'bg-amber-100 text-amber-800 border border-amber-200'
    case 'Prospect': return 'bg-blue-100 text-blue-800 border border-blue-200'
    case 'Hot Prospect': return 'bg-rose-100 text-rose-800 border border-rose-200'
    case 'SBG': return 'bg-emerald-100 text-emerald-800 border border-emerald-200'
    case 'Batal': return 'bg-slate-100 text-slate-600 border border-slate-200'
    default: return 'bg-slate-100 text-slate-600 border border-slate-200'
  }
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  return d.toLocaleDateString('id-ID', { day: '2-digit', month: '2-digit', year: 'numeric' })
}

const formatFullDate = (dateStr: string) => {
  if (!dateStr) return '-'
  const d = new Date(dateStr)
  if (isNaN(d.getTime())) return dateStr
  return d.toLocaleDateString('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric'
  })
}
</script>
