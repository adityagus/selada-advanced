<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
  <DisplayAlertContainer />
  <ConfirmDialog />
</template>

<script setup lang="ts">
import { onMounted } from 'vue'

onMounted(() => {
  if (typeof window === 'undefined') return
  const savedTheme = localStorage.getItem('theme')
  if (savedTheme === 'dark') {
    document.documentElement.classList.add('dark')
  } else {
    document.documentElement.classList.remove('dark')
  }
})
</script>
