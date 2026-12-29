<template>
  <ClientOnly>
    <Teleport to="body">
      <div
        v-if="show"
        class="fixed inset-0 w-screen h-screen min-h-screen top-0 left-0 right-0 bottom-0 z-[9999] bg-slate-950/65 flex items-center justify-center p-4 !mt-0 overflow-y-auto"
      >
        <div
          class="bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 rounded-2xl max-w-lg w-full p-6 shadow-2xl space-y-4 max-h-[90vh] overflow-y-auto my-auto"
        >
          <div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
            <h3 class="font-semibold text-slate-800 dark:text-slate-100 text-base">Buat Rencana Leads Baru</h3>
            <button
              type="button"
              @click="closeFormModal"
              class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-1 cursor-pointer"
            >
              <AppIcon name="close" class="w-4 h-4" />
            </button>
          </div>

          <form @submit.prevent="handleSubmitRencana(false)" class="space-y-4">
            <div>
              <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1.5">
                Tipe Customer
              </label>
              <div class="grid grid-cols-2 gap-3">
                <label
                  class="flex items-center gap-2 p-3 border rounded-xl cursor-pointer transition-all"
                  :class="
                    form.cust === 'Baru'
                      ? 'border-amber-500 bg-amber-50/50 dark:bg-amber-500/10 text-amber-900 dark:text-amber-300 font-semibold'
                      : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'
                  "
                >
                  <input type="radio" v-model="form.cust" value="Baru" class="text-amber-500 focus:ring-amber-400" />
                  <span class="text-xs">Customer Baru</span>
                </label>
                <label
                  class="flex items-center gap-2 p-3 border rounded-xl cursor-pointer transition-all"
                  :class="
                    form.cust === 'Lama'
                      ? 'border-amber-500 bg-amber-50/50 dark:bg-amber-500/10 text-amber-900 dark:text-amber-300 font-semibold'
                      : 'border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300'
                  "
                >
                  <input type="radio" v-model="form.cust" value="Lama" class="text-amber-500 focus:ring-amber-400" />
                  <span class="text-xs">Pelanggan Lama</span>
                </label>
              </div>
            </div>

            <template v-if="form.cust === 'Baru'">
              <div>
                <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                  {{ namaInputLabel }} <span class="text-rose-500">*</span>
                </label>
                <input
                  v-model="form.nm"
                  type="text"
                  placeholder="Masukkan nama lengkap customer"
                  class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100"
                  required
                />
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                  {{ hpInputLabel }} <span class="text-rose-500">*</span>
                </label>
                <input
                  v-model="form.hp"
                  type="text"
                  placeholder="08xxxxxxxxxx"
                  class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100"
                  required
                />
              </div>
              <div v-if="isSecurity">
                <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                  Alamat Domisili <span class="text-rose-500">*</span>
                </label>
                <textarea
                  v-model="form.alamat"
                  rows="2"
                  placeholder="Masukkan alamat domisili customer..."
                  class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100"
                  required
                />
              </div>
            </template>

            <template v-else>
              <div class="relative">
                <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                  Cari &amp; Pilih Customer Existing <span class="text-rose-500">*</span>
                </label>
                <div class="relative">
                  <input
                    v-model="customerSearchQuery"
                    type="text"
                    @focus="showCustomerDropdown = true"
                    @input="onCustomerSearchInput"
                    placeholder="Ketik nama atau no. HP customer..."
                    autocomplete="off"
                    class="w-full pl-9 pr-9 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all"
                  />
                  <AppIcon name="search" class="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
                  <button
                    v-if="customerSearchQuery || form.custlama"
                    type="button"
                    @click="clearSelectedCustomer"
                    aria-label="Hapus pilihan customer"
                    class="absolute right-2.5 top-1/2 -translate-y-1/2 p-1 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 cursor-pointer"
                  >
                    <AppIcon name="close" class="w-3.5 h-3.5" />
                  </button>
                </div>

                <div
                  v-if="showCustomerDropdown"
                  class="mt-1.5 max-h-48 overflow-y-auto rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 shadow-lg divide-y divide-slate-100 dark:divide-slate-800"
                >
                  <div v-if="isSearchingCustomers" class="px-3.5 py-2.5 text-xs text-slate-400 flex items-center gap-2">
                    <AppIcon name="loader" class="w-3.5 h-3.5 animate-spin text-amber-500" />
                    <span>Mencari customer...</span>
                  </div>
                  <div v-else-if="filteredCustomers.length === 0" class="px-3.5 py-2.5 text-xs text-slate-400">
                    Customer tidak ditemukan.
                  </div>
                  <button
                    v-else
                    v-for="c in filteredCustomers"
                    :key="c.id_customer"
                    type="button"
                    @click="selectExistingCustomer(c)"
                    class="w-full text-left px-3.5 py-2.5 text-xs hover:bg-amber-50/70 dark:hover:bg-amber-500/10 transition-colors flex items-center justify-between gap-2 cursor-pointer"
                    :class="String(form.custlama) === String(c.id_customer) ? 'bg-amber-50 dark:bg-amber-500/15 font-semibold text-amber-800 dark:text-amber-300' : 'text-slate-700 dark:text-slate-200'"
                  >
                    <span class="truncate">{{ c.nama }}</span>
                    <span v-if="c.hp" class="text-[11px] font-mono text-slate-400 shrink-0">{{ c.hp }}</span>
                  </button>
                </div>
              </div>
            </template>

            <div v-if="isSecurity" class="space-y-4 pt-1">
              <div>
                <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                  Tujuan <span class="text-rose-500">*</span>
                </label>
                <select
                  v-model="form.tujuan"
                  @change="onSecurityTujuanChange"
                  class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm font-medium text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all"
                  required
                >
                  <option value="">- Pilih Tujuan -</option>
                  <option v-for="tOpt in SECURITY_TUJUAN_OPTIONS" :key="tOpt.value" :value="tOpt.value">
                    {{ tOpt.label }}
                  </option>
                </select>
                <p v-if="isSecurityStopTujuan(form.tujuan)" class="mt-1.5 text-xs text-amber-700 dark:text-amber-300">
                  Tujuan Pelunasan berhenti di tahap Leads (tidak dilanjutkan ke SBG).
                </p>
              </div>

              <div>
                <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                  Status Customer <span class="text-rose-500">*</span>
                </label>
                <select
                  v-model="form.statusCustomer"
                  :disabled="isSecurityStatusLockedAktif(form.tujuan)"
                  class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm font-medium text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all disabled:bg-slate-100 dark:disabled:bg-slate-800/50 disabled:cursor-not-allowed"
                  required
                >
                  <option value="">- Pilih Status Customer -</option>
                  <option v-for="stOpt in SECURITY_STATUS_CUSTOMER_OPTIONS" :key="stOpt" :value="stOpt">
                    {{ stOpt }}
                  </option>
                </select>
              </div>
            </div>

            <div class="space-y-4 pt-1">
              <div>
                <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                  SOA <span class="text-rose-500">*</span>
                </label>
                <select
                  v-model="form.soa"
                  @change="onSoaChange"
                  :disabled="!isSecurity && USE_NEW_SOA_AKTIFITAS_CONFIG"
                  class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm font-medium text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all disabled:bg-slate-100 dark:disabled:bg-slate-800/50 disabled:cursor-not-allowed"
                  required
                >
                  <option value="">- Pilih SOA -</option>
                  <option
                    v-for="soaOpt in resolvedSoaList"
                    :key="soaOpt.id || soaOpt.code || soaOpt.name"
                    :value="String(soaOpt.id || soaOpt.code || soaOpt.name)"
                  >
                    {{ soaOpt.name || soaOpt.nm_ref_cust || soaOpt.code }}
                  </option>
                </select>
              </div>

              <div v-if="!isPelunasanSecurity">
                <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                  Aktifitas <span class="text-rose-500">*</span>
                </label>
                <select
                  v-model="form.aktifitas"
                  :disabled="!form.soa"
                  class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm font-medium text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all disabled:bg-slate-100 dark:disabled:bg-slate-800/50 disabled:cursor-not-allowed"
                  required
                >
                  <option value="">- Pilih Aktifitas -</option>
                  <option
                    v-for="aktOpt in availableAktifitasOptions"
                    :key="aktOpt.id || aktOpt.code || aktOpt.name"
                    :value="String(aktOpt.id || aktOpt.code || aktOpt.name)"
                  >
                    {{ aktOpt.name || aktOpt.nm_ref_cust || aktOpt.code }}
                  </option>
                </select>
              </div>

              <div v-if="!isSecurity && !USE_NEW_SOA_AKTIFITAS_CONFIG">
                <label class="block text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wider mb-1">
                  Jenis Aplikasi <span class="text-rose-500">*</span>
                </label>
                <select
                  v-model="form.jenisAplikasi"
                  :disabled="!form.soa"
                  class="w-full px-3.5 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-700 rounded-xl text-sm font-medium text-slate-800 dark:text-slate-100 focus:outline-none focus:border-amber-500 focus:ring-2 focus:ring-amber-200 dark:focus:ring-amber-500/20 transition-all disabled:bg-slate-100 dark:disabled:bg-slate-800/50 disabled:cursor-not-allowed"
                  required
                >
                  <option value="">- Pilih Jenis Aplikasi -</option>
                  <option
                    v-for="jenisOpt in availableJenisAplikasiOptions"
                    :key="jenisOpt.id || jenisOpt.code || jenisOpt.name"
                    :value="String(jenisOpt.id || jenisOpt.code || jenisOpt.name)"
                  >
                    {{ jenisOpt.name || jenisOpt.code }}
                  </option>
                </select>
              </div>
            </div>

            <div
              v-if="modalError"
              class="p-3 bg-rose-50 dark:bg-rose-500/15 border border-rose-200 dark:border-rose-500/30 rounded-xl text-xs text-rose-600 dark:text-rose-300"
            >
              {{ modalError }}
            </div>

            <div class="flex flex-wrap justify-end gap-2 pt-2">
              <button
                type="button"
                @click="closeFormModal"
                class="min-h-[44px] px-4 py-2.5 border border-slate-300 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 rounded-xl text-sm font-medium cursor-pointer"
              >
                Batal
              </button>
              <button
                type="submit"
                class="min-h-[44px] px-5 py-2.5 bg-amber-500 hover:bg-amber-600 text-white rounded-xl text-sm font-medium shadow-sm cursor-pointer"
                :disabled="isSubmitting"
              >
                <span v-if="isSubmitting">Menyimpan...</span>
                <span v-else>Simpan Rencana</span>
              </button>
              <button
                v-if="isSecurity && !isSecurityStopTujuan(form.tujuan)"
                type="button"
                @click="handleLockModalRencana"
                class="min-h-[44px] px-5 py-2.5 bg-emerald-600 hover:bg-emerald-700 text-white rounded-xl text-sm font-semibold shadow-sm inline-flex items-center gap-1.5 cursor-pointer"
                :disabled="isSubmitting"
              >
                <AppIcon name="lock" class="w-4 h-4" />
                <span>Kunci Data Leads</span>
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>
  </ClientOnly>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { useApi } from '~/composables/useApi'
