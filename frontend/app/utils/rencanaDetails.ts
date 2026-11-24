// Older records stored source metadata and progress notes in ket_rencana.
// New records keep the item description in ket_rencana and notes in ket_aktivitas.
const LEGACY_NOTE = /^(\[SOA:|Update progress status:|\[Hot Prospect\]|\[Leads\]|\[Prospect\]|\[SBG\])/

function toPlainValue(val: unknown): string {
  if (val === undefined || val === null) return ''
  if (typeof val === 'object') {
    const obj = val as Record<string, unknown>
    const scalar = obj.id ?? obj.code ?? obj.kd_ref_cust ?? obj.name ?? obj.nm_ref_cust
    return scalar !== undefined && scalar !== null ? String(scalar).trim() : ''
  }

  const str = String(val).trim()
  if (!str) return ''

  if (str.startsWith('{') && str.endsWith('}')) {
    try {
      const parsed = JSON.parse(str) as Record<string, unknown>
      const scalar = parsed.id ?? parsed.code ?? parsed.kd_ref_cust ?? parsed.name ?? parsed.nm_ref_cust
      return scalar !== undefined && scalar !== null ? String(scalar).trim() : ''
    } catch {
      return str
    }
  }

  return str
}

export function getRencanaDetails(item: Record<string, any>) {
  if (!item) {
    return {
      keterangan_aktivitas: '',
      soa: '',
      aktifitas: '',
      jenis_aplikasi: '',
      keterangan_barang: '',
    }
  }

  const note = String(item.ket_aktivitas || item.ket_rencana || '')
  const header = note.match(/^\[SOA: ([^\]]+)\]/)?.[1] || ''
  const metadata = Object.fromEntries(header.split(' | ').map((part) => {
    const separator = part.indexOf(': ')
    return separator < 0 ? ['SOA', part] : [part.slice(0, separator), part.slice(separator + 2)]
  }))

  const description = String(item.ket_rencana || '').trim()
  const isLegacyNote = LEGACY_NOTE.test(description)
  const rawKetAktivitas = String(item.ket_aktivitas || '').trim()
  const fallbackNote = isLegacyNote ? description : ''

  return {
    keterangan_aktivitas: (rawKetAktivitas || fallbackNote).replace(/^\[SOA: [^\]]+\]\s*/, ''),
    soa: toPlainValue(item.soa || item.SOA || metadata.SOA || item.id_sumbercust),
    aktifitas: toPlainValue(item.aktifitas || item.aktivitas || item.id_aktivitas || metadata.Aktifitas),
    jenis_aplikasi: toPlainValue(item.jenis_aplikasi || item.jenisAplikasi || item.jenis || item.id_jenis || metadata.Jenis),
    keterangan_barang: isLegacyNote ? '' : String(item.keterangan_barang ?? description),
  }
}
