<template>
  <div class="space-y-6 pb-12 font-sans">
    <!-- Header -->
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-slate-800 dark:text-white tracking-tight">Data Customer</h1>
        <p class="text-slate-500 dark:text-slate-400 text-sm">Direktori nasabah dan riwayat inquiry dari database.</p>
      </div>
      <div class="flex items-center gap-3">
        <button
          @click="fetchCustomers"
          class="px-3.5 py-2 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 hover:bg-slate-50 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 rounded-xl text-xs font-semibold shadow-xs transition-all flex items-center gap-1.5 cursor-pointer"
        >
          <AppIcon name="refresh" class="w-4 h-4 text-amber-500" :class="{ 'animate-spin': isLoading }" />
          Refresh Data
        </button>
      </div>
    </div>

    <!-- Metric Summary Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
      <div class="bg-white dark:bg-slate-800 p-5 rounded-2xl border border-slate-200/80 dark:border-slate-700/80 shadow-xs flex items-center justify-between">
        <div>
          <span class="text-xs font-semibold uppercase tracking-wider text-slate-400">Total Customer</span>
          <div class="text-2xl font-extrabold text-slate-800 dark:text-white mt-1">{{ totalCustomersCount }}</div>
        </div>
        <div class="p-3 bg-amber-50 dark:bg-amber-950/40 text-amber-600 dark:text-amber-400 rounded-xl">
          <AppIcon name="users" class="w-6 h-6" />
        </div>
      </div>

      <div class="bg-white dark:bg-slate-800 p-5 rounded-2xl border border-slate-200/80 dark:border-slate-700/80 shadow-xs flex items-center justify-between">
        <div>
          <span class="text-xs font-semibold uppercase tracking-wider text-slate-400">SOA Terbanyak</span>
          <div class="text-xl font-bold text-amber-600 dark:text-amber-400 mt-1 truncate max-w-[180px]">{{ topSource }}</div>
        </div>
        <div class="p-3 bg-amber-50 dark:bg-amber-950/40 text-amber-600 dark:text-amber-400 rounded-xl">
          <AppIcon name="trending-up" class="w-6 h-6" />
        </div>
      </div>
    </div>

    <!-- Search Box Card -->
    <div class="bg-white dark:bg-slate-800 p-4 sm:p-5 rounded-2xl border border-slate-200/80 dark:border-slate-700/80 shadow-xs">
      <label for="customer-search-input" class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1.5">Cari Data Customer</label>
      <div class="relative w-full md:max-w-md">
        <input
          id="customer-search-input"
          v-model="searchQuery"
          @input="debounceFetch"
          type="text"
          placeholder="Ketik nama, nomor handphone, atau kota..."
          class="w-full pl-10 pr-9 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-900/50 transition-all"
        />
        <AppIcon name="search" class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none" />
        <button
          v-if="searchQuery"
          type="button"
          @click="searchQuery = ''; currentPage = 1; fetchCustomers()"
          aria-label="Hapus pencarian"
          class="absolute right-2 top-1/2 -translate-y-1/2 p-1 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
        >
          <AppIcon name="close" class="w-3.5 h-3.5" />
        </button>
      </div>
    </div>

    <!-- Customer List / Table -->
    <div class="bg-white dark:bg-slate-800 rounded-2xl border border-slate-200/80 dark:border-slate-700/80 shadow-xs overflow-hidden">
      <!-- Loading State -->
      <div v-if="isLoading" class="py-12 px-4 text-center">
        <AppIcon name="loader" class="w-7 h-7 text-amber-500 animate-spin mx-auto mb-2" />
        <span class="text-xs font-medium text-slate-400">Memuat data Customer dari database...</span>
      </div>

      <!-- Empty State -->
      <div v-else-if="customers.length === 0" class="py-12 px-4 text-center text-slate-400 text-sm font-medium">
        Tidak ada data customer ditemukan.
      </div>

      <template v-else>
        <!-- Mobile & Tablet Card List (< lg) -->
        <div class="lg:hidden divide-y divide-slate-100 dark:divide-slate-700/60">
          <div
            v-for="(c, idx) in sortedCustomers"
            :key="c.id_customer || idx"
            class="p-4 space-y-3 hover:bg-amber-50/20 dark:hover:bg-amber-950/10 transition-colors"
          >
            <div class="flex items-start justify-between gap-2.5">
              <div class="min-w-0">
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="text-[11px] font-semibold text-slate-400 tabular-nums">#{{ (currentPage - 1) * pageSize + idx + 1 }}</span>
                </div>
                <button
                  type="button"
                  @click="openHistoryModal(c)"
                  class="mt-1 text-sm font-bold text-slate-800 dark:text-slate-100 hover:text-amber-600 dark:hover:text-amber-400 text-left underline underline-offset-2 decoration-amber-300 cursor-pointer block truncate max-w-full"
                >
                  {{ c.nama }}
                </button>
              </div>
            </div>

            <div class="grid grid-cols-2 gap-x-3 gap-y-2 text-xs bg-slate-50 dark:bg-slate-900/50 rounded-xl p-3 border border-slate-100 dark:border-slate-700/60">
              <div class="min-w-0">
                <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">No. HP</span>
                <span class="font-mono font-medium text-slate-700 dark:text-slate-200 truncate block">{{ c.hp || '-' }}</span>
              </div>
              <div v-if="isSecurity" class="min-w-0">
                <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Status Customer</span>
                <span class="font-semibold text-slate-700 dark:text-slate-200 truncate block">{{ c.status_customer || '-' }}</span>
              </div>
              <div v-else class="min-w-0">
                <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">SOA</span>
                <span class="font-medium text-slate-700 dark:text-slate-200 truncate block">{{ c.source_name || 'Tidak diketahui' }}</span>
              </div>
              <div v-if="!isSecurity" class="min-w-0">
                <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Aktifitas</span>
                <span class="font-medium text-slate-700 dark:text-slate-200 truncate block">{{ c.aktivitas_name || '-' }}</span>
              </div>
              <div v-if="!isSecurity && !USE_NEW_SOA_AKTIFITAS_CONFIG" class="min-w-0">
                <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Jenis Aplikasi</span>
                <span class="font-medium text-slate-700 dark:text-slate-200 truncate block">{{ c.jenis_name || '-' }}</span>
              </div>
              <div v-if="isSecurity" class="col-span-2 min-w-0">
                <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">Tujuan</span>
                <span class="font-medium text-slate-700 dark:text-slate-200 line-clamp-1">{{ c.tujuan || '-' }}</span>
              </div>
              <div class="col-span-2 min-w-0">
                <span class="block text-[10px] uppercase tracking-wider text-slate-400 font-semibold">{{ alamatColLabel }}</span>
                <span class="text-slate-600 dark:text-slate-300 line-clamp-1">{{ formatAddress(c.alamat, c.kota) }}</span>
              </div>
            </div>

            <div class="flex items-center justify-between gap-2 pt-0.5">
              <span class="px-2.5 py-1 rounded-full bg-slate-100 dark:bg-slate-700 text-[11px] font-semibold text-slate-700 dark:text-slate-300 whitespace-nowrap">
                {{ c.total_inquiries || 0 }} Rencana
              </span>
              <div class="flex items-center gap-1.5">
                <button
                  type="button"
                  @click="openHistoryModal(c)"
                  class="min-h-[44px] px-3 py-2 bg-amber-50 hover:bg-amber-100 dark:bg-amber-950/40 dark:hover:bg-amber-900/60 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-800 rounded-xl text-xs font-semibold transition-all inline-flex items-center gap-1.5 cursor-pointer whitespace-nowrap"
                >
                  <AppIcon name="eye" class="w-3.5 h-3.5" />
                  <span>Detail</span>
                </button>
                <button
                  type="button"
                  @click="openWaModal(c)"
                  title="Kirim WhatsApp"
                  class="min-h-[44px] min-w-[44px] p-2 bg-emerald-50 hover:bg-emerald-100 dark:bg-emerald-950/40 dark:hover:bg-emerald-900/60 text-emerald-700 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-800 rounded-xl transition-all flex items-center justify-center cursor-pointer"
                >
                  <AppIcon name="message" class="w-4 h-4" />
                </button>
                <a
                  :href="`tel:${cleanPhone(c.hp)}`"
                  title="Telepon Direct"
                  class="min-h-[44px] min-w-[44px] p-2 bg-slate-50 hover:bg-slate-100 dark:bg-slate-700 dark:hover:bg-slate-600 text-slate-700 dark:text-slate-200 border border-slate-200 dark:border-slate-600 rounded-xl transition-all flex items-center justify-center"
                >
                  <AppIcon name="phone" class="w-4 h-4" />
                </a>
              </div>
            </div>
          </div>
        </div>

        <!-- Desktop Table (lg+) -->
        <div class="hidden lg:block overflow-x-auto">
          <table class="w-full text-left border-collapse text-sm">
            <thead>
              <tr class="bg-slate-50/80 dark:bg-slate-700/50 border-b border-slate-200 dark:border-slate-700 text-[11px] font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider whitespace-nowrap">
                <th class="w-12 px-3.5 py-3.5 text-center">No</th>
                <th @click="toggleSort('nama')" class="px-4 py-3.5 cursor-pointer select-none hover:text-slate-800 dark:hover:text-slate-200 transition-colors">
                  <span class="inline-flex items-center gap-1">{{ namaColLabel }} <span class="text-[10px] opacity-70">{{ sortIndicator('nama') }}</span></span>
                </th>
                <th @click="toggleSort('hp')" class="px-3.5 py-3.5 cursor-pointer select-none hover:text-slate-800 dark:hover:text-slate-200 transition-colors">
                  <span class="inline-flex items-center gap-1">{{ hpColLabel }} <span class="text-[10px] opacity-70">{{ sortIndicator('hp') }}</span></span>
                </th>
                <th @click="toggleSort('alamat')" class="px-4 py-3.5 cursor-pointer select-none hover:text-slate-800 dark:hover:text-slate-200 transition-colors">
                  <span class="inline-flex items-center gap-1">{{ alamatColLabel }} <span class="text-[10px] opacity-70">{{ sortIndicator('alamat') }}</span></span>
                </th>
                <th v-if="isSecurity" @click="toggleSort('tujuan')" class="px-3.5 py-3.5 cursor-pointer select-none hover:text-slate-800 dark:hover:text-slate-200 transition-colors">
                  <span class="inline-flex items-center gap-1">Tujuan <span class="text-[10px] opacity-70">{{ sortIndicator('tujuan') }}</span></span>
                </th>
                <th v-if="isSecurity" @click="toggleSort('status_customer')" class="px-3.5 py-3.5 cursor-pointer select-none hover:text-slate-800 dark:hover:text-slate-200 transition-colors">
                  <span class="inline-flex items-center gap-1">Status Customer <span class="text-[10px] opacity-70">{{ sortIndicator('status_customer') }}</span></span>
                </th>
                <th v-if="!isSecurity" @click="toggleSort('source_name')" class="px-3.5 py-3.5 cursor-pointer select-none hover:text-slate-800 dark:hover:text-slate-200 transition-colors">
                  <span class="inline-flex items-center gap-1">SOA <span class="text-[10px] opacity-70">{{ sortIndicator('source_name') }}</span></span>
                </th>
                <th v-if="!isSecurity" @click="toggleSort('aktivitas_name')" class="px-3.5 py-3.5 cursor-pointer select-none hover:text-slate-800 dark:hover:text-slate-200 transition-colors">
                  <span class="inline-flex items-center gap-1">Aktifitas <span class="text-[10px] opacity-70">{{ sortIndicator('aktivitas_name') }}</span></span>
                </th>
                <th v-if="!isSecurity && !USE_NEW_SOA_AKTIFITAS_CONFIG" @click="toggleSort('jenis_name')" class="px-3.5 py-3.5 cursor-pointer select-none hover:text-slate-800 dark:hover:text-slate-200 transition-colors">
                  <span class="inline-flex items-center gap-1">Jenis Aplikasi <span class="text-[10px] opacity-70">{{ sortIndicator('jenis_name') }}</span></span>
                </th>
                <th v-if="!isSecurity" @click="toggleSort('total_inquiries')" class="px-3.5 py-3.5 text-center cursor-pointer select-none hover:text-slate-800 dark:hover:text-slate-200 transition-colors">
                  <span class="inline-flex items-center justify-center gap-1">Inquiry <span class="text-[10px] opacity-70">{{ sortIndicator('total_inquiries') }}</span></span>
                </th>
                <th class="px-4 py-3.5 text-center">Aksi</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-700/60 text-slate-700 dark:text-slate-300">
              <tr v-for="(c, idx) in sortedCustomers" :key="c.id_customer || idx" class="hover:bg-amber-50/30 dark:hover:bg-amber-950/20 transition-colors">
                <td class="px-3.5 py-3 text-center text-slate-400 font-medium text-xs tabular-nums whitespace-nowrap">{{ (currentPage - 1) * pageSize + idx + 1 }}</td>
                <td class="px-4 py-3 min-w-[180px] max-w-[240px]">
                  <button
                    type="button"
                    @click="openHistoryModal(c)"
                    class="font-semibold text-slate-800 dark:text-slate-100 hover:text-amber-600 dark:hover:text-amber-400 text-left underline underline-offset-2 decoration-amber-300 cursor-pointer transition-colors truncate block max-w-full"
                    :title="c.nama"
                  >
                    {{ c.nama }}
                  </button>
                </td>
                <td class="px-3.5 py-3 text-slate-600 dark:text-slate-300 font-mono text-xs whitespace-nowrap">{{ c.hp || '-' }}</td>
                <td class="px-4 py-3 text-xs text-slate-500 dark:text-slate-400 max-w-[200px] truncate" :title="formatAddress(c.alamat, c.kota)">
                  {{ formatAddress(c.alamat, c.kota) }}
                </td>
                <template v-if="isSecurity">
                  <td class="px-3.5 py-3 whitespace-nowrap text-xs font-medium text-slate-700 dark:text-slate-200">
                    {{ c.tujuan || '-' }}
                  </td>
                  <td class="px-3.5 py-3 whitespace-nowrap">
                    <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-semibold uppercase tracking-wide bg-slate-100 dark:bg-slate-700 text-slate-700 dark:text-slate-200">
                      {{ c.status_customer || '-' }}
                    </span>
                  </td>
                </template>
                <template v-else>
                  <td class="px-3.5 py-3 whitespace-nowrap">
                    <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-slate-100 dark:bg-slate-700 text-slate-600 dark:text-slate-300">
                      {{ c.source_name || 'Tidak diketahui' }}
                    </span>
                  </td>
                  <td class="px-3.5 py-3 whitespace-nowrap">
                    <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-amber-50 dark:bg-amber-950/40 text-amber-800 dark:text-amber-300">
                      {{ c.aktivitas_name || '-' }}
                    </span>
                  </td>
                  <td class="px-3.5 py-3 whitespace-nowrap">
                    <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-sky-50 dark:bg-sky-950/40 text-sky-800 dark:text-sky-300">
                      {{ c.jenis_name || '-' }}
                    </span>
                  </td>
                  <td class="px-3.5 py-3 text-center whitespace-nowrap">
                    <span class="px-2.5 py-0.5 rounded-full bg-slate-100 dark:bg-slate-700 text-xs font-semibold text-slate-700 dark:text-slate-300 tabular-nums">
                      {{ c.total_inquiries || 0 }} Rencana
                    </span>
                  </td>
                </template>
                <td class="px-4 py-3 text-center whitespace-nowrap">
                  <div class="inline-flex items-center gap-1.5">
                    <button
                      type="button"
                      @click="openHistoryModal(c)"
                      title="Lihat Detail & Riwayat Inquiry"
                      class="px-2.5 py-1.5 bg-amber-50 hover:bg-amber-100 dark:bg-amber-950/40 dark:hover:bg-amber-900/60 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-800 rounded-lg text-xs font-semibold transition-all inline-flex items-center gap-1 cursor-pointer"
                    >
                      <AppIcon name="eye" class="w-3.5 h-3.5" />
                      <span>Detail</span>
                    </button>

                    <button
                      type="button"
                      @click="openWaModal(c)"
                      title="Kirim WhatsApp"
                      class="p-1.5 bg-emerald-50 hover:bg-emerald-100 dark:bg-emerald-950/40 dark:hover:bg-emerald-900/60 text-emerald-700 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-800 rounded-lg transition-all cursor-pointer"
                    >
                      <AppIcon name="message" class="w-3.5 h-3.5" />
                    </button>

                    <a
                      :href="`tel:${cleanPhone(c.hp)}`"
                      title="Telepon Direct"
                      class="p-1.5 bg-slate-50 hover:bg-slate-100 dark:bg-slate-700 dark:hover:bg-slate-600 text-slate-700 dark:text-slate-200 border border-slate-200 dark:border-slate-600 rounded-lg transition-all"
                    >
                      <AppIcon name="phone" class="w-3.5 h-3.5" />
                    </a>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <TablePagination
          :current-page="currentPage"
          :page-size="pageSize"
          :total-items="totalCustomersCount"
          item-label="customer"
          @update:current-page="onPageChange"
          @update:page-size="onPageSizeChange"
        />
      </template>
    </div>

    <!-- WHATSAPP MESSAGE MODAL WITH PRESETS -->
    <ClientOnly>
      <Teleport to="body">
        <div v-if="activeWaCustomer" class="fixed inset-0 w-screen h-screen min-h-screen top-0 left-0 right-0 bottom-0 z-[9999] bg-slate-900/60 backdrop-blur-md flex items-center justify-center p-4 !mt-0 overflow-y-auto">
          <div class="bg-white dark:bg-slate-800 rounded-2xl max-w-md w-full p-6 shadow-2xl space-y-4 border border-slate-100 dark:border-slate-700 my-auto">
            <div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-700 pb-3">
              <h3 class="font-bold text-slate-800 dark:text-white text-base">Kirim Pesan WhatsApp</h3>
              <button @click="activeWaCustomer = null" class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-1 cursor-pointer"><AppIcon name="close" class="w-4 h-4" /></button>
            </div>

            <div class="bg-emerald-50/60 dark:bg-emerald-950/40 p-3.5 rounded-xl border border-emerald-200 dark:border-emerald-800/60">
              <p class="text-sm font-bold text-slate-800 dark:text-slate-100">{{ activeWaCustomer.nama }}</p>
              <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">Tujuan WA: <strong class="font-mono text-emerald-700 dark:text-emerald-400">{{ cleanPhone(activeWaCustomer.hp) }}</strong></p>
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1.5">Pilih Template Pesan</label>
              <div class="space-y-2">
                <button
                  v-for="(tpl, i) in waTemplates"
                  :key="i"
                  @click="waMessage = tpl.text.replace('{nama}', activeWaCustomer.nama)"
                  class="w-full text-left p-2.5 bg-slate-50 dark:bg-slate-900 hover:bg-emerald-50 dark:hover:bg-emerald-950/40 rounded-xl border border-slate-200 dark:border-slate-700 text-xs text-slate-700 dark:text-slate-300 transition-all cursor-pointer"
                >
                  <strong class="text-slate-800 dark:text-slate-100 block mb-0.5">{{ tpl.title }}</strong>
                  <span class="text-slate-500 dark:text-slate-400 line-clamp-1">{{ tpl.text.replace('{nama}', activeWaCustomer.nama) }}</span>
                </button>
              </div>
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">Isi Pesan WhatsApp</label>
              <textarea v-model="waMessage" rows="4" class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100 focus:outline-none focus:border-emerald-500"></textarea>
            </div>

            <div class="flex justify-end gap-3 pt-2">
              <button @click="activeWaCustomer = null" class="px-4 py-2 border border-slate-300 dark:border-slate-700 text-slate-600 dark:text-slate-300 rounded-xl text-sm font-medium cursor-pointer">Batal</button>
              <a
                :href="`https://wa.me/${cleanPhone(activeWaCustomer.hp)}?text=${encodeURIComponent(waMessage)}`"
                target="_blank"
                @click="activeWaCustomer = null"
                class="px-5 py-2 bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-sm font-semibold shadow-sm flex items-center gap-1.5 cursor-pointer"
              >
                Buka WhatsApp
              </a>
            </div>
          </div>
        </div>
      </Teleport>
    </ClientOnly>

    <!-- CUSTOMER PROFILE & INQUIRY HISTORY MODAL FROM DB -->
    <ClientOnly>
      <Teleport to="body">
        <div v-if="historyCustomer" class="fixed inset-0 w-screen h-screen min-h-screen top-0 left-0 right-0 bottom-0 z-[9999] bg-slate-900/60 backdrop-blur-md flex items-center justify-center p-4 !mt-0 overflow-y-auto">
          <div class="bg-white dark:bg-slate-800 rounded-2xl max-w-2xl w-full p-6 shadow-2xl space-y-5 border border-slate-100 dark:border-slate-700 max-h-[90vh] overflow-y-auto my-auto">
        
        <!-- Modal Header -->
        <div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-700 pb-3">
          <div class="flex items-center gap-2">
            <div class="w-9 h-9 rounded-xl bg-amber-50 dark:bg-amber-950/40 text-amber-600 dark:text-amber-400 flex items-center justify-center font-bold text-sm">
              <AppIcon name="user" class="w-4 h-4" />
            </div>
            <div>
              <h3 class="font-bold text-slate-800 dark:text-white text-base">Profil & Riwayat Inquiry Customer</h3>
              <p class="text-xs text-slate-500 dark:text-slate-400">{{ historyCustomer.nama }}</p>
            </div>
          </div>
          <button @click="historyCustomer = null" class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-1 cursor-pointer"><AppIcon name="close" class="w-4 h-4" /></button>
        </div>

        <!-- Customer Profile Summary Box -->
        <div class="bg-slate-50 dark:bg-slate-900/60 p-4 rounded-xl border border-slate-200/80 dark:border-slate-700 grid grid-cols-1 md:grid-cols-2 gap-3 text-xs">
          <div>
            <span class="text-slate-400 font-medium">Nama Nasabah:</span>
            <p class="text-sm font-bold text-slate-800 dark:text-slate-100 mt-0.5">{{ historyCustomer.nama }}</p>
          </div>
          <div>
            <span class="text-slate-400 font-medium">Nomor Handphone:</span>
            <p class="text-sm font-mono font-semibold text-slate-700 dark:text-slate-200 mt-0.5">{{ historyCustomer.hp || '-' }}</p>
          </div>
          <div>
            <span class="text-slate-400 font-medium">Alamat Lengkap:</span>
            <p class="text-xs text-slate-700 dark:text-slate-300 mt-0.5">{{ formatAddress(historyCustomer.alamat, historyCustomer.kota) }}</p>
          </div>
          <div>
            <span class="text-slate-400 font-medium">SOA &amp; Officer:</span>
            <p class="text-xs text-slate-700 dark:text-slate-300 mt-0.5 font-medium">
              {{ historyCustomer.source_name || 'Walk In' }} • {{ historyCustomer.id_login || 'System' }}
            </p>
          </div>
        </div>

        <!-- Inquiry History Section -->
        <div class="space-y-3">
          <div class="flex items-center justify-between">
            <h4 class="text-xs font-bold uppercase tracking-wider text-slate-500 dark:text-slate-400">
              Riwayat Inquiry & Rencana Aktivitas
            </h4>
            <span class="text-xs font-semibold text-amber-600 dark:text-amber-400">
              Total: {{ customerInquiries.length }} Record
            </span>
          </div>

          <!-- Loading state -->
          <div v-if="isLoadingHistory" class="py-8 text-center bg-slate-50 dark:bg-slate-900/40 rounded-xl border border-slate-200 dark:border-slate-700">
            <AppIcon name="loader" class="w-6 h-6  text-amber-500   animate-spin mx-auto mb-2" />
            <span class="text-xs text-slate-400 font-medium">Memuat riwayat inquiry dari database...</span>
          </div>

          <!-- Error state -->
          <div v-else-if="historyError" class="py-6 px-4 text-center bg-rose-50 dark:bg-rose-950/30 rounded-xl border border-rose-200 dark:border-rose-800 text-rose-600 dark:text-rose-300 text-xs font-medium">
            {{ historyError }}
          </div>

          <!-- Empty state -->
          <div v-else-if="customerInquiries.length === 0" class="py-8 text-center bg-slate-50 dark:bg-slate-900/40 rounded-xl border border-slate-200 dark:border-slate-700 text-slate-400 text-xs">
            Belum ada catatan inquiry / rencana aktivitas untuk nasabah ini di database.
          </div>

          <!-- Timeline History List -->
          <div v-else class="space-y-3 max-h-[320px] overflow-y-auto pr-1">
            <div
              v-for="(inq, idx) in customerInquiries"
              :key="inq.id_rencana_det || idx"
              class="p-4 bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-700 shadow-2xs space-y-2 hover:border-amber-300 transition-all"
            >
              <div class="flex items-center justify-between gap-2 border-b border-slate-100 dark:border-slate-800 pb-2">
                <div class="flex items-center gap-2">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-bold uppercase tracking-wide" :class="getStatusBadgeClass(inq.nama_hslaktiv)">
                    {{ inq.nama_hslaktiv }}
                  </span>
                  <span v-if="inq.no_sbg" class="text-xs font-mono font-bold text-emerald-600 dark:text-emerald-400 bg-emerald-50 dark:bg-emerald-950/40 px-2 py-0.5 rounded-md border border-emerald-200 dark:border-emerald-800">
                    SBG: {{ inq.no_sbg }}
                  </span>
                </div>
                <span class="text-xs font-mono text-slate-400 dark:text-slate-500">
                  {{ formatDate(inq.tgl_rencana) }}
                </span>
              </div>

              <div class="text-xs text-slate-700 dark:text-slate-300 space-y-1">
                <p v-if="inq.tujuan">
                  <strong class="text-slate-800 dark:text-slate-200">Tujuan:</strong> {{ inq.tujuan }}
                </p>
                <p v-if="inq.status_customer">
                  <strong class="text-slate-800 dark:text-slate-200">Status Customer:</strong> {{ inq.status_customer }}
                </p>
                <p v-if="inq.id_sumbercust && (inq.aktivitas || inq.jenis)">
                  <strong class="text-slate-800 dark:text-slate-200">SOA:</strong> {{ parseSoaText(inq.id_sumbercust, dynamicSoaList) }}
                </p>
                <p v-if="inq.aktivitas || inq.id_sumbercust">
                  <strong class="text-slate-800 dark:text-slate-200">Aktifitas:</strong> {{ parseAktifitasText(inq.aktivitas || (!inq.jenis ? inq.id_sumbercust : ''), dynamicAktifitasList) }}
                </p>
                <p v-if="inq.ket_rencana">
                  <strong class="text-slate-800 dark:text-slate-200">Keterangan Rencana:</strong> {{ inq.ket_rencana }}
                </p>
                <p v-if="inq.ket_aktivitas">
                  <strong class="text-slate-800 dark:text-slate-200">Hasil Aktivitas:</strong> {{ inq.ket_aktivitas }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Modal Footer Actions -->
        <div class="flex items-center justify-between pt-3 border-t border-slate-100 dark:border-slate-700">
          <NuxtLink
            :to="`/inquiry?search=${encodeURIComponent(historyCustomer.nama)}`"
            class="px-4 py-2 bg-amber-500 hover:bg-amber-600 text-white rounded-xl text-xs font-semibold shadow-xs flex items-center gap-1.5 transition-all"
          >
            <AppIcon name="external-link" class="w-3.5 h-3.5" />
            Buka Halaman Inquiry
          </NuxtLink>
          <button @click="historyCustomer = null" class="px-5 py-2 border border-slate-300 dark:border-slate-700 text-slate-600 dark:text-slate-300 rounded-xl text-xs font-semibold hover:bg-slate-100 dark:hover:bg-slate-700 cursor-pointer">
            Tutup
          </button>
        </div>

      </div>
        </div>
      </Teleport>
    </ClientOnly>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useApi } from '~/composables/useApi'
