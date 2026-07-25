import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import * as privy from '@/lib/privy.js'

const TOKEN_KEY = 'pm_privy_token'

export const useAuthStore = defineStore('auth', () => {
  const user = ref(null)
  const token = ref(localStorage.getItem(TOKEN_KEY) ?? null)
  const loading = ref(false)
  const error = ref(null)

  const otpEmail = ref('')
  const otpSent = ref(false)
  const walletAddress = ref(null)

  const isAuthenticated = computed(() => !!user.value && !!token.value)

  function setSession(data) {
    token.value = data.token
    user.value = data.user
    localStorage.setItem(TOKEN_KEY, data.token)
    error.value = null
  }

  function clearSession() {
    user.value = null
    token.value = null
    walletAddress.value = null
    otpEmail.value = ''
    otpSent.value = false
    localStorage.removeItem(TOKEN_KEY)
  }

  async function restoreSession() {
    if (!token.value) return
    loading.value = true
    try {
      const u = await privy.getUser(token.value)
      user.value = u
    } catch {
      clearSession()
    } finally {
      loading.value = false
    }
  }

  async function sendOTP(email) {
    loading.value = true
    error.value = null
    try {
      await privy.sendEmailOTP(email)
      otpEmail.value = email
      otpSent.value = true
    } catch (e) {
      error.value = e.message
    } finally {
      loading.value = false
    }
  }

  async function verifyOTP(code) {
    loading.value = true
    error.value = null
    try {
      const data = await privy.verifyEmailOTP(otpEmail.value, code)
      setSession(data)
      otpSent.value = false
    } catch (e) {
      error.value = e.message
    } finally {
      loading.value = false
    }
  }

  async function connectWallet() {
    loading.value = true
    error.value = null
    try {
      if (!window.ethereum) {
        throw new Error('No wallet detected. Please install MetaMask.')
      }
      const accounts = await window.ethereum.request({ method: 'eth_requestAccounts' })
      const address = accounts[0]
      walletAddress.value = address

      const { message } = await privy.siweInit(address)
      const signature = await window.ethereum.request({
        method: 'personal_sign',
        params: [message, address],
      })
      const data = await privy.siweAuthenticate(message, signature)
      setSession(data)
    } catch (e) {
      error.value = e.message
      walletAddress.value = null
    } finally {
      loading.value = false
    }
  }

  async function logoutUser() {
    if (token.value) await privy.revokeSession(token.value)
    clearSession()
  }

  return {
    user,
    token,
    loading,
    error,
    otpEmail,
    otpSent,
    walletAddress,
    isAuthenticated,
    restoreSession,
    sendOTP,
    verifyOTP,
    connectWallet,
    logoutUser,
  }
})