import { useAlert } from '~/composables/useAlert'
import { useConfirm } from '~/composables/useConfirm'
import { getAktifitasOptions, getJenisAplikasiOptions } from '~/utils/soa'
import { useUserRole } from '~/composables/useUserRole'
import {
  USE_NEW_SOA_AKTIFITAS_CONFIG,
  SECURITY_TUJUAN_OPTIONS,
  SECURITY_STATUS_CUSTOMER_OPTIONS,
  isSecurityStopTujuan,
  isSecurityStatusLockedAktif,
  resolveSecurityStatusCustomer,
} from '~/utils/security'

const props = withDefaults(
  defineProps<{
    show: boolean
    existingCustomers?: any[]
    soaList?: any[]
    aktifitasList?: any[]
    jenisList?: any[]
    inquiries?: any[]
  }>(),
  {
    existingCustomers: () => [],
    soaList: () => [],
    aktifitasList: () => [],
    jenisList: () => [],
    inquiries: () => [],
  }
)

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
  (e: 'saved'): void
}>()

const { isSecurity } = useUserRole()
const { showAlert } = useAlert()
const { showConfirm } = useConfirm()

const isSubmitting = ref(false)
const modalError = ref('')
const localCustomers = ref<any[]>([])
const searchedCustomers = ref<any[]>([])
const customerSearchQuery = ref('')
const showCustomerDropdown = ref(false)
const isSearchingCustomers = ref(false)
let customerSearchTimer: ReturnType<typeof setTimeout> | null = null
const localSoaList = ref<any[]>([])
const localAktifitasList = ref<any[]>([])
const localJenisList = ref<any[]>([])