import { useUserRole } from '~/composables/useUserRole'
import { parseSoaText, parseAktifitasText, parseJenisAplikasiText, type MasterItem } from '~/utils/soa'

import { USE_NEW_SOA_AKTIFITAS_CONFIG } from '~/utils/security'
const { isSecurity } = useUserRole()

const namaColLabel = computed(() => {
  return 'Nama'
})
const hpColLabel = computed(() => {
  if (isSecurity.value) return 'No Hp'
  return 'No. Handphone'
})
const alamatColLabel = computed(() => {
  if (isSecurity.value) return 'Alamat'
  return 'Alamat / Kota'
})

interface CustomerItem {
  id_customer: number
  cif: string
  nama: string
  hp: string
  alamat: string
  kota: string
  tujuan?: string
  status_customer?: string
  id_login: string
  id_sumbercust: string
  source_name?: string
  aktivitas?: string
  aktivitas_name?: string
  jenis?: string
  jenis_name?: string
  latest_status_id: number
  latest_status: string
  latest_tgl: string
  total_inquiries: number
}

interface InquiryHistoryItem {
  id_rencana: number
  id_rencana_det: number
  tgl_rencana: string
  id_hslaktiv: number
  nama_hslaktiv: string
  ket_rencana: string
  ket_aktivitas: string
  id_sumbercust: string
  no_sbg: string
}

