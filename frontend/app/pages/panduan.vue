<template>
  <div class="space-y-6 pb-12 font-sans max-w-5xl mx-auto">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-slate-200/80 dark:border-slate-800 pb-4">
      <div>
        <h1 class="text-xl md:text-2xl font-bold text-slate-900 dark:text-slate-100 tracking-tight">
          Panduan Penggunaan Sistem SELADA
        </h1>
        <p class="text-xs md:text-sm text-slate-500 dark:text-slate-400 mt-1">
          Pilih panduan sesuai peran Anda lengkap dengan ilustrasi alur kerja.
        </p>
      </div>
      <div class="relative w-full sm:w-72">
        <AppIcon name="search" class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
        <input
          v-model="searchQuery"
          type="text"
          placeholder="Cari topik panduan..."
          class="w-full pl-9 pr-3.5 py-2 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20"
        />
      </div>
    </div>

    <!-- Role Switcher Tabs: Sales vs Security -->
    <div class="flex p-1.5 bg-slate-200/80 dark:bg-slate-800 rounded-2xl gap-1.5 max-w-md">
      <button
        type="button"
        @click="activeRoleTab = 'sales'"
        class="flex-1 py-2.5 px-4 rounded-xl text-xs md:text-sm font-semibold transition-all cursor-pointer flex items-center justify-center gap-2"
        :class="
          activeRoleTab === 'sales'
            ? 'bg-white dark:bg-slate-900 text-amber-700 dark:text-amber-400 shadow-sm'
            : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'
        "
      >
        <AppIcon name="trending-up" class="w-4 h-4" />
        <span>Panduan Sales</span>
      </button>
      <button
        type="button"
        @click="activeRoleTab = 'security'"
        class="flex-1 py-2.5 px-4 rounded-xl text-xs md:text-sm font-semibold transition-all cursor-pointer flex items-center justify-center gap-2"
        :class="
          activeRoleTab === 'security'
            ? 'bg-white dark:bg-slate-900 text-blue-700 dark:text-sky-400 shadow-sm'
            : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200'
        "
      >
        <AppIcon name="lock" class="w-4 h-4" />
        <span>Panduan Security</span>
      </button>
    </div>

    <!-- Quick Navigation Pills -->
    <div class="flex flex-wrap gap-2">
      <button
        v-for="sec in filteredSections"
        :key="sec.id"
        type="button"
        @click="scrollToSection(sec.id)"
        class="px-3 py-1.5 rounded-xl text-xs font-semibold bg-slate-100 dark:bg-slate-800 hover:bg-amber-50 dark:hover:bg-amber-500/15 text-slate-700 dark:text-slate-300 hover:text-amber-700 dark:hover:text-amber-300 border border-slate-200 dark:border-slate-700 transition-colors cursor-pointer"
      >
        {{ sec.badge }} · {{ sec.title }}
      </button>
    </div>

    <!-- Empty Search State -->
    <div
      v-if="filteredSections.length === 0"
      class="bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 rounded-2xl p-8 text-center text-sm text-slate-500 dark:text-slate-400"
    >
      Topik panduan "{{ searchQuery }}" tidak ditemukan pada tab {{ activeRoleTab === 'sales' ? 'Sales' : 'Security' }}.
    </div>

    <!-- Guide Sections -->
    <div class="space-y-5">
      <section
        v-for="sec in filteredSections"
        :id="`guide-${sec.id}`"
        :key="sec.id"
        class="bg-white dark:bg-[#111827] border border-slate-200/80 dark:border-slate-800 rounded-2xl p-5 md:p-6 shadow-xs space-y-4"
      >
        <div class="flex items-start justify-between gap-3 border-b border-slate-100 dark:border-slate-800 pb-3">
          <div class="flex items-center gap-3">
            <span
              class="w-8 h-8 rounded-xl font-bold text-xs flex items-center justify-center shrink-0"
              :class="
                activeRoleTab === 'sales'
                  ? 'bg-amber-500/15 text-amber-700 dark:text-amber-400'
                  : 'bg-blue-500/15 text-blue-700 dark:text-sky-400'
              "
            >
              {{ sec.badge }}
            </span>
            <div>
              <h2 class="text-base md:text-lg font-bold text-slate-800 dark:text-slate-100">
                {{ sec.title }}
              </h2>
              <p class="text-xs text-slate-500 dark:text-slate-400">{{ sec.subtitle }}</p>
            </div>
          </div>
          <NuxtLink
            v-if="sec.route"
            :to="sec.route"
            class="px-3 py-1.5 rounded-xl text-xs font-semibold bg-amber-50 dark:bg-amber-500/15 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-500/30 hover:bg-amber-100 dark:hover:bg-amber-500/25 transition-colors shrink-0"
          >
            Buka Menu
          </NuxtLink>
        </div>

        <!-- Visual Illustration (if available) -->
        <div
          v-if="sec.image"
          class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/50 p-3 space-y-2"
        >
          <button
            type="button"
            @click="lightboxImage = sec.image"
            class="block w-full overflow-hidden rounded-xl cursor-zoom-in group relative"
            title="Klik untuk memperbesar gambar"
          >
            <img
              :src="sec.image.src"
              :alt="sec.image.caption"
              class="w-full max-h-[380px] object-contain mx-auto rounded-xl transition-transform duration-200 group-hover:scale-[1.01]"
              loading="lazy"
            />
          </button>
          <p class="text-[11px] text-center text-slate-500 dark:text-slate-400">
            {{ sec.image.caption }} (Klik gambar untuk memperbesar)
          </p>
        </div>

        <div class="space-y-4">
          <div v-for="(block, bIdx) in sec.blocks" :key="bIdx" class="space-y-2">
            <h3 v-if="block.heading" class="text-sm font-bold text-slate-800 dark:text-slate-200">
              {{ block.heading }}
            </h3>
            <ol class="list-decimal list-inside space-y-1.5 text-xs md:text-sm text-slate-600 dark:text-slate-300 leading-relaxed">
              <li v-for="(step, sIdx) in block.steps" :key="sIdx">
                {{ step }}
              </li>
            </ol>
            <div
              v-if="block.note"
              class="p-3 rounded-xl bg-amber-50/70 dark:bg-amber-500/10 border border-amber-200 dark:border-amber-500/30 text-xs text-amber-900 dark:text-amber-200 flex items-start gap-2"
            >
              <AppIcon name="info" class="w-4 h-4 text-amber-600 dark:text-amber-400 shrink-0 mt-0.5" />
              <span>{{ block.note }}</span>
            </div>
          </div>
        </div>
      </section>
    </div>

    <!-- Image Lightbox Modal -->
    <ClientOnly>
      <Teleport to="body">
        <div
          v-if="lightboxImage"
          @click="lightboxImage = null"
          class="fixed inset-0 bg-slate-950/80 z-50 flex items-center justify-center p-4"
        >
          <div class="relative max-w-5xl w-full bg-white dark:bg-[#111827] rounded-2xl p-3 shadow-2xl space-y-2" @click.stop>
            <div class="flex items-center justify-between px-2 pt-1">
              <span class="text-xs font-semibold text-slate-700 dark:text-slate-200">{{ lightboxImage.caption }}</span>
              <button
                type="button"
                @click="lightboxImage = null"
                class="p-1.5 rounded-lg text-slate-500 hover:text-slate-800 dark:hover:text-white hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
              >
                <AppIcon name="close" class="w-4 h-4" />
              </button>
            </div>
            <img
              :src="lightboxImage.src"
              :alt="lightboxImage.caption"
              class="w-full max-h-[80vh] object-contain rounded-xl bg-slate-50 dark:bg-slate-900"
            />
          </div>
        </div>
      </Teleport>
    </ClientOnly>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useUserRole } from '~/composables/useUserRole'