const form = reactive({
  cust: 'Baru',
  custlama: '',
  nm: '',
  hp: '',
  ket: '',
  aktiv: 1,
  soa: '',
  aktifitas: '',
  jenisAplikasi: '',
  alamat: '',
  tujuan: '',
  statusCustomer: '',
  assignedSales: '',
})

const namaInputLabel = computed(() => (isSecurity.value ? 'Nama Sesuai KTP' : 'Nama Lengkap'))
const hpInputLabel = computed(() => (isSecurity.value ? 'No. Telp' : 'No. Handphone / WA'))

const resolvedCustomers = computed(() =>
  props.existingCustomers.length > 0 ? props.existingCustomers : localCustomers.value
)

const filteredCustomers = computed(() => {
  const q = customerSearchQuery.value.trim().toLowerCase()
  if (q && searchedCustomers.value.length > 0) {
    return searchedCustomers.value
  }
  if (!q) return resolvedCustomers.value.slice(0, 20)
  return resolvedCustomers.value.filter(
    (c: any) =>
      String(c.nama || '').toLowerCase().includes(q) ||
      String(c.hp || '').toLowerCase().includes(q)
  )
})

const onCustomerSearchInput = () => {
  form.custlama = ''
  showCustomerDropdown.value = true
  const q = customerSearchQuery.value.trim()
  if (customerSearchTimer) clearTimeout(customerSearchTimer)
  if (!q) {
    searchedCustomers.value = []
    isSearchingCustomers.value = false
    return
  }
  isSearchingCustomers.value = true
  customerSearchTimer = setTimeout(async () => {
    try {
      const { data } = await useApi<any[]>('/customer/select', { params: { q } })
      if (Array.isArray(data)) {
        searchedCustomers.value = data.map((c: any) => ({
          id_customer: c.id,
          nama: c.text,
          hp: '',
        }))
      }
    } catch (e) {
      console.error('Failed to search customers:', e)
    } finally {
      isSearchingCustomers.value = false
    }
  }, 250)
}