const customers = ref<CustomerItem[]>([])
const sortKey = ref<'nama' | 'hp' | 'alamat' | 'tujuan' | 'status_customer' | 'source_name' | 'aktivitas_name' | 'jenis_name' | 'total_inquiries' | ''>('')
const sortDir = ref<'asc' | 'desc'>('asc')

const toggleSort = (key: typeof sortKey.value) => {
  if (sortKey.value === key) {
    if (sortDir.value === 'asc') {
      sortDir.value = 'desc'
    } else {
      sortKey.value = ''
      sortDir.value = 'asc'
    }
  } else {
    sortKey.value = key
    sortDir.value = 'asc'
  }
}

const sortIndicator = (key: typeof sortKey.value) => {
  if (sortKey.value !== key) return '↕'
  return sortDir.value === 'asc' ? '↑' : '↓'
}

const sortedCustomers = computed(() => {
  if (!sortKey.value) return customers.value
  const key = sortKey.value
  const dir = sortDir.value === 'asc' ? 1 : -1
  return [...customers.value].sort((a, b) => {
    if (key === 'total_inquiries') {
      return ((Number(a.total_inquiries) || 0) - (Number(b.total_inquiries) || 0)) * dir
    }
    const va = key === 'alamat' ? `${a.alamat || ''} ${a.kota || ''}`.trim() : String((a as any)[key] || '')
    const vb = key === 'alamat' ? `${b.alamat || ''} ${b.kota || ''}`.trim() : String((b as any)[key] || '')
    return va.localeCompare(vb, 'id', { sensitivity: 'base' }) * dir
  })
})
const totalCustomersCount = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const searchQuery = ref('')
const isLoading = ref(false)
const activeWaCustomer = ref<CustomerItem | null>(null)
const waMessage = ref('')
const historyCustomer = ref<CustomerItem | null>(null)
const customerInquiries = ref<InquiryHistoryItem[]>([])
const isLoadingHistory = ref(false)

