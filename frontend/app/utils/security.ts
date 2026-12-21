/**
 * Feature Flag: gunakan konfigurasi SOA & Aktifitas baru dari DB (master.application_sources & master.reference_sources).
 * - Security: memilih SOA aktif dari DB dan Aktifitas terfilter sesuai SOA.
 * - Sales: SOA default & disabled ke 'Marketing' dari DB, dan Jenis Aplikasi disembunyikan.
 * Ubah ke `false` jika ingin menampilkan kembali field Jenis Aplikasi & mengizinkan Sales memilih SOA bebas.
 */
export const USE_NEW_SOA_AKTIFITAS_CONFIG = true

/**
 * Feature Flag: pada Hot Prospect Elektronik, pilih Jenis Barang terlebih dahulu sebelum memilih Barang.
 * Ubah ke `false` (atau comment blok terkait) jika ingin kembali langsung memilih Barang.
 */
export const ENABLE_ELEKTRONIK_JENIS_BARANG_FIRST = true

export const SECURITY_TUJUAN_OPTIONS = [
  { value: 'Pelunasan', label: 'Pelunasan', stopsWorkflow: true, locksStatusAktif: true },
  { value: 'Pengajuan Barang (new/ado/reo)', label: 'Pengajuan Barang (new/ado/reo)', stopsWorkflow: false, locksStatusAktif: false },
  { value: 'Perpanjangan Barang (exo)', label: 'Perpanjangan Barang (exo)', stopsWorkflow: false, locksStatusAktif: true },
] as const

export const SECURITY_STATUS_CUSTOMER_OPTIONS = ['Aktif', 'Baru'] as const

export function isSecurityJabatan(nmJabatan?: string | null): boolean {
  const normalized = String(nmJabatan || '').trim().toLowerCase()
  return normalized.includes('security') || normalized.includes('satpam')
}

export function isSecurityStopTujuan(tujuan?: string | null): boolean {
  return String(tujuan || '').trim().toLowerCase().includes('pelunasan')
}

export function isSecurityStatusLockedAktif(tujuan?: string | null): boolean {
  const normalized = String(tujuan || '').trim().toLowerCase()
  return normalized.includes('pelunasan') || normalized.includes('perpanjang')
}

export function resolveSecurityStatusCustomer(tujuan?: string | null, currentStatus?: string | null): string {
  if (isSecurityStatusLockedAktif(tujuan)) {
    return 'Aktif'
  }
  const s = String(currentStatus || '').trim()
  return s === 'Aktif' || s === 'Baru' ? s : ''
}