const selectExistingCustomer = (c: any) => {
  form.custlama = String(c.id_customer)
  customerSearchQuery.value = c.hp ? `${c.nama} (${c.hp})` : String(c.nama || '')
  showCustomerDropdown.value = false
}

const clearSelectedCustomer = () => {
  form.custlama = ''
  customerSearchQuery.value = ''
  searchedCustomers.value = []
  showCustomerDropdown.value = true
}
const resolvedSoaList = computed(() => (props.soaList.length > 0 ? props.soaList : localSoaList.value))
const resolvedAktifitasList = computed(() =>
  props.aktifitasList.length > 0 ? props.aktifitasList : localAktifitasList.value
)
const resolvedJenisList = computed(() => (props.jenisList.length > 0 ? props.jenisList : localJenisList.value))

const availableAktifitasOptions = computed(() =>
  getAktifitasOptions(form.soa, resolvedAktifitasList.value, resolvedSoaList.value)
)
const availableJenisAplikasiOptions = computed(() =>
  getJenisAplikasiOptions(form.soa, resolvedJenisList.value, resolvedSoaList.value)
)

const isPelunasanSecurity = computed(() => isSecurity.value && isSecurityStopTujuan(form.tujuan))

const onSecurityTujuanChange = () => {
  form.statusCustomer = resolveSecurityStatusCustomer(form.tujuan, form.statusCustomer)
  if (isSecurityStopTujuan(form.tujuan)) {
    form.aktifitas = ''
  }
}