const waTemplates = [
  { title: 'Follow Up Penawaran Gadai', text: 'Halo Bpk/Ibu {nama}, salam dari PT Gadai Mulia. Mengenai simulasi pencairan gadai sebelumnya, apakah ada yang bisa kami bantu kembali?' },
  { title: 'Informasi Cek Taksiran Emas', text: 'Halo Bpk/Ibu {nama}, kami menginfokan bahwa harga acuan taksiran emas hari ini sedang bagus. Apabila berminat mensimulasikan kembali, silakan hubungi kami.' },
  { title: 'Greetings Customer Baru', text: 'Halo Bpk/Ibu {nama}, terima kasih telah berkonsultasi dengan Gadai. Kami siap memberikan layanan pencairan cepat dan sewa modal terjangkau.' }
]

const activeSbgCount = computed(() => {
  return customers.value.filter(c => (c.latest_status || '').toLowerCase().includes('sbg') || c.latest_status_id === 7).length
})

const topSource = computed(() => {
  if (customers.value.length === 0) return 'Walk In'
  const counts: Record<string, number> = {}
  for (const c of customers.value) {
    const src = c.source_name || 'Walk In'
    counts[src] = (counts[src] || 0) + 1
  }
  let maxSrc = 'Walk In'
  let maxCnt = 0
  for (const [src, cnt] of Object.entries(counts)) {
    if (cnt > maxCnt) {
      maxCnt = cnt
      maxSrc = src
    }
  }
  return maxSrc
})

