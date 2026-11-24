export interface MasterItem {
  id: number
  code: string
  name: string
}

// Default fallback items when db_gadaimulia master options are unavailable.
export const DEFAULT_SOA_ITEMS: MasterItem[] = [
  { id: 6, code: '02', name: 'MARKETING' },
  { id: 8, code: '04', name: 'WALK IN' },
  { id: 11, code: 'CRM', name: 'CRM' },
  { id: 12, code: 'MITRA-BISNIS', name: 'MITRA BISNIS' },
  { id: 13, code: 'MITRA-PERORAANGAN', name: 'MITRA PERORANGAN' },
  { id: 10, code: 'CGC', name: 'CGC' }
]

export const DEFAULT_AKTIFITAS_ITEMS: MasterItem[] = [
  { id: 1, code: '2', name: 'MEDIA SOSIAL' },
  { id: 3, code: '7', name: 'PRESENTASI' },
  { id: 13, code: 'FACEBOOK', name: 'FACEBOOK' },
  { id: 6, code: '11', name: 'IVENT INTERNAL' },
  { id: 4, code: '9', name: 'CRM' },
  { id: 5, code: '10', name: 'KANVASING/DIRECT SELLING' }
]

export const DEFAULT_JENIS_APLIKASI_ITEMS: MasterItem[] = [
  { id: 9, code: 'TO', name: 'TAKE OVER' },
  { id: 7, code: '01', name: 'PICKUP' },
  { id: 8, code: '02', name: 'WALK IN' }
]

export const SOA_LIST = DEFAULT_SOA_ITEMS.map(i => i.name)

function extractCandidates(val: unknown): string[] {
  if (val === undefined || val === null || val === '') return []
  if (typeof val === 'object') {
    const obj = val as Record<string, unknown>
    return [obj.id, obj.code, obj.kd_ref_cust, obj.name, obj.nm_ref_cust]
      .map(v => (v === undefined || v === null ? '' : String(v).trim()))
      .filter(Boolean)
  }

  const str = String(val).trim()
  if (!str) return []

  if (str.startsWith('{') && str.endsWith('}')) {
    try {
      const parsed = JSON.parse(str) as Record<string, unknown>
      return extractCandidates(parsed)
    } catch {
      return [str]
    }
  }

  return [str]
}

function findMatchingItem(val: unknown, list: MasterItem[]): MasterItem | undefined {
  const candidates = extractCandidates(val)
  for (const cand of candidates) {
    const lower = cand.toLowerCase()
    const match = list.find(item =>
      String(item.id).toLowerCase() === lower ||
      item.code.toLowerCase() === lower ||
      item.name.toLowerCase() === lower
    )
    if (match) return match
  }
  return undefined
}

export function resolveOptionValue(
  val: unknown,
  primaryList?: MasterItem[],
  fallbackList: MasterItem[] = []
): string {
  const candidates = extractCandidates(val)
  if (candidates.length === 0) return ''

  const activeList = primaryList && primaryList.length > 0 ? primaryList : fallbackList
  const directMatch = findMatchingItem(val, activeList)
  if (directMatch) {
    return String(directMatch.id ?? directMatch.code ?? directMatch.name)
  }

  if (fallbackList.length > 0 && activeList !== fallbackList) {
    const fbMatch = findMatchingItem(val, fallbackList)
    if (fbMatch) {
      const crossMatch = findMatchingItem(fbMatch, activeList)
      const resolved = crossMatch ?? fbMatch
      return String(resolved.id ?? resolved.code ?? resolved.name)
    }
  }

  return candidates[0] || ''
}

function parseLabel(val: unknown, dynamicList: MasterItem[] | undefined, defaults: MasterItem[]): string {
  if (val === undefined || val === null || val === '' || val === '-') return '-'
  const list = dynamicList && dynamicList.length > 0 ? [...dynamicList, ...defaults] : defaults
  const match = findMatchingItem(val, list)
  if (match) return match.name
  const candidates = extractCandidates(val)
  return candidates[candidates.length - 1] || '-'
}

export function parseSoaText(val: unknown, dynamicList?: MasterItem[]): string {
  return parseLabel(val, dynamicList, DEFAULT_SOA_ITEMS)
}

export function parseAktifitasText(val: unknown, dynamicList?: MasterItem[]): string {
  return parseLabel(val, dynamicList, DEFAULT_AKTIFITAS_ITEMS)
}

export function parseJenisAplikasiText(val: unknown, dynamicList?: MasterItem[]): string {
  return parseLabel(val, dynamicList, DEFAULT_JENIS_APLIKASI_ITEMS)
}

export function getAktifitasOptions(_soa?: string, dynamicList?: MasterItem[]): MasterItem[] {
  return dynamicList && dynamicList.length > 0 ? dynamicList : DEFAULT_AKTIFITAS_ITEMS
}

export function getJenisAplikasiOptions(_soa?: string, dynamicList?: MasterItem[]): MasterItem[] {
  return dynamicList && dynamicList.length > 0 ? dynamicList : DEFAULT_JENIS_APLIKASI_ITEMS
}
