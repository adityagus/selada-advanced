<template>
  <header class="sticky top-0 z-30 bg-white/90 dark:bg-[#0f172a]/90 backdrop-blur-md border-b border-slate-200/80 dark:border-slate-800 px-3.5 sm:px-6 md:px-8 py-2.5 flex items-center justify-between gap-3 shadow-xs">
    <!-- Expand Button (Desktop collapsed state) -->
    <div class="hidden md:block">
      <button
        @click="$emit('toggle-sidebar')"
        type="button"
        class="w-10 h-10 rounded-xl bg-slate-50 dark:bg-slate-800 hover:bg-slate-100 dark:hover:bg-slate-700 border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white flex items-center justify-center transition-all flex-shrink-0"
        :title="isExpanded ? 'Collapse Sidebar' : 'Expand Sidebar'"
        :aria-label="isExpanded ? 'Tutup Sidebar' : 'Buka Sidebar'"
        :aria-expanded="isExpanded"
        v-show="!isExpanded"
      >
        <AppIcon name="chevrons-left" class="w-4 h-4 transition-transform duration-300" :class="{ 'rotate-180': !isExpanded }" />
      </button>
    </div>

    <!-- Mobile & Tablet Logo & Title -->
    <NuxtLink to="/dashboard" class="flex items-center gap-2.5 md:hidden">
      <NuxtImg src="/assets/img/logo-gadaimulia.png" alt="Logo Selada" width="32" height="32" class="w-8 h-8 object-contain" />
      <span class="font-extrabold text-base text-slate-900 dark:text-amber-400 tracking-tight">SELADA</span>
    </NuxtLink>

    <!-- Right Header Actions (Theme, Notifications, Avatar) -->
    <div class="flex items-center gap-2 ml-auto">
      <!-- Light / Dark Toggle -->
      <button
        @click="$emit('toggle-theme')"
        type="button"
        class="w-11 h-11 rounded-xl border border-slate-200 dark:border-slate-700/80 text-amber-700 dark:text-amber-400 bg-amber-50/70 dark:bg-slate-800/80 hover:bg-amber-100 dark:hover:bg-slate-700 flex items-center justify-center transition-colors"
        :title="isDark ? 'Ganti ke Tema Terang' : 'Ganti ke Tema Gelap'"
        :aria-label="isDark ? 'Ganti ke Tema Terang' : 'Ganti ke Tema Gelap'"
      >
        <AppIcon name="sun" v-if="isDark" class="w-4 h-4" />
        <AppIcon name="moon" v-else class="w-4 h-4" />
      </button>

      <!-- Interactive Notification Bell & Popover -->
      <div class="relative" ref="notifDropdownRef">
        <button
          @click="toggleNotifications"
          type="button"
          class="relative w-11 h-11 rounded-xl border border-slate-200 dark:border-slate-700/80 text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center transition-colors"
          :class="{ 'bg-amber-50 dark:bg-slate-800 border-amber-300 dark:border-amber-500/50 text-amber-700 dark:text-amber-400': isNotifOpen }"
          title="Notifikasi & Reminder Sales"
          aria-label="Lihat Notifikasi"
          :aria-expanded="isNotifOpen"
        >
          <AppIcon name="bell" class="w-4 h-4" />
          <span
            v-if="unreadCount > 0"
            class="absolute top-1.5 right-1.5 flex h-4 min-w-4 px-1 items-center justify-center rounded-full bg-rose-600 text-[10px] font-bold text-white ring-2 ring-white dark:ring-slate-900"
          >
            {{ unreadCount > 9 ? '9+' : unreadCount }}
          </span>
        </button>

        <!-- Notification Popover Menu -->
        <div
          v-show="isNotifOpen"
          class="absolute right-0 mt-2 w-[calc(100vw-1.75rem)] sm:w-96 max-w-sm bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 rounded-2xl shadow-2xl py-3 z-50 animate-fade-in"
        >
          <!-- Header -->
          <div class="px-4 pb-3 border-b border-slate-100 dark:border-slate-800/80 flex items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <span class="font-bold text-sm text-slate-800 dark:text-slate-100">Notifikasi</span>
              <span
                v-if="unreadCount > 0"
                class="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300"
              >
                {{ unreadCount }} baru
              </span>
            </div>
            <div class="flex items-center gap-2.5">
              <button
                v-if="canBroadcast"
                type="button"
                @click="openBroadcastModal"
                class="text-xs font-semibold text-slate-600 dark:text-slate-300 hover:text-amber-600 dark:hover:text-amber-400 flex items-center gap-1 cursor-pointer"
                title="Kirim Pengumuman Broadcast"
              >
                <AppIcon name="message" class="w-3.5 h-3.5" />
                <span>Broadcast</span>
              </button>
              <button
                v-if="unreadCount > 0"
                type="button"
                @click="markAllAsRead"
                class="text-xs text-amber-600 dark:text-amber-400 hover:underline font-medium cursor-pointer"
              >
                Tandai dibaca
              </button>
            </div>
          </div>

          <!-- Filter Tabs -->
          <div class="px-4 pt-2.5 pb-1 flex gap-1.5 overflow-x-auto">
            <button
              @click="activeNotifTab = 'all'"
              class="px-2.5 py-1 rounded-lg text-xs font-semibold transition-all cursor-pointer whitespace-nowrap"
              :class="activeNotifTab === 'all' ? 'bg-amber-500 text-white shadow-xs' : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200'"
            >
              Semua ({{ notifications.length }})
            </button>
            <button
              @click="activeNotifTab = 'priority'"
              class="px-2.5 py-1 rounded-lg text-xs font-semibold transition-all cursor-pointer whitespace-nowrap"
              :class="activeNotifTab === 'priority' ? 'bg-amber-500 text-white shadow-xs' : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200'"
            >
              Prioritas ({{ priorityCount }})
            </button>
            <button
              @click="activeNotifTab = 'followup'"
              class="px-2.5 py-1 rounded-lg text-xs font-semibold transition-all cursor-pointer whitespace-nowrap"
              :class="activeNotifTab === 'followup' ? 'bg-amber-500 text-white shadow-xs' : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200'"
            >
              Follow-up
            </button>
            <button
              @click="activeNotifTab = 'broadcast'"
              class="px-2.5 py-1 rounded-lg text-xs font-semibold transition-all cursor-pointer whitespace-nowrap"
              :class="activeNotifTab === 'broadcast' ? 'bg-amber-500 text-white shadow-xs' : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200'"
            >
              Broadcast
            </button>
          </div>

          <!-- Notification Items List -->
          <div class="max-h-80 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800/60 mt-1">
            <div v-if="isLoadingNotifs" class="py-8 text-center text-slate-400">
              <AppIcon name="loader" class="w-5 h-5 text-amber-500 animate-spin mx-auto mb-1" />
              <span class="text-xs">Memuat notifikasi...</span>
            </div>

            <div v-else-if="filteredNotifications.length === 0" class="py-8 text-center text-slate-400 dark:text-slate-500 px-4">
              <AppIcon name="check-circle" class="w-7 h-7 text-emerald-500 mx-auto mb-2 opacity-80" />
              <p class="text-xs font-medium">Tidak ada notifikasi baru</p>
              <p class="text-[11px] text-slate-400 mt-0.5">Semua leads, reminder, dan info terpantau rapi.</p>
            </div>

            <div
              v-for="item in filteredNotifications"
              :key="item.id"
              @click="handleNotificationClick(item)"
              class="p-3.5 hover:bg-slate-50 dark:hover:bg-slate-800/50 transition-colors flex items-start gap-3 cursor-pointer group"
              :class="{ 'bg-amber-50/40 dark:bg-amber-950/20': !item.is_read }"
            >
              <!-- Icon Indicator -->
              <div
                class="w-8 h-8 rounded-xl flex items-center justify-center flex-shrink-0 mt-0.5"
                :class="getNotifIconStyle(item.type)"
              >
                <AppIcon :name="getNotifIcon(item)" class="w-4 h-4" />
              </div>

              <!-- Content -->
              <div class="flex-1 min-w-0">
                <div class="flex items-center justify-between gap-1">
                  <p class="text-xs font-semibold text-slate-800 dark:text-slate-100 truncate group-hover:text-amber-600 dark:group-hover:text-amber-400 transition-colors">
                    {{ item.title }}
                  </p>
                  <span v-if="!item.is_read" class="w-2 h-2 rounded-full bg-rose-500 flex-shrink-0"></span>
                </div>
                <p class="text-[11px] text-slate-600 dark:text-slate-400 line-clamp-2 mt-0.5 leading-relaxed">
                  {{ item.message }}
                </p>
                <div class="flex items-center flex-wrap gap-1.5 mt-1.5 text-[10px] text-slate-400 dark:text-slate-500 font-medium">
                  <span class="flex items-center gap-1">
                    <AppIcon name="clock" class="w-3 h-3" />
                    {{ formatNotifTime(item.created_at) }}
                  </span>
                  <span
                    v-if="item.reminder_date"
                    class="px-1.5 py-0.5 rounded bg-amber-100/80 dark:bg-amber-900/40 text-amber-800 dark:text-amber-300 font-semibold"
                  >
                    Reminder: {{ formatReminderDate(item.reminder_date) }}
                  </span>
                  <span v-if="item.customer_name" class="px-1.5 py-0.5 bg-slate-100 dark:bg-slate-800 rounded text-slate-600 dark:text-slate-300">
                    {{ item.customer_name }}
                  </span>
                  <span v-if="item.category === 'broadcast' && item.sender_username" class="px-1.5 py-0.5 bg-blue-50 dark:bg-blue-950/50 rounded text-blue-600 dark:text-blue-300">
                    Dari @{{ item.sender_username }}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- Footer / Link to Inquiry -->
          <div class="px-4 pt-2.5 pb-1 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between">
            <span class="text-[11px] text-slate-400">Total {{ notifications.length }} aktivitas</span>
            <NuxtLink
              to="/inquiry"
              @click="isNotifOpen = false"
              class="text-xs font-semibold text-amber-600 dark:text-amber-400 hover:text-amber-700 flex items-center gap-1 cursor-pointer"
            >
              Lihat di Inquiry
              <AppIcon name="arrow-right" class="w-3.5 h-3.5" />
            </NuxtLink>
          </div>
        </div>
      </div>

      <!-- User Avatar Profile Dropdown -->
      <div class="relative" ref="profileDropdownRef">
        <button
          @click="isProfileOpen = !isProfileOpen"
          type="button"
          class="flex items-center justify-center w-11 h-11 rounded-xl border border-slate-200 dark:border-slate-700 hover:border-amber-500 dark:hover:border-amber-400 bg-slate-50 dark:bg-slate-800 transition-colors overflow-hidden"
          title="Profil Akun"
          aria-label="Menu Profil Akun"
          :aria-expanded="isProfileOpen"
        >
          <UserAvatar
            :src="profile?.avatar_url"
            :name="profile?.display_name || userName || 'User'"
            size="sm"
          />
        </button>

        <!-- Profile Dropdown Menu -->
        <div
          v-show="isProfileOpen"
          class="absolute right-0 mt-2 w-52 bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 rounded-2xl shadow-xl py-2 z-50 animate-fade-in"
        >
          <div class="px-4 py-2.5 border-b border-slate-100 dark:border-slate-800 flex items-center gap-2.5">
            <UserAvatar
              :src="profile?.avatar_url"
              :name="profile?.display_name || userName || 'User'"
              size="sm"
            />
            <div class="min-w-0">
              <p class="text-xs font-bold text-slate-900 dark:text-slate-100 truncate">{{ profile?.display_name || userName || 'User' }}</p>
              <p class="text-[11px] text-slate-500 dark:text-slate-400 truncate">{{ userBranch || '-' }}</p>
            </div>
          </div>
          <NuxtLink
            to="/profile"
            @click="isProfileOpen = false"
            class="w-full text-left px-4 py-2 text-xs text-slate-700 dark:text-slate-200 font-semibold hover:bg-slate-50 dark:hover:bg-slate-800/60 flex items-center gap-2 transition-colors"
          >
            <AppIcon name="user" class="w-4 h-4 text-amber-500" />
            Profil Saya
          </NuxtLink>
          <button
            @click="$emit('logout')"
            class="w-full text-left px-4 py-2 text-xs text-red-600 dark:text-red-400 font-semibold hover:bg-red-50 dark:hover:bg-red-950/40 flex items-center gap-2 transition-colors cursor-pointer"
          >
            <AppIcon name="logout" class="w-4 h-4" />
            Logout
          </button>
        </div>
      </div>
    </div>

    <!-- Broadcast Announcement Modal -->
    <Teleport to="body">
      <div
        v-if="isBroadcastOpen"
        class="fixed inset-0 z-[999] bg-slate-950/60 flex items-center justify-center p-4"
        @click.self="isBroadcastOpen = false"
      >
        <div class="bg-white dark:bg-[#111827] border border-slate-200 dark:border-slate-800 rounded-2xl max-w-md w-full p-5 shadow-2xl space-y-4">
          <div class="flex items-center justify-between">
            <h3 class="text-sm font-bold text-slate-900 dark:text-white">Kirim Pengumuman Broadcast</h3>
            <button type="button" @click="isBroadcastOpen = false" class="text-slate-400 hover:text-slate-700 dark:hover:text-slate-200">
              <AppIcon name="close" class="w-4 h-4" />
            </button>
          </div>

          <form @submit.prevent="submitBroadcast" class="space-y-3">
            <div>
              <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">Judul Pengumuman</label>
              <input
                v-model="broadcastForm.title"
                type="text"
                required
                placeholder="Contoh: Update Promo Gadai Emas Bulan Ini"
                class="w-full px-3 py-2 rounded-xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:outline-none focus:border-amber-500"
              />
            </div>

            <div>
              <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">Isi Pesan</label>
              <textarea
                v-model="broadcastForm.message"
                rows="3"
                required
                placeholder="Tulis informasi yang akan diterima seluruh user..."
                class="w-full px-3 py-2 rounded-xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:outline-none focus:border-amber-500 resize-none"
              />
            </div>

            <div class="grid grid-cols-2 gap-3">
              <div>
                <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">Tipe</label>
                <select
                  v-model="broadcastForm.type"
                  class="w-full px-3 py-2 rounded-xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:outline-none focus:border-amber-500"
                >
                  <option value="info">Info</option>
                  <option value="warning">Peringatan</option>
                  <option value="urgent">Penting / Urgent</option>
                  <option value="success">Apresiasi / Sukses</option>
                </select>
              </div>
              <div>
                <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">Tgl Reminder (Opsional)</label>
                <input
                  v-model="broadcastForm.reminder_date"
                  type="date"
                  class="w-full px-3 py-2 rounded-xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-xs text-slate-900 dark:text-slate-100 focus:outline-none focus:border-amber-500"
                />
              </div>
            </div>

            <p v-if="broadcastError" class="text-xs text-rose-600 dark:text-rose-400">{{ broadcastError }}</p>

            <div class="flex justify-end gap-2 pt-2">
              <button
                type="button"
                @click="isBroadcastOpen = false"
                class="px-4 py-2 rounded-xl text-xs font-semibold bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300"
              >
                Batal
              </button>
              <button
                type="submit"
                :disabled="isSendingBroadcast"
                class="px-4 py-2 rounded-xl text-xs font-semibold bg-amber-500 hover:bg-amber-600 text-white disabled:opacity-50"
              >
                {{ isSendingBroadcast ? 'Mengirim...' : 'Kirim Broadcast' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>
  </header>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from '#app'
import { useProfile } from '~/composables/useProfile'
import { useNotifications, type AppNotification } from '~/composables/useNotifications'
import UserAvatar from '~/components/UserAvatar.vue'

defineProps<{
  isExpanded: boolean
  isDark: boolean
  userName?: string
  userBranch?: string
}>()

defineEmits<{
  (e: 'toggle-sidebar'): void
  (e: 'toggle-theme'): void
  (e: 'logout'): void
}>()

const route = useRoute()
const router = useRouter()
const { profile } = useProfile()
const {
  notifications,
  unreadCount,
  canBroadcast,
  isLoading: isLoadingNotifs,
  fetchNotifications,
  markAsRead,
  markAllAsRead,
  sendBroadcast
} = useNotifications()

const isProfileOpen = ref(false)
const isNotifOpen = ref(false)
const activeNotifTab = ref<'all' | 'priority' | 'followup' | 'broadcast'>('all')

const isBroadcastOpen = ref(false)
const isSendingBroadcast = ref(false)
const broadcastError = ref('')
const broadcastForm = reactive({
  title: '',
  message: '',
  type: 'info',
  reminder_date: ''
})

const notifDropdownRef = ref<HTMLElement | null>(null)
const profileDropdownRef = ref<HTMLElement | null>(null)

const priorityCount = computed(() => notifications.value.filter(n => n.type === 'urgent' || n.type === 'warning').length)

const filteredNotifications = computed(() => {
  if (activeNotifTab.value === 'priority') {
    return notifications.value.filter(n => n.type === 'urgent' || n.type === 'warning')
  }
  if (activeNotifTab.value === 'followup') {
    return notifications.value.filter(n => n.category === 'followup')
  }
  if (activeNotifTab.value === 'broadcast') {
    return notifications.value.filter(n => n.category === 'broadcast' || n.category === 'system')
  }
  return notifications.value
})

const getNotifIcon = (item: AppNotification): string => {
  if (item.category === 'leaderboard') return 'trending-up'
  if (item.category === 'incentive') return 'star'
  if (item.category === 'broadcast') return 'message'
  if (item.type === 'urgent') return 'flame'
  if (item.type === 'warning') return 'clock'
  if (item.type === 'success') return 'check-circle'
  return 'info'
}

const getNotifIconStyle = (type: string) => {
  switch (type) {
    case 'urgent':
      return 'bg-rose-100 text-rose-600 dark:bg-rose-950/50 dark:text-rose-400'
    case 'warning':
      return 'bg-amber-100 text-amber-600 dark:bg-amber-950/50 dark:text-amber-400'
    case 'success':
      return 'bg-emerald-100 text-emerald-600 dark:bg-emerald-950/50 dark:text-emerald-400'
    default:
      return 'bg-blue-100 text-blue-600 dark:bg-blue-950/50 dark:text-blue-400'
  }
}

const formatNotifTime = (iso?: string) => {
  if (!iso) return 'Baru saja'
  const d = new Date(iso)
  if (isNaN(d.getTime())) return 'Baru saja'
  return d.toLocaleDateString('id-ID', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' })
}

const formatReminderDate = (iso?: string | null) => {
  if (!iso) return ''
  const d = new Date(iso)
  if (isNaN(d.getTime())) return ''
  return d.toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' })
}

const toggleNotifications = () => {
  isNotifOpen.value = !isNotifOpen.value
  if (isNotifOpen.value) {
    fetchNotifications()
  }
}

const handleNotificationClick = async (item: AppNotification) => {
  await markAsRead(item)
  isNotifOpen.value = false
  if (item.target_link) {
    router.push(item.target_link)
  }
}

const openBroadcastModal = () => {
  isNotifOpen.value = false
  broadcastError.value = ''
  broadcastForm.title = ''
  broadcastForm.message = ''
  broadcastForm.type = 'info'
  broadcastForm.reminder_date = ''
  isBroadcastOpen.value = true
}

const submitBroadcast = async () => {
  isSendingBroadcast.value = true
  broadcastError.value = ''
  try {
    await sendBroadcast({
      title: broadcastForm.title,
      message: broadcastForm.message,
      type: broadcastForm.type,
      reminder_date: broadcastForm.reminder_date || undefined
    })
    isBroadcastOpen.value = false
    activeNotifTab.value = 'broadcast'
    isNotifOpen.value = true
  } catch (err: any) {
    broadcastError.value = err?.response?.data?.error || err?.message || 'Gagal mengirim pengumuman'
  } finally {
    isSendingBroadcast.value = false
  }
}

const handleKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    isNotifOpen.value = false
    isProfileOpen.value = false
  }
}

// Close popovers on click outside
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as Node
  if (notifDropdownRef.value && !notifDropdownRef.value.contains(target)) {
    isNotifOpen.value = false
  }
  if (profileDropdownRef.value && !profileDropdownRef.value.contains(target)) {
    isProfileOpen.value = false
  }
}

onMounted(() => {
  fetchNotifications()
  if (typeof document !== 'undefined') {
    document.addEventListener('click', handleClickOutside)
    document.addEventListener('keydown', handleKeydown)
  }
})

onUnmounted(() => {
  if (typeof document !== 'undefined') {
    document.removeEventListener('click', handleClickOutside)
    document.removeEventListener('keydown', handleKeydown)
  }
})

watch(() => route.path, () => {
  isProfileOpen.value = false
  isNotifOpen.value = false
})
</script>

<style scoped>
@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(-6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.animate-fade-in {
  animation: fadeIn 0.2s cubic-bezier(0.16, 1, 0.3, 1) forwards;
}
</style>