const onSoaChange = () => {
  form.aktifitas = ''
  form.jenisAplikasi = ''
}

const fetchOptionsIfNeeded = async () => {
  if (resolvedSoaList.value.length === 0) {
    try {
      const { data } = await useApi<any>('/master/soa-options')
      if (data) {
        if (Array.isArray(data.soa)) {
          localSoaList.value = data.soa.map((s: any) => ({
            id: s.id,
            code: s.code || s.kd_ref_cust,
            name: s.name || s.nm_ref_cust,
            application_source_id: s.application_source_id ?? null,
          }))
        }
        if (Array.isArray(data.aktifitas)) {
          localAktifitasList.value = data.aktifitas.map((a: any) => ({
            id: a.id,
            code: a.kd_ref_cust || a.code,
            name: a.nm_ref_cust || a.name,
            application_source_id: a.application_source_id ?? null,
          }))
        }
        if (Array.isArray(data.jenis_aplikasi)) {
          localJenisList.value = data.jenis_aplikasi.map((j: any) => ({
            id: j.id,
            code: j.code,
            name: j.name,
            application_source_id: j.application_source_id ?? null,
          }))
        }
      }
    } catch (e) {
      console.error('Failed to load dynamic SOA options:', e)
    }
  }

  if (resolvedCustomers.value.length === 0) {
    try {
      const { data } = await useApi('/customer/select')
      if (data && Array.isArray(data) && data.length > 0) {
        localCustomers.value = data.map((c: any) => ({
          id_customer: c.id,
          nama: c.text,
          hp: '',
        }))
      } else {
        const { data: inqData } = await useApi('/inquiry/filter', {
          params: { start: 0, length: 100 },
        })
        if (inqData && inqData.data) {
          const map = new Map()
          for (const item of inqData.data) {
            map.set(item.nama, {
              id_customer: item.id_customer || item.id_rencana,
              nama: item.nama,
              hp: item.id_sumbercust || 'Walk In',
            })
          }
          localCustomers.value = Array.from(map.values())
        }
      }
    } catch (e) {
      console.error('Failed to load existing customers:', e)
    }
  }
}

watch(
  () => props.show,
  async (isOpen) => {
    if (isOpen) {
      await fetchOptionsIfNeeded()
      if (!isSecurity.value && USE_NEW_SOA_AKTIFITAS_CONFIG && !form.soa) {
        const mktOpt = resolvedSoaList.value.find(
          (s: any) => String(s.name || s.nm_ref_cust || '').trim().toLowerCase() === 'marketing'
        )
        form.soa = mktOpt ? String(mktOpt.id || mktOpt.code || mktOpt.name) : ''
      }
    }
  }
)

const handleLockModalRencana = async () => {
  const confirmed = await showConfirm({
    title: 'Kunci Data Leads',
    message:
      'Setelah dikunci, data Leads ini tidak dapat diubah lagi. Silakan klik ikon checklist SBG pada daftar Inquiry untuk melanjutkan ke SBG. Lanjutkan?',
    confirmText: 'Ya, Kunci Data',
    cancelText: 'Batal',
    variant: 'warning',
  })
  if (!confirmed) return
  await handleSubmitRencana(true)
}

