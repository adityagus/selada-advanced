<template>
  <div class="max-w-3xl mx-auto space-y-6">
    <!-- Page Header -->
    <div class="flex items-center justify-between gap-3">
      <div>
        <h1 class="text-xl sm:text-2xl font-extrabold text-slate-900 dark:text-white tracking-tight">
          Profil Saya
        </h1>
        <p class="text-xs sm:text-sm text-slate-500 dark:text-slate-400 mt-0.5">
          Kelola foto profil dan informasi akun yang tampil di Leaderboard Selada.
        </p>
      </div>
      <NuxtLink
        to="/dashboard"
        class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-semibold bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-700 transition-colors"
      >
        <AppIcon name="arrow-left" class="w-3.5 h-3.5" />
        <span>Kembali</span>
      </NuxtLink>
    </div>

    <!-- Alert Banner -->
    <div
      v-if="feedbackMsg"
      class="px-4 py-3 rounded-xl border text-xs font-medium flex items-center justify-between gap-3"
      :class="
        feedbackType === 'error'
          ? 'bg-rose-50 dark:bg-rose-950/40 border-rose-200 dark:border-rose-800 text-rose-700 dark:text-rose-300'
          : 'bg-emerald-50 dark:bg-emerald-950/40 border-emerald-200 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300'
      "
    >
      <span>{{ feedbackMsg }}</span>
      <button type="button" @click="feedbackMsg = ''" class="opacity-70 hover:opacity-100">
        <AppIcon name="close" class="w-4 h-4" />
      </button>
    </div>

    <!-- Avatar Upload Card -->
    <section class="bg-white dark:bg-[#111827] border border-slate-200/80 dark:border-slate-800 rounded-2xl p-5 sm:p-6 shadow-xs">
      <div class="flex flex-col sm:flex-row items-center gap-5">
        <div class="relative">
          <UserAvatar
            :src="profile?.avatar_url"
            :name="profile?.display_name || profile?.nama || userName"
            size="xl"
            ring-class="ring-4 ring-amber-500/20"
          />
          <div
            v-if="isUploadingAvatar"
            class="absolute inset-0 rounded-full bg-slate-900/60 flex items-center justify-center"
          >
            <AppIcon name="loader" class="w-6 h-6 text-amber-400 animate-spin" />
          </div>
        </div>

        <div class="flex-1 text-center sm:text-left space-y-2">
          <div>
            <h2 class="text-base font-bold text-slate-900 dark:text-white">
              {{ profile?.display_name || profile?.nama || userName || 'Pengguna Selada' }}
            </h2>
            <p class="text-xs text-slate-500 dark:text-slate-400">
              @{{ profile?.username || '-' }} • {{ profile?.branch_name || profile?.cabang || '-' }}
            </p>
          </div>

          <p class="text-[11px] text-slate-500 dark:text-slate-400">
            Foto profil ini akan ditampilkan di Leaderboard Performa Sales, Navbar, dan Sidebar. Format JPG, PNG, atau WebP (maks. 2MB).
          </p>

          <div class="flex flex-wrap items-center justify-center sm:justify-start gap-2.5 pt-1">
            <input
              ref="fileInputRef"
              type="file"
              accept="image/jpeg,image/png,image/webp"
              class="hidden"
              @change="handleFileSelect"
            />
            <button
              type="button"
              :disabled="isUploadingAvatar"
              @click="fileInputRef?.click()"
              class="min-h-[40px] px-4 py-2 rounded-xl bg-amber-500 hover:bg-amber-600 text-white text-xs font-semibold shadow-xs transition-colors inline-flex items-center gap-2 disabled:opacity-50 cursor-pointer"
            >
              <AppIcon name="camera" class="w-4 h-4" />
              <span>{{ profile?.avatar_url ? 'Ganti Foto Profil' : 'Upload Foto Profil' }}</span>
            </button>

            <button
              v-if="profile?.avatar_url"
              type="button"
              :disabled="isUploadingAvatar"
              @click="handleRemoveAvatar"
              class="min-h-[40px] px-3.5 py-2 rounded-xl bg-rose-50 dark:bg-rose-950/30 hover:bg-rose-100 dark:hover:bg-rose-950/60 text-rose-600 dark:text-rose-400 border border-rose-200 dark:border-rose-800/60 text-xs font-semibold transition-colors inline-flex items-center gap-1.5 disabled:opacity-50 cursor-pointer"
            >
              <AppIcon name="trash" class="w-3.5 h-3.5" />
              <span>Hapus Foto</span>
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- Profile Details Form -->
    <section class="bg-white dark:bg-[#111827] border border-slate-200/80 dark:border-slate-800 rounded-2xl p-5 sm:p-6 shadow-xs">
      <h3 class="text-sm font-bold text-slate-900 dark:text-white mb-4">
        Informasi Profil
      </h3>

      <form @submit.prevent="handleSaveProfile" class="space-y-4">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-semibold text-slate-600 dark:text-slate-400 mb-1.5">
              Username
            </label>
            <input
              type="text"
              :value="profile?.username || ''"
              disabled
              class="w-full px-3.5 py-2.5 rounded-xl bg-slate-100 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs text-slate-500 dark:text-slate-400 cursor-not-allowed"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-slate-600 dark:text-slate-400 mb-1.5">
              Cabang
            </label>
            <input
              type="text"
              :value="profile?.branch_name || profile?.cabang || '-'"
              disabled
              class="w-full px-3.5 py-2.5 rounded-xl bg-slate-100 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs text-slate-500 dark:text-slate-400 cursor-not-allowed"
            />
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="profile-display-name" class="block text-xs font-semibold text-slate-600 dark:text-slate-400 mb-1.5">
              Nama Lengkap
            </label>
            <input
              id="profile-display-name"
              :value="profile?.nama || profile?.display_name || userName || ''"
              type="text"
              disabled
              class="w-full px-3.5 py-2.5 rounded-xl bg-slate-100 dark:bg-slate-800/70 border border-slate-200 dark:border-slate-700 text-xs text-slate-500 dark:text-slate-400 cursor-not-allowed"
            />
          </div>

          <div>
            <label for="profile-phone" class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
              No. WhatsApp / HP
            </label>
            <input
              id="profile-phone"
              v-model="form.phone"
              type="text"
              placeholder="08xxxxxxxxxx"
              class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:outline-none focus:border-amber-500 transition-colors"
            />
          </div>
        </div>

        <div>
          <label for="profile-bio" class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">
            Bio / Moto Sales
          </label>
          <textarea
            id="profile-bio"
            v-model="form.bio"
            rows="2"
            maxlength="255"
            placeholder="Contoh: Fokus closing & pelayanan terbaik!"
            class="w-full px-3.5 py-2.5 rounded-xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:outline-none focus:border-amber-500 transition-colors resize-none"
          />
        </div>

        <div class="flex justify-end pt-2">
          <button
            type="submit"
            :disabled="isSavingProfile"
            class="min-h-[42px] px-5 py-2.5 rounded-xl bg-slate-900 dark:bg-amber-500 hover:bg-slate-800 dark:hover:bg-amber-600 text-white text-xs font-semibold shadow-xs transition-colors inline-flex items-center gap-2 disabled:opacity-50 cursor-pointer"
          >
            <AppIcon v-if="isSavingProfile" name="loader" class="w-4 h-4 animate-spin" />
            <span>{{ isSavingProfile ? 'Menyimpan...' : 'Simpan Perubahan' }}</span>
          </button>
        </div>
      </form>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useCookie } from '#app'
