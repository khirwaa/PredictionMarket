<template>
  <header class="fixed top-0 inset-x-0 z-40 bg-surface/80 backdrop-blur-md border-b border-surface-border">
    <div class="max-w-6xl mx-auto px-4 h-16 flex items-center justify-between gap-4">
      <!-- Logo -->
      <RouterLink to="/" class="flex items-center gap-2.5 shrink-0">
        <div class="w-8 h-8 rounded-lg bg-brand/20 border border-brand/30 flex items-center justify-center">
          <svg class="w-4 h-4 text-brand-light" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2.5">
            <path stroke-linecap="round" stroke-linejoin="round" d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
          </svg>
        </div>
        <span class="font-bold text-white hidden sm:block">Claw Markets</span>
      </RouterLink>

      <!-- Nav -->
      <nav class="flex items-center gap-1">
        <RouterLink
          v-for="link in navLinks"
          :key="link.to"
          :to="link.to"
          class="px-3 py-1.5 rounded-lg text-sm font-medium transition-colors"
          :class="
            $route.path === link.to
              ? 'bg-brand/20 text-brand-light'
              : 'text-slate-400 hover:text-white hover:bg-surface-raised'
          "
        >
          {{ link.label }}
        </RouterLink>
      </nav>

      <!-- Identity + logout -->
      <div class="flex items-center gap-3">
        <div class="hidden sm:flex items-center gap-2 bg-surface-raised border border-surface-border rounded-xl px-3 py-1.5">
          <div class="w-2 h-2 rounded-full bg-yes animate-pulse"></div>
          <span class="text-xs text-slate-300 font-mono truncate max-w-[140px]">{{ displayIdentity }}</span>
        </div>
        <button
          class="p-2 rounded-lg text-slate-500 hover:text-white hover:bg-surface-raised transition-colors"
          title="Sign out"
          @click="auth.logoutUser()"
        >
          <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 9V5.25A2.25 2.25 0 0013.5 3h-6a2.25 2.25 0 00-2.25 2.25v13.5A2.25 2.25 0 007.5 21h6a2.25 2.25 0 002.25-2.25V15M12 9l-3 3m0 0l3 3m-3-3h12.75" />
          </svg>
        </button>
      </div>
    </div>
  </header>
</template>

<script setup>
import { computed } from 'vue'
import { useAuthStore } from '@/stores/auth.js'

const auth = useAuthStore()

const navLinks = [
  { to: '/', label: 'Markets' },
  { to: '/portfolio', label: 'Portfolio' },
]

const displayIdentity = computed(() => {
  const u = auth.user
  if (!u) return ''
  if (u.email?.address) return u.email.address
  const wallet = u.linked_accounts?.find((a) => a.type === 'wallet')
  if (wallet?.address) return `${wallet.address.slice(0, 6)}…${wallet.address.slice(-4)}`
  return u.id?.slice(0, 16) ?? 'User'
})
</script>
