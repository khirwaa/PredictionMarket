<template>
  <div class="max-w-4xl mx-auto px-4 py-8">
    <div v-if="!market" class="text-center py-20 text-slate-500">
      Market not found.
      <RouterLink to="/" class="text-brand-light hover:underline ml-1">Browse all markets</RouterLink>
    </div>

    <template v-else>
      <RouterLink to="/" class="inline-flex items-center gap-1.5 text-sm text-slate-500 hover:text-white mb-6 transition-colors">
        <svg class="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
          <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 19.5L8.25 12l7.5-7.5" />
        </svg>
        All Markets
      </RouterLink>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Left column -->
        <div class="lg:col-span-2 space-y-5">
          <!-- Header -->
          <div class="card p-6">
            <div class="flex items-start justify-between gap-3 mb-4">
              <span class="badge bg-brand/10 text-brand-light border border-brand/20">{{ market.category }}</span>
              <span class="text-xs text-slate-500 shrink-0">Closes {{ market.closesAt }}</span>
            </div>
            <h1 class="text-xl font-bold text-white leading-snug mb-3">{{ market.title }}</h1>
            <p class="text-sm text-slate-400 leading-relaxed">{{ market.description }}</p>
          </div>

          <!-- Current prices -->
          <div class="card p-6">
            <h2 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-4">Current Prices</h2>
            <div class="grid grid-cols-2 gap-4 mb-4">
              <div class="bg-yes/5 border border-yes/20 rounded-xl p-4 text-center">
                <p class="text-xs text-slate-500 mb-1">YES</p>
                <p class="text-3xl font-bold text-yes">{{ formatPct(market.yesPrice) }}</p>
                <p class="text-xs text-slate-500 mt-1">${{ market.yesPrice.toFixed(3) }} / share</p>
              </div>
              <div class="bg-no/5 border border-no/20 rounded-xl p-4 text-center">
                <p class="text-xs text-slate-500 mb-1">NO</p>
                <p class="text-3xl font-bold text-no">{{ formatPct(1 - market.yesPrice) }}</p>
                <p class="text-xs text-slate-500 mt-1">${{ (1 - market.yesPrice).toFixed(3) }} / share</p>
              </div>
            </div>
            <div class="h-3 bg-surface rounded-full overflow-hidden">
              <div
                class="h-full bg-gradient-to-r from-yes to-yes/70 rounded-full transition-all duration-500"
                :style="{ width: `${market.yesPrice * 100}%` }"
              ></div>
            </div>
          </div>

          <!-- Sparkline -->
          <div class="card p-6">
            <h2 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-4">YES Price — 7 day history</h2>
            <div class="flex items-end gap-1.5 h-24">
              <div
                v-for="(p, i) in market.priceHistory"
                :key="i"
                class="flex-1 rounded-t-sm transition-all"
                :class="i === market.priceHistory.length - 1 ? 'bg-brand-light' : 'bg-brand/40'"
                :style="{ height: `${p * 100}%` }"
              ></div>
            </div>
            <div class="flex justify-between text-xs text-slate-600 mt-1.5">
              <span>7d ago</span>
              <span>Today</span>
            </div>
          </div>

          <!-- Stats -->
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
            <div v-for="stat in stats" :key="stat.label" class="card p-4 text-center">
              <p class="text-lg font-bold text-white">{{ stat.value }}</p>
              <p class="text-xs text-slate-500 mt-0.5">{{ stat.label }}</p>
            </div>
          </div>
        </div>

        <!-- Right column: trade + positions -->
        <div class="space-y-4">
          <div class="card p-5">
            <h2 class="font-semibold text-white mb-4">Trade</h2>
            <div class="space-y-3">
              <button class="btn-yes w-full" @click="openModal('yes')">
                Buy YES &nbsp;·&nbsp; {{ formatPct(market.yesPrice) }}
              </button>
              <button class="btn-no w-full" @click="openModal('no')">
                Buy NO &nbsp;·&nbsp; {{ formatPct(1 - market.yesPrice) }}
              </button>
            </div>
            <p class="text-xs text-slate-600 mt-3 text-center">Shares pay $1.00 on correct resolution</p>
          </div>

          <div v-if="myPositions.length" class="card p-5">
            <h2 class="font-semibold text-white mb-3 text-sm">Your Positions</h2>
            <div class="space-y-3">
              <div
                v-for="pos in myPositions"
                :key="pos.side"
                class="flex justify-between items-center py-2 border-t border-surface-border first:border-0"
              >
                <div>
                  <span
                    class="badge"
                    :class="pos.side === 'yes' ? 'bg-yes/10 text-yes' : 'bg-no/10 text-no'"
                  >{{ pos.side.toUpperCase() }}</span>
                  <p class="text-xs text-slate-500 mt-1">{{ pos.shares.toFixed(2) }} shares</p>
                </div>
                <div class="text-right">
                  <p class="text-sm font-mono text-white">${{ (pos.shares * pos.avgPrice).toFixed(2) }}</p>
                  <p class="text-xs text-slate-500">cost basis</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>

    <TradeModal
      v-if="market"
      v-model="showModal"
      :market="market"
      @traded="onTraded"
    />

    <!-- Toast -->
    <Transition name="toast">
      <div
        v-if="toast"
        class="fixed bottom-6 right-6 bg-surface-raised border border-surface-border rounded-xl px-4 py-3 shadow-xl flex items-center gap-3 z-50"
      >
        <div class="w-2 h-2 rounded-full bg-yes shrink-0"></div>
        <span class="text-sm text-white">{{ toast }}</span>
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { getMarket, formatUSD, formatPct } from '@/lib/mockData.js'
import { usePositionsStore } from '@/stores/positions.js'
import TradeModal from '@/components/TradeModal.vue'

const route = useRoute()
const positions = usePositionsStore()

const market = computed(() => getMarket(route.params.id))
const showModal = ref(false)
const toast = ref('')

const myPositions = computed(() => positions.getPosition(route.params.id))

const stats = computed(() => [
  { label: 'Volume', value: formatUSD(market.value?.volume ?? 0) },
  { label: 'Liquidity', value: formatUSD(market.value?.liquidity ?? 0) },
  { label: 'YES price', value: formatPct(market.value?.yesPrice ?? 0) },
  { label: 'NO price', value: formatPct(1 - (market.value?.yesPrice ?? 0)) },
])

function openModal() {
  showModal.value = true
}

function onTraded({ side, amount }) {
  toast.value = `Bought ${side.toUpperCase()} for $${amount}`
  setTimeout(() => (toast.value = ''), 3000)
}
</script>

<style scoped>
.toast-enter-active, .toast-leave-active { transition: all 0.25s ease; }
.toast-enter-from, .toast-leave-to { opacity: 0; transform: translateY(8px); }
</style>