onMounted(() => {
  fetchCustomers()
})

const dynamicSoaList = ref<MasterItem[]>([])
const dynamicAktifitasList = ref<MasterItem[]>([])
const dynamicJenisList = ref<MasterItem[]>([])

const fetchCustomers = async () => {
  isLoading.value = true

  try {
    // 1. Fetch Master SOA, Aktifitas & Jenis Aplikasi Options (once)
    if (dynamicSoaList.value.length === 0 || dynamicAktifitasList.value.length === 0 || dynamicJenisList.value.length === 0) {
      try {
        const resSoa = await useApi<any>('/master/soa-options')
        const data = resSoa?.data
        if (data) {
          const soaSource = Array.isArray(data.soa_all) && data.soa_all.length > 0 ? data.soa_all : data.soa
          if (Array.isArray(soaSource)) {
            dynamicSoaList.value = soaSource.map((item: any) => ({
              id: Number(item.id || 0),
              code: String(item.code || item.kd_ref_cust || ''),
              name: String(item.name || item.nm_ref_cust || ''),
              application_source_id: item.application_source_id ?? null
            }))
          }
          const aktSource = Array.isArray(data.aktifitas_all) && data.aktifitas_all.length > 0 ? data.aktifitas_all : data.aktifitas
          if (Array.isArray(aktSource)) {
            dynamicAktifitasList.value = aktSource.map((item: any) => ({
              id: Number(item.id || 0),
              code: String(item.kd_ref_cust || item.code || ''),
              name: String(item.nm_ref_cust || item.name || ''),
              application_source_id: item.application_source_id ?? null
            }))
          }
          if (Array.isArray(data.jenis_aplikasi)) {
            dynamicJenisList.value = data.jenis_aplikasi.map((item: any) => ({
              id: Number(item.id || 0),
              code: String(item.code || ''),
              name: String(item.name || ''),
              application_source_id: item.application_source_id ?? null
            }))
          }
        }
      } catch (e) {
        console.warn('Failed to load soa-options', e)
      }
    }

    // 2. Fetch Customer List from DB
    const res = await useApi('/customer/list', {
      params: {
        search: searchQuery.value || '',
        start: (currentPage.value - 1) * pageSize.value,
        length: pageSize.value
      }
    })

    const rawData = res?.data
    const items: CustomerItem[] = Array.isArray(rawData) ? rawData : (rawData?.data || [])
    const serverTotal = Number(rawData?.recordsTotal ?? items.length)
    totalCustomersCount.value = Number.isNaN(serverTotal) ? items.length : serverTotal

    // 3. Map SOA, Aktifitas & Jenis Aplikasi Names
    // Data lama menyimpan Aktifitas di id_sumbercust, sedangkan SOA & Jenis Aplikasi baru memang kosong
    for (const c of items) {
      const hasNewFields = Boolean((c.aktivitas && c.aktivitas !== '-') || (c.jenis && c.jenis !== '-'))
      if (hasNewFields) {
        c.source_name = c.id_sumbercust ? parseSoaText(c.id_sumbercust, dynamicSoaList.value) : '-'
        c.aktivitas_name = c.aktivitas ? parseAktifitasText(c.aktivitas, dynamicAktifitasList.value) : '-'
        c.jenis_name = c.jenis ? parseJenisAplikasiText(c.jenis, dynamicJenisList.value) : '-'
      } else {
        c.source_name = '-'
        c.aktivitas_name = c.id_sumbercust ? parseAktifitasText(c.id_sumbercust, dynamicAktifitasList.value) : '-'
        c.jenis_name = '-'
      }
    }

    customers.value = items
  } catch (err) {
    console.error('Error fetching customers:', err)
  } finally {
    isLoading.value = false
  }
}

