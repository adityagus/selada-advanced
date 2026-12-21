import { ref } from 'vue'
import { useApi } from '~/composables/useApi'
import { parseSoaText, parseAktifitasText, parseJenisAplikasiText } from '~/utils/soa'
import { getRencanaDetails } from '~/utils/rencanaDetails'

export interface SoaOptionItem {
  id?: number | string
  code: string
  name: string
  application_source_id?: number | null
}

/**
 * Reusable composable to load and resolve SOA, Aktifitas, and Jenis Aplikasi options.
 */
export function useSoaOptions() {
  const dynamicSoaList = ref<SoaOptionItem[]>([])
  const dynamicAktifitasList = ref<SoaOptionItem[]>([])
  const dynamicJenisList = ref<SoaOptionItem[]>([])
  const allSoaList = ref<SoaOptionItem[]>([])
  const allAktifitasList = ref<SoaOptionItem[]>([])

  const mapSoaItem = (s: any): SoaOptionItem => ({
    id: s.id,
    code: s.code || s.kd_ref_cust || '',
    name: s.name || s.nm_ref_cust || '',
    application_source_id: s.application_source_id ?? null,
  })

  const mapAktItem = (a: any): SoaOptionItem => ({
    id: a.id,
    code: a.kd_ref_cust || a.code || '',
    name: a.nm_ref_cust || a.name || '',
    application_source_id: a.application_source_id ?? null,
  })

  const fetchDynamicSoaOptions = async () => {
    try {
      const { data } = await useApi<any>('/master/soa-options')
      if (!data) return

      if (Array.isArray(data.soa) && data.soa.length > 0) {
        dynamicSoaList.value = data.soa.map(mapSoaItem)
      }
      if (Array.isArray(data.soa_all) && data.soa_all.length > 0) {
        allSoaList.value = data.soa_all.map(mapSoaItem)
      } else {
        allSoaList.value = dynamicSoaList.value
      }

      if (Array.isArray(data.aktifitas) && data.aktifitas.length > 0) {
        dynamicAktifitasList.value = data.aktifitas.map(mapAktItem)
      }
      if (Array.isArray(data.aktifitas_all) && data.aktifitas_all.length > 0) {
        allAktifitasList.value = data.aktifitas_all.map(mapAktItem)
      } else {
        allAktifitasList.value = dynamicAktifitasList.value
      }

      if (Array.isArray(data.jenis_aplikasi) && data.jenis_aplikasi.length > 0) {
        dynamicJenisList.value = data.jenis_aplikasi.map((j: any) => ({
          id: j.id,
          code: j.code || '',
          name: j.name || '',
          application_source_id: j.application_source_id ?? null,
        }))
      }
    } catch (e) {
      console.error('Failed to load dynamic SOA options:', e)
    }
  }

  const resolveInquirySourceFields = (row: any) => {
    const details = getRencanaDetails(row)
    const rawAkt =
      details.aktifitas && details.aktifitas !== '-'
        ? details.aktifitas
        : row.aktivitas && row.aktivitas !== '-'
          ? row.aktivitas
          : ''
    const rawJenis =
      details.jenis_aplikasi && details.jenis_aplikasi !== '-'
        ? details.jenis_aplikasi
        : row.jenis && row.jenis !== '-'
          ? row.jenis
          : ''
    const isLegacyRow = !rawAkt && !rawJenis
    const soaLookupList = allSoaList.value.length > 0 ? allSoaList.value : dynamicSoaList.value
    const aktLookupList = allAktifitasList.value.length > 0 ? allAktifitasList.value : dynamicAktifitasList.value
    let resolvedSoa = isLegacyRow ? '-' : parseSoaText(row.id_sumbercust, soaLookupList)
    if (!isLegacyRow && resolvedSoa === String(row.id_sumbercust || '').trim() && /^\d+$/.test(resolvedSoa)) {
      resolvedSoa = parseAktifitasText(row.id_sumbercust, aktLookupList)
    }
    let resolvedAkt = isLegacyRow
      ? parseAktifitasText(row.id_sumbercust, aktLookupList)
      : parseAktifitasText(rawAkt, aktLookupList)
    if (!isLegacyRow && resolvedAkt === String(rawAkt || '').trim() && /^\d+$/.test(resolvedAkt)) {
      resolvedAkt = parseSoaText(rawAkt, soaLookupList)
    }

    return {
      details,
      source: resolvedSoa,
      aktivitas: resolvedAkt,
      jenis_aplikasi: parseJenisAplikasiText(rawJenis, dynamicJenisList.value),
    }
  }

  return {
    dynamicSoaList,
    dynamicAktifitasList,
    dynamicJenisList,
    allSoaList,
    allAktifitasList,
    fetchDynamicSoaOptions,
    resolveInquirySourceFields,
  }
}
