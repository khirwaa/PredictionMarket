/**
 * Privy REST API wrapper — framework-agnostic, works in Vue/Svelte/vanilla JS.
 *
 * Setup:
 *   1. Create a free account at https://dashboard.privy.io
 *   2. Copy your App ID
 *   3. Add  VITE_PRIVY_APP_ID=<your-id>  to a .env.local file
 *
 * Privy REST API reference: https://docs.privy.io/reference/rest-api
 */

const APP_ID = import.meta.env.VITE_PRIVY_APP_ID || ''
const BASE = 'https://auth.privy.io/api/v1'

function baseHeaders(token = null) {
  const h = {
    'Content-Type': 'application/json',
    'privy-app-id': APP_ID,
  }
  if (token) h['Authorization'] = `Bearer ${token}`
  return h
}

async function api(path, options = {}) {
  const res = await fetch(`${BASE}${path}`, options)
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error(data?.message || data?.error || `Privy error ${res.status}`)
  }
  return data
}

/** Send a one-time passcode to the user's email. */
export async function sendEmailOTP(email) {
  return api('/passwordless/init', {
    method: 'POST',
    headers: baseHeaders(),
    body: JSON.stringify({ email }),
  })
}

/**
 * Verify the OTP the user received.
 * Returns { token, refresh_token, user } on success.
 */
export async function verifyEmailOTP(email, code) {
  return api('/passwordless/authenticate', {
    method: 'POST',
    headers: baseHeaders(),
    body: JSON.stringify({ email, code }),
  })
}

/**
 * SIWE (Sign-In With Ethereum) — step 1: request a nonce to sign.
 * Returns { nonce, message }.
 */
export async function siweInit(address) {
  return api('/siwe/init', {
    method: 'POST',
    headers: baseHeaders(),
    body: JSON.stringify({ address }),
  })
}

/**
 * SIWE — step 2: submit signed message.
 * Returns { token, refresh_token, user } on success.
 */
export async function siweAuthenticate(message, signature, walletClientType = 'metamask') {
  return api('/siwe/authenticate', {
    method: 'POST',
    headers: baseHeaders(),
    body: JSON.stringify({ message, signature, walletClientType }),
  })
}

/** Fetch the authenticated user's profile. */
export async function getUser(token) {
  return api('/users/me', {
    method: 'GET',
    headers: baseHeaders(token),
  })
}

/** Invalidate the session on Privy's side. */
export async function revokeSession(token) {
  return api('/logout', {
    method: 'POST',
    headers: baseHeaders(token),
  }).catch(() => {})
}