interface GuideImage {
  src: string
  caption: string
}

interface GuideBlock {
  heading?: string
  steps: string[]
  note?: string
}

interface GuideSection {
  id: string
  badge: string
  title: string
  subtitle: string
  route?: string
  image?: GuideImage
  blocks: GuideBlock[]
}

const { isSecurity } = useUserRole()
const activeRoleTab = ref<'sales' | 'security'>(isSecurity.value ? 'security' : 'sales')
const searchQuery = ref('')
const lightboxImage = ref<GuideImage | null>(null)

const salesSections: GuideSection[] = [
  {
    id: 'sales-flow',
    badge: '01',
    title: 'Alur Kerja Sales (Leads → Hot Prospek → SBG)',
    subtitle: 'Gambaran lengkap proses pencatatan prospek hingga realisasi akad SBG',
    route: '/inquiry',
    image: {
      src: '/images/panduan/alur-sales.jpg',
      caption: 'Diagram Alur Kerja Sales SELADA'
    },
    blocks: [
      {
        heading: 'A. Input Leads & Progress Bertahap',
        steps: [
          'Buka menu Inquiry & Rencana, klik Tambah Leads untuk mencatat kontak awal customer (Nama sesuai KTP, No. HP, SOA, Aktifitas, Jenis Aplikasi).',
          'Klik tombol Progress pada baris customer untuk melanjutkan ke Step 2 (Prospek): lengkapi alamat domisili (cari Kelurahan dari master agar Kecamatan & Kota terisi otomatis) dan catatan konsultasi.',
          'Lanjutkan ke Step 3 (Hot Prospek): pilih Jenis Gadai (Gadai/Cicilan), Nama Produk, Jenis Barang Jaminan (Emas/Elektronik), pilih barang, unggah foto (opsional), isi Keterangan Barang, lalu klik Submit Hot Prospect.'
        ]
      }
    ]
  },
  {
    id: 'sales-edit-nama',
    badge: '02',
    title: 'Ubah Nama Customer saat Status Sudah Hot Prospek',
    subtitle: 'Solusi jika nama di Inquiry berbeda dengan nama KTP pada SBG Sopiga Pro',
    route: '/inquiry',
    image: {
      src: '/images/panduan/edit-nama-hot-prospect.jpg',
      caption: 'Tampilan Mode Edit Nama Customer pada Status Hot Prospect'
    },
    blocks: [
      {
        steps: [
          'Di halaman Inquiry & Rencana, klik tombol Progress pada baris customer yang berstatus Hot Prospek.',
          'Sistem otomatis membuka mode Edit Nama Customer saja (field produk, alamat, dan barang jaminan dikunci).',
          'Ubah Nama Customer agar sama persis dengan nama pada SBG Sopiga Pro, lalu klik Simpan Nama.',
          'Sistem otomatis mengarahkan kembali ke halaman Inquiry agar Anda bisa langsung klik Submit SBG.'
        ]
      }
    ]
  },
  {
    id: 'sales-sbg',
    badge: '03',
    title: 'Submit SBG (Realisasi Akad)',
    subtitle: 'Menghubungkan Hot Prospek dengan nomor SBG resmi dari Sopiga Pro',
    route: '/input-sbg',
    blocks: [
      {
        steps: [
          'Klik tombol Submit SBG pada baris customer di halaman Inquiry & Rencana.',
          'Pilih No SBG dari dropdown (dapat dicari berdasarkan nomor SBG atau nama customer).',
          'Jenis Transaksi dan Nama Produk terisi otomatis. Klik Simpan (konfirmasi selisih tanggal jika muncul modal konfirmasi).',
          'Status Inquiry otomatis berubah menjadi SBG.'
        ],
        note: 'Pastikan nama customer di Inquiry sama persis dengan nama di SBG agar proses klaim berhasil.'
      }
    ]
  },
  {
    id: 'sales-cetar',
    badge: '04',
    title: 'CeTar (Cek Taksiran Elektronik & Emas)',
    subtitle: 'Simulasi nilai taksiran barang, kondisi reject, dan simpan sebagai Leads',
    route: '/cek-taksiran',
    image: {
      src: '/images/panduan/cetar-taksiran.jpg',
      caption: 'Simulasi Cek Taksiran Elektronik & Kondisi Reject pada CeTar'
    },
    blocks: [
      {
        heading: 'A. Simulasi Elektronik',
        steps: [
          'Pilih tab Elektronik, pilih Jenis Barang, cari Nama Barang dari katalog, lalu pilih Wilayah.',
          'Isi Kondisi Reject (pilih NORMAL jika layak, atau pilih kondisi kerusakan jika termasuk kategori reject) serta matriks kelengkapan dan kondisi fisik.',
          'Lihat hasil HPS, Skor, Grade (A/B/C/D/REJECT), dan Total Pinjaman.'
        ]
      },
      {
        heading: 'B. Simulasi Emas & Simpan ke Leads',
        steps: [
          'Pilih tab Emas, pilih Nama Barang, isi Karat, Jumlah, Berat Kotor, Berat Bersih, lalu klik Tambah.',
          'Centang Simpan Hasil Taksiran Sebagai Inquiry Customer (Leads Baru) jika ingin langsung masuk ke Inquiry, lalu klik Simpan Transaksi Taksiran.'
        ]
      }
    ]
  },
  {
    id: 'sales-dashboard-report',
    badge: '05',
    title: 'Dashboard, Data Customer & Report',
    subtitle: 'Sumber data otomatis Sopiga Pro vs input SELADA, Daily Pacing, & laporan performa',
    route: '/dashboard',
    blocks: [
      {
        heading: 'A. Sumber Data Metrik pada Dashboard',
        steps: [
          'Estimasi Insentif, Target Poin, Omzet Emas, Omzet Elektronik, dan New CIF (Nasabah Baru) ditarik otomatis langsung dari transaksi resmi Sopiga Pro.',
          'New Leads dan tahapan Sales Funnel (Leads -> Prospek -> Hot Prospek -> SBG) dihitung berdasarkan data yang Anda input dan update di SELADA.',
          'Grafik metrik bawah (Daily Pacing Chart & Live Feeds) mengambil data langsung dari SELADA dan Sopiga Pro secara bersamaan untuk membandingkan progres input SELADA terhadap realisasi transaksi di Sopiga Pro.'
        ],
        note: 'PENTING: Pastikan setiap prospek di SELADA selalu diinput dan diselesaikan hingga tahap SBG (klik Submit SBG). Jika transaksi hanya ada di Sopiga Pro tetapi belum di-Submit SBG di SELADA, maka grafik Pacing SELADA dan Funnel SBG Anda tidak akan bertambah.'
      },
      {
        heading: 'B. Data Customer & Report',
        steps: [
          'Menu Data Customer digunakan untuk mencari daftar nasabah dan histori kontaknya.',
          'Menu Report -> Performance Sales digunakan untuk memantau laporan pencapaian transaksi.'
        ]
      }
    ]
  }
]

