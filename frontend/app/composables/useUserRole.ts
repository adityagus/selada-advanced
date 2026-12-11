import { computed, onMounted } from 'vue'
import { useProfile } from '~/composables/useProfile'
import { isSecurityJabatan } from '~/utils/security'

export function useUserRole() {
  const jabatanNameCookie = useCookie<string>('user_jabatan_name')
  const jabatanIdCookie = useCookie<string>('user_jabatan_id')
  const authTokenCookie = useCookie<string>('auth_token')
  const { profile, isLoading, fetchProfile } = useProfile()

  if (import.meta.client) {
    onMounted(() => {
      if (!profile.value && !isLoading.value && authTokenCookie.value) {
        fetchProfile()
      }
    })
  }

  const nmJabatan = computed(() => {
    return (profile.value?.nm_jabatan || jabatanNameCookie.value || '').trim()
  })

  const idJabatan = computed(() => {
    return Number(profile.value?.id_jabatan || jabatanIdCookie.value || 0)
  })

  const isSecurity = computed(() => isSecurityJabatan(nmJabatan.value))

  return {
    nmJabatan,
    idJabatan,
    isSecurity,
  }
}