const onPageChange = (page: number) => {
  currentPage.value = page
  fetchCustomers()
}

const onPageSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1
  fetchCustomers()
}

let debounceTimer: any = null
const debounceFetch = () => {
  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    currentPage.value = 1
    fetchCustomers()
  }, 400)
}

const openWaModal = (c: CustomerItem) => {
  activeWaCustomer.value = c
  waMessage.value = waTemplates[0]?.text.replace('{nama}', c.nama) ?? ''
}

const historyError = ref('')

const openHistoryModal = async (c: CustomerItem) => {
  historyCustomer.value = c
  customerInquiries.value = []
  historyError.value = ''
  isLoadingHistory.value = true

  try {
    const res = await useApi(`/customer/${c.id_customer}/inquiries`)
    if (res?.error) {
      historyError.value = typeof res.error === 'string' ? res.error : (res.error?.data?.error || res.error?.message || 'Gagal memuat riwayat inquiry.')
      return
    }
    const historyData = Array.isArray(res?.data) ? res.data : (res?.data?.data || [])
    customerInquiries.value = historyData
  } catch (err) {
    console.error('Failed to load customer inquiry history:', err)
    historyError.value = 'Gagal memuat riwayat inquiry.'
  } finally {
    isLoadingHistory.value = false
  }
}