const securitySections: GuideSection[] = [
  {
    id: 'sec-flow',
    badge: '01',
    title: 'Alur Kerja Security (Input Leads & Kunci ke SBG)',
    subtitle: 'Panduan khusus petugas Security / Satpam dalam menerima tamu & input Leads',
    route: '/inquiry',
    image: {
      src: '/images/panduan/alur-security.jpg',
      caption: 'Diagram Alur Kerja Security SELADA'
    },
    blocks: [
      {
        heading: 'A. Input Data Leads Tamu / Customer',
        steps: [
          'Buka menu Inquiry & Rencana, klik Tambah Leads atau buka halaman Progress.',
          'Isi Nama Customer (usahakan sesuai KTP), No. HP, dan Alamat Domisili.',
          'Pilih SOA, Aktifitas, Tujuan kedatangan (mis. Gadai, Pelunasan, dll.), Status Customer, serta pilih Sales yang dituju.',
          'Klik Simpan Data Leads jika masih ada data yang perlu dilengkapi.'
        ]
      },
      {
        heading: 'B. Kunci Data Leads & Submit SBG',
        steps: [
          'Jika tujuan customer bukan Pelunasan dan data sudah siap diproses ke akad, klik Kunci Data Leads.',
          'Setelah dikunci, data tidak bisa diubah lagi oleh Security dan tombol Submit SBG akan muncul pada daftar Inquiry.',
          'Klik Submit SBG untuk memilih nomor SBG dari Sopiga Pro dan menyelesaikannya menjadi SBG.'
        ],
        note: 'Jika Tujuan customer adalah Pelunasan, proses cukup berhenti di tahap Leads (tidak dikunci dan tidak dilanjutkan ke Submit SBG).'
      }
    ]
  },
  {
    id: 'sec-dashboard',
    badge: '02',
    title: 'Memahami Dashboard (Sopiga Pro vs SELADA)',
    subtitle: 'Penjelasan sumber data otomatis dan pentingnya input hingga SBG',
    route: '/dashboard',
    blocks: [
      {
        steps: [
          'Kartu Omzet Emas, Elektronik, dan New CIF pada Dashboard diambil otomatis langsung dari data transaksi Sopiga Pro.',
          'Kartu New Leads dan Sales Funnel dihitung berdasarkan data Leads yang diinput di SELADA.',
          'Grafik metrik bagian bawah (Daily Pacing Chart) menampilkan perbandingan langsung antara data realisasi SELADA dan transaksi Sopiga Pro.'
        ],
        note: 'PENTING: Selalu pastikan data yang sudah dikunci tetap dilanjutkan sampai tahap Submit SBG di SELADA agar pencatatan antara SELADA dan Sopiga Pro selalu sinkron.'
      }
    ]
  },
  {
    id: 'sec-sbg',
    badge: '03',
    title: 'Submit SBG dari Inquiry Terkunci',
    subtitle: 'Menghubungkan data Leads yang sudah dikunci dengan nomor SBG Sopiga Pro',
    route: '/input-sbg',
    blocks: [
      {
        steps: [
          'Pada daftar Inquiry & Rencana, cari baris customer dengan badge Terkunci / tombol Submit SBG.',
          'Klik Submit SBG, lalu pilih No SBG yang sesuai dari dropdown.',
          'Pastikan Jenis Transaksi dan Nama Produk sudah sesuai, lalu klik Simpan.'
        ],
        note: 'Pastikan Nama Customer pada saat input Leads sudah sesuai KTP agar cocok dengan nama pada SBG Sopiga Pro.'
      }
    ]
  },
  {
    id: 'sec-cetar',
    badge: '04',
    title: 'CeTar (Cek Taksiran)',
    subtitle: 'Membantu estimasi awal taksiran Elektronik & Emas untuk tamu',
    route: '/cek-taksiran',
    image: {
      src: '/images/panduan/cetar-taksiran.jpg',
      caption: 'Simulasi Cek Taksiran Elektronik & Emas pada CeTar'
    },
    blocks: [
      {
        steps: [
          'Buka menu CeTar, pilih tab Elektronik atau Emas sesuai barang yang dibawa tamu.',
          'Untuk Elektronik, pilih Jenis Barang, Nama Barang, dan Wilayah agar matriks skoring dan kondisi reject tampil.',
          'Anda dapat langsung mencentang Simpan Hasil Taksiran Sebagai Inquiry Customer (Leads Baru) bila tamu berminat.'
        ]
      }
    ]
  }
]

const currentRoleSections = computed(() =>
  activeRoleTab.value === 'security' ? securitySections : salesSections
)

const filteredSections = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return currentRoleSections.value
  return currentRoleSections.value.filter((sec) => {
    const inHeader =
      sec.title.toLowerCase().includes(q) ||
      sec.subtitle.toLowerCase().includes(q)
    const inBlocks = sec.blocks.some(
      (b) =>
        (b.heading && b.heading.toLowerCase().includes(q)) ||
        (b.note && b.note.toLowerCase().includes(q)) ||
        b.steps.some((s) => s.toLowerCase().includes(q))
    )
    return inHeader || inBlocks
  })
})

const scrollToSection = (id: string) => {
  const el = document.getElementById(`guide-${id}`)
  if (el) {
    el.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }
}
</script>
