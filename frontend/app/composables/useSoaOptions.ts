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

  const fetchDynamicSoaOptions = async () => {
    try {
      const { data } = await useApi<any>('/master/soa-options')
      if (!data) return

      if (Array.isArray(data.soa) && data.soa.length > 0) {
        dynamicSoaList.value = data.soa.map((s: any) => ({
          id: s.id,
          code: s.code || s.kd_ref_cust || '',
          name: s.name || s.nm_ref_cust || '',
          application_source_id: s.application_source_id ?? null,
        }))
      }
      if (Array.isArray(data.aktifitas) && data.aktifitas.length > 0) {
        dynamicAktifitasList.value = data.aktifitas.map((a: any) => ({
          id: a.id,
          code: a.kd_ref_cust || a.code || '',
          name: a.nm_ref_cust || a.name || '',
          application_source_id: a.application_source_id ?? null,
        }))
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
    const resolvedSoa = isLegacyRow ? '-' : parseSoaText(row.id_sumbercust, dynamicSoaList.value)
    const resolvedAkt = isLegacyRow
      ? parseAktifitasText(row.id_sumbercust, dynamicAktifitasList.value)
      : parseAktifitasText(rawAkt, dynamicAktifitasList.value)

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
    fetchDynamicSoaOptions,
    resolveInquirySourceFields,
  }
}
