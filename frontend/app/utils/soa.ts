export interface MasterItem {
  id: number
  code: string
  name: string
  application_source_id?: number | null
}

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

<<<<<<< Updated upstream
function parseLabel(val: unknown, dynamicList: MasterItem[] | undefined, defaults: MasterItem[]): string {
  if (val === undefined || val === null || val === '' || val === '-') return '-'
  const list = dynamicList && dynamicList.length > 0 ? [...dynamicList, ...defaults] : defaults
=======
function parseLabel(val: unknown, dynamicList: MasterItem[] | undefined): string {
  if (val === undefined || val === null || val === '' || val === '-') return '-'
  const list = dynamicList && dynamicList.length > 0 ? dynamicList : []
>>>>>>> Stashed changes
  const match = findMatchingItem(val, list)
  if (match) return match.name
  const candidates = extractCandidates(val)
  return candidates[candidates.length - 1] || '-'
}

export function parseSoaText(val: unknown, dynamicList?: MasterItem[]): string {
<<<<<<< Updated upstream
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
=======
  return parseLabel(val, dynamicList)
}

export function parseAktifitasText(val: unknown, dynamicList?: MasterItem[]): string {
  return parseLabel(val, dynamicList)
}

export function parseJenisAplikasiText(val: unknown, dynamicList?: MasterItem[]): string {
  return parseLabel(val, dynamicList)
}

function filterBySelectedSoa(
  soa: string | undefined,
  dynamicList: MasterItem[] | undefined,
  soaList: MasterItem[] | undefined
): MasterItem[] {
  if (!soa || !dynamicList || dynamicList.length === 0) return []

  const hasSoaRelation = dynamicList.some(
    item => item.application_source_id !== undefined && item.application_source_id !== null
  )
  if (!hasSoaRelation) return dynamicList

  const matchedSoa = soaList && soaList.length > 0 ? findMatchingItem(soa, soaList) : undefined
  const targetSoaId = matchedSoa
    ? String(matchedSoa.application_source_id ?? matchedSoa.id)
    : String(soa).trim()

  return dynamicList.filter(
    item =>
      item.application_source_id === undefined ||
      item.application_source_id === null ||
      String(item.application_source_id) === targetSoaId
  )
}

export function getAktifitasOptions(
  soa?: string,
  dynamicList?: MasterItem[],
  soaList?: MasterItem[]
): MasterItem[] {
  return filterBySelectedSoa(soa, dynamicList, soaList)
}

export function getJenisAplikasiOptions(
  soa?: string,
  dynamicList?: MasterItem[],
  soaList?: MasterItem[]
): MasterItem[] {
  return filterBySelectedSoa(soa, dynamicList, soaList)
>>>>>>> Stashed changes
}