import { useProfile } from '~/composables/useProfile'
import UserAvatar from '~/components/UserAvatar.vue'

const userName = useCookie('user_name')
const { profile, fetchProfile, updateProfile, uploadAvatar, deleteAvatar } = useProfile()

const fileInputRef = ref<HTMLInputElement | null>(null)
const isUploadingAvatar = ref(false)
const isSavingProfile = ref(false)
const feedbackMsg = ref('')
const feedbackType = ref<'success' | 'error'>('success')

const form = reactive({
  display_name: '',
  phone: '',
  bio: ''
})

const showFeedback = (msg: string, type: 'success' | 'error' = 'success') => {
  feedbackMsg.value = msg
  feedbackType.value = type
}

onMounted(async () => {
  try {
    const data = await fetchProfile(true)
    if (data) {
      form.display_name = data.display_name || data.nama || ''
      form.phone = data.phone || ''
      form.bio = data.bio || ''
    }
  } catch {
    showFeedback('Gagal memuat data profil', 'error')
  }
})

const handleFileSelect = async (event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  isUploadingAvatar.value = true
  try {
    await uploadAvatar(file)
    showFeedback('Foto profil berhasil diperbarui dan akan tampil di Leaderboard!', 'success')
  } catch (err: any) {
    showFeedback(err?.message || 'Gagal mengunggah foto profil', 'error')
  } finally {
    isUploadingAvatar.value = false
    input.value = ''
  }
}

const handleRemoveAvatar = async () => {
  isUploadingAvatar.value = true
  try {
    await deleteAvatar()
    showFeedback('Foto profil berhasil dihapus.', 'success')
  } catch (err: any) {
    showFeedback(err?.message || 'Gagal menghapus foto profil', 'error')
  } finally {
    isUploadingAvatar.value = false
  }
}

const handleSaveProfile = async () => {
  isSavingProfile.value = true
  try {
    await updateProfile({
      display_name: form.display_name,
      phone: form.phone,
      bio: form.bio
    })
    showFeedback('Informasi profil berhasil disimpan.', 'success')
  } catch (err: any) {
    showFeedback(err?.message || 'Gagal menyimpan perubahan profil', 'error')
  } finally {
    isSavingProfile.value = false
  }
}
</script>