const handleSubmitRencana = async (lockToSales = false) => {
  isSubmitting.value = true
  modalError.value = ''

  if (isSecurity.value) {
    const missingAktifitas = !isPelunasanSecurity.value && !form.aktifitas
    if (!form.tujuan || !form.statusCustomer || !form.soa || missingAktifitas) {
      modalError.value = isPelunasanSecurity.value
        ? 'Silakan lengkapi Tujuan, Status Customer, dan SOA terlebih dahulu.'
        : 'Silakan lengkapi Tujuan, Status Customer, SOA, dan Aktifitas terlebih dahulu.'
      isSubmitting.value = false
      return
    }
    if (form.cust === 'Baru' && (!form.nm.trim() || !form.hp.trim() || !form.alamat.trim())) {
      modalError.value = 'Silakan lengkapi Nama Sesuai KTP, No. Telp, dan Alamat Domisili.'
      isSubmitting.value = false
      return
    }
  } else if (!form.soa || !form.aktifitas || (!USE_NEW_SOA_AKTIFITAS_CONFIG && !form.jenisAplikasi)) {
    modalError.value = USE_NEW_SOA_AKTIFITAS_CONFIG
      ? 'Silakan lengkapi pilihan SOA dan Aktifitas terlebih dahulu.'
      : 'Silakan lengkapi pilihan SOA, Aktifitas, dan Jenis Aplikasi terlebih dahulu.'
    isSubmitting.value = false
    return
  }

  if (form.cust === 'Lama' && !form.custlama) {
    modalError.value = 'Silakan cari dan pilih customer existing terlebih dahulu.'
    isSubmitting.value = false
    return
  }

  if (form.cust === 'Lama' && form.custlama && props.inquiries.length > 0) {
    const custId = Number(form.custlama)
    const existingCount = props.inquiries.filter(
      (i: any) =>
        Number(i.id_customer) === custId &&
        Number(i.id_hslaktiv) !== 6 &&
        Number(i.id_hslaktiv) !== 7 &&
        String(i.status || '').toLowerCase() !== 'batal' &&
        String(i.status || '').toLowerCase() !== 'sbg'
    ).length
    if (existingCount >= 2) {
      modalError.value =
        'Batas maksimal rencana / leads per customer hanya boleh 2. Customer ini sudah memiliki 2 rencana aktif.'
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
    jenis_aplikasi: USE_NEW_SOA_AKTIFITAS_CONFIG ? '' : form.jenisAplikasi,
  }

  if (isSecurity.value) {
    payload.jenis_aplikasi = ''
    payload.alamat = form.alamat
    payload.tujuan = form.tujuan
    payload.status_customer = resolveSecurityStatusCustomer(form.tujuan, form.statusCustomer)
    payload.assigned_sales = form.assignedSales || ''
    payload.is_locked = lockToSales === true
  }

  if (form.cust === 'Lama') {
    payload.custlama = Number(form.custlama)
  } else {
    payload.nm = form.nm
    payload.hp = form.hp
  }

  const { data, error } = await useApi<any>('/rencana/input', {
    method: 'POST',
    body: payload,
  })

  isSubmitting.value = false

  if (error) {
    modalError.value = typeof error === 'string' ? error : error.message || 'Gagal menyimpan rencana'
    showAlert(modalError.value, 'error')
    return
  }

  const isPelunasanSubmit = isSecurity.value && isSecurityStopTujuan(form.tujuan)

  if (isPelunasanSubmit) {
    showAlert('Data Pelunasan berhasil disimpan dan langsung masuk ke Performance Sales.', 'success')
  } else if (lockToSales === true) {
    showAlert('Data Leads berhasil dikunci. Silakan klik ikon checklist SBG pada daftar Inquiry.', 'success')
  } else {
    showAlert('Rencana Leads baru berhasil disimpan.', 'success')
  }

  emit('saved')
  closeFormModal()
  if (isPelunasanSubmit) {
    return
  }
  if (data?.id_rencana) {
    await navigateTo(`/input-rencana?id=${data.id_rencana}`)
  } else {
    await navigateTo('/inquiry')
  }
}

const closeFormModal = () => {
  emit('update:show', false)
  modalError.value = ''
  form.cust = 'Baru'
  form.custlama = ''
  customerSearchQuery.value = ''
  searchedCustomers.value = []
  showCustomerDropdown.value = false
  form.nm = ''
  form.hp = ''
  form.ket = ''
  form.soa = ''
  form.aktifitas = ''
  form.jenisAplikasi = ''
  form.alamat = ''
  form.tujuan = ''
  form.statusCustomer = ''
  form.assignedSales = ''
}
</script>