const cleanPhone = (phoneStr: string) => {
  if (!phoneStr) return '6283138794243'
  let clean = phoneStr.replace(/\D/g, '')
  if (clean.startsWith('0')) {
    clean = '62' + clean.slice(1)
  }
  return clean || '6283138794243'
}

const formatAddress = (alamat?: string, kota?: string) => {
  const parts = [alamat, kota].filter(Boolean)
  return parts.length > 0 ? parts.join(', ') : 'Belum diisi'
}

const formatDate = (dateStr?: string) => {
  if (!dateStr) return '-'
  try {
    const d = new Date(dateStr)
    if (isNaN(d.getTime())) return dateStr
    return d.toLocaleDateString('id-ID', {
      day: 'numeric',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    })
  } catch {
    return dateStr
  }
}

const getStatusBadgeClass = (status?: string) => {
  const s = (status || '').toLowerCase()
  if (s.includes('sbg') || s.includes('deal')) {
    return 'bg-emerald-100 dark:bg-emerald-950/60 text-emerald-800 dark:text-emerald-300 border border-emerald-200 dark:border-emerald-800'
  }
  if (s.includes('hot')) {
    return 'bg-rose-100 dark:bg-rose-950/60 text-rose-800 dark:text-rose-300 border border-rose-200 dark:border-rose-800'
  }
  if (s.includes('prospect')) {
    return 'bg-blue-100 dark:bg-blue-950/60 text-blue-800 dark:text-blue-300 border border-blue-200 dark:border-blue-800'
  }
  if (s.includes('batal')) {
    return 'bg-slate-100 dark:bg-slate-700 text-slate-600 dark:text-slate-400 border border-slate-200 dark:border-slate-600'
  }
  return 'bg-amber-100 dark:bg-amber-950/60 text-amber-800 dark:text-amber-300 border border-amber-200 dark:border-amber-800'
}
</script>
