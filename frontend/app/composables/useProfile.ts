import { useState, useRuntimeConfig, useCookie } from '#app'
import { useQueryClient } from '@tanstack/vue-query'
import { useApi } from '~/composables/useApi'
import { compressImage } from '~/utils/imageStorage'

export interface UserProfileData {
  username: string
  nama: string
  display_name: string
  cabang: string
  branch_name: string
  id_jabatan?: number
  nm_jabatan?: string
  fk_user: string
  employee_id?: number | null
  phone: string
  bio: string
  avatar_url: string
  updated_at?: string
}

function dataUrlToBlob(dataUrl: string): Blob {
  const parts = dataUrl.split(',')
  const mimeMatch = parts[0]?.match(/:(.*?);/)
  const mime = mimeMatch ? mimeMatch[1] : 'image/jpeg'
  const byteString = atob(parts[1] || '')
  const ab = new ArrayBuffer(byteString.length)
  const ia = new Uint8Array(ab)
  for (let i = 0; i < byteString.length; i++) {
    ia[i] = byteString.charCodeAt(i)
  }
  return new Blob([ab], { type: mime })
}

export function useProfile() {
  const profile = useState<UserProfileData | null>('selada_user_profile', () => null)
  const isLoading = useState<boolean>('selada_user_profile_loading', () => false)
  const queryClient = useQueryClient()

  const fetchProfile = async (force = false) => {
    if (profile.value && !force) return profile.value
    isLoading.value = true
    try {
      const { data } = await useApi<UserProfileData>('/profile/me')
      if (data) {
        profile.value = data
        if (data.nm_jabatan) {
          useCookie('user_jabatan_name').value = data.nm_jabatan
        }
        if (data.id_jabatan) {
          useCookie('user_jabatan_id').value = String(data.id_jabatan)
        }
      }
      return data
    } finally {
      isLoading.value = false
    }
  }

  const updateProfile = async (payload: { display_name: string; phone: string; bio: string }) => {
    const { data, error } = await useApi<any>('/profile/me', {
      method: 'PUT',
      body: payload
    })
    if (error || !data) {
      throw new Error(error || 'Gagal menyimpan perubahan profil')
    }
    if (profile.value) {
      profile.value = {
        ...profile.value,
        display_name: data?.display_name ?? payload.display_name,
        phone: data?.phone ?? payload.phone,
        bio: data?.bio ?? payload.bio,
        updated_at: data?.updated_at
      }
    }
    return data
  }

  const uploadAvatar = async (file: File) => {
    const compressedDataUrl = await compressImage(file, 320, 320, 0.85)
    const blob = dataUrlToBlob(compressedDataUrl)
    const formData = new FormData()
    formData.append('avatar', blob, 'avatar.jpg')

    const config = useRuntimeConfig()
    const apiBase = (config.public?.apiBase as string) || '/api'
    const token = useCookie('auth_token').value

    const response = await fetch(`${apiBase}/profile/avatar`, {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : undefined,
      body: formData
    })

    const result = await response.json()
    if (!response.ok) {
      throw new Error(result?.error || 'Gagal mengunggah foto profil')
    }

    if (profile.value) {
      profile.value = {
        ...profile.value,
        avatar_url: result.avatar_url || ''
      }
    } else {
      await fetchProfile(true)
    }

    queryClient.invalidateQueries({ queryKey: ['dashboard'] })
    return result
  }

  const deleteAvatar = async () => {
    const { data } = await useApi<any>('/profile/avatar', { method: 'DELETE' })
    if (profile.value) {
      profile.value = {
        ...profile.value,
        avatar_url: ''
      }
    }
    queryClient.invalidateQueries({ queryKey: ['dashboard'] })
    return data
  }

  return {
    profile,
    isLoading,
    fetchProfile,
    updateProfile,
    uploadAvatar,
    deleteAvatar
  }
}
