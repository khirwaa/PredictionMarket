<template>
  <div class="min-h-screen bg-surface font-sans">
    <AppHeader v-if="auth.isAuthenticated" />
    <main :class="auth.isAuthenticated ? 'pt-16' : ''">
      <RouterView v-slot="{ Component }">
        <Transition name="fade" mode="out-in">
          <component :is="Component" :key="$route.fullPath" />
        </Transition>
      </RouterView>
    </main>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth.js'
import AppHeader from '@/components/AppHeader.vue'

const auth = useAuthStore()

onMounted(() => {
  auth.restoreSession()
})
</script>

<style>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
