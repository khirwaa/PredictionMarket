<template>
  <div class="min-h-screen flex items-center justify-center px-4">
    <div class="w-full max-w-md">
      <!-- Logo -->
      <div class="text-center mb-10">
        <div class="inline-flex items-center justify-center w-14 h-14 rounded-2xl bg-brand/20 border border-brand/30 mb-4">
          <svg class="w-7 h-7 text-brand-light" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
          </svg>
        </div>
        <h1 class="text-2xl font-bold text-white">Claw Markets</h1>
        <p class="text-slate-400 mt-1 text-sm">Trade the future with confidence</p>
      </div>

      <div class="card p-8 space-y-6">
        <h2 class="text-lg font-semibold text-white text-center">Sign in to trade</h2>

        <!-- Error -->
        <Transition name="fade">
          <div
            v-if="auth.error"
            class="bg-red-500/10 border border-red-500/30 rounded-xl px-4 py-3 text-red-400 text-sm"
          >
            {{ auth.error }}
          </div>
        </Transition>

        <!-- Step 1: email input -->
        <div v-if="!auth.otpSent" class="space-y-4">
          <div>
            <label class="block text-sm text-slate-400 mb-1.5">Email address</label>
            <input
              v-model="email"
              type="email"
              class="input-field"
              placeholder="you@example.com"
              @keydown.enter="handleSendOTP"
            />
          </div>
          <button
            class="btn-primary w-full flex items-center justify-center gap-2"
            :disabled="auth.loading || !email"
            @click="handleSendOTP"
          >
            <Spinner v-if="auth.loading" />
            {{ auth.loading ? 'Sending code…' : 'Continue with Email' }}
          </button>
        </div>

        <!-- Step 2: OTP verification -->
        <div v-else class="space-y-4">
          <div class="text-center">
            <p class="text-slate-300 text-sm">
              We sent a 6-digit code to<br />
              <span class="text-white font-medium">{{ auth.otpEmail }}</span>
            </p>
          </div>
          <div>
            <label class="block text-sm text-slate-400 mb-1.5">Verification code</label>
            <input
              v-model="otpCode"
              type="text"
              inputmode="numeric"
              maxlength="6"
              class="input-field text-center tracking-[0.4em] text-lg font-mono"
              placeholder="000000"
              autofocus
              @keydown.enter="handleVerifyOTP"
            />
          </div>
          <button
            class="btn-primary w-full flex items-center justify-center gap-2"
            :disabled="auth.loading || otpCode.length < 6"
            @click="handleVerifyOTP"
          >
            <Spinner v-if="auth.loading" />
            {{ auth.loading ? 'Verifying…' : 'Verify & Sign In' }}
          </button>
          <button
            class="text-sm text-slate-500 hover:text-slate-300 w-full text-center transition-colors"
            @click="auth.otpSent = false"
          >
            ← Use a different email
          </button>
        </div>

        <!-- Divider -->
        <div class="relative">
          <div class="absolute inset-0 flex items-center">
            <div class="w-full border-t border-surface-border"></div>
          </div>
          <div class="relative flex justify-center text-xs text-slate-500">
            <span class="bg-surface-card px-3">or</span>
          </div>
        </div>

        <!-- Wallet connect -->
        <button
          class="btn-secondary w-full flex items-center justify-center gap-3"
          :disabled="auth.loading"
          @click="auth.connectWallet()"
        >
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
            <path stroke-linecap="round" stroke-linejoin="round" d="M21 12a2.25 2.25 0 00-2.25-2.25H15a3 3 0 11-6 0H5.25A2.25 2.25 0 003 12m18 0v6a2.25 2.25 0 01-2.25 2.25H5.25A2.25 2.25 0 013 18v-6m18 0V9M3 12V9m18-3a2.25 2.25 0 00-2.25-2.25H5.25A2.25 2.25 0 003 6v3h18V6z" />
          </svg>
          Connect Wallet (MetaMask)
        </button>
      </div>

      <p class="text-center text-xs text-slate-600 mt-6">
        Authentication powered by
        <a href="https://privy.io" target="_blank" rel="noopener" class="text-brand-light hover:underline">Privy</a>
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth.js'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

const email = ref('')
const otpCode = ref('')

async function handleSendOTP() {
  if (!email.value) return
  await auth.sendOTP(email.value)
}

async function handleVerifyOTP() {
  if (otpCode.value.length < 6) return
  await auth.verifyOTP(otpCode.value)
}

watch(
  () => auth.isAuthenticated,
  (val) => {
    if (val) router.push(route.query.redirect || '/')
  }
)

const Spinner = {
  template: `<svg class="animate-spin w-4 h-4 shrink-0" fill="none" viewBox="0 0 24 24">
    <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"/>
    <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"/>
  </svg>`,
}
</script>

<style scoped>
.fade-enter-active, .fade-leave-active { transition: opacity 0.2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
</style>
