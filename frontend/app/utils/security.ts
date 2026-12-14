export const SECURITY_TUJUAN_OPTIONS = [
  { value: 'Pelunasan', label: 'Pelunasan', stopsWorkflow: true, locksStatusAktif: true },
  { value: 'Pengajuan Barang (new/ado/reo)', label: 'Pengajuan Barang (new/ado/reo)', stopsWorkflow: false, locksStatusAktif: false },
  { value: 'Perpanjangan Barang (exo)', label: 'Perpanjangan Barang (exo)', stopsWorkflow: false, locksStatusAktif: true },
] as const

export const SECURITY_SOA_OPTIONS = ['Marketing', 'Walk in'] as const

export const SECURITY_AKTIFITAS_BY_SOA: Record<string, readonly string[]> = {
  Marketing: [
    'Event',
    'Direct Selling',
    'Take Over',
    'Pick up services',
    'Member Get Member (MGM)',
    'Agent Community',
    'Ads / Sosial Media',
  ],
  'Walk in': [
    'CRM',
    'Ads / Sosial Media (website, Instagram, facebok, dll)',
    'Member Get Member (MGM)',
    'Agent Community',
  ],
}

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

export function getSecurityAktifitasOptions(soa?: string | null): readonly string[] {
  const normalized = String(soa || '').trim().toLowerCase()
  if (normalized === 'marketing') return SECURITY_AKTIFITAS_BY_SOA.Marketing || []
  if (normalized === 'walk in' || normalized === 'walkin' || normalized === 'walk-in') {
    return SECURITY_AKTIFITAS_BY_SOA['Walk in'] || []
  }
  return []
}

export function resolveSecuritySoaValue(soa?: string | null): string {
  const raw = String(soa || '').trim()
  if (!raw) return ''
  const lower = raw.toLowerCase()
  if (lower === 'marketing') return 'Marketing'
  if (lower === 'walk in' || lower === 'walkin' || lower === 'walk-in') return 'Walk in'
  return raw
}

export function resolveSecurityAktifitasValue(soa?: string | null, aktifitas?: string | null): string {
  const raw = String(aktifitas || '').trim()
  if (!raw) return ''
  const lower = raw.toLowerCase()
  const options = getSecurityAktifitasOptions(soa)
  const matched = options.find((opt) => opt.toLowerCase() === lower)
  return matched || raw
}
