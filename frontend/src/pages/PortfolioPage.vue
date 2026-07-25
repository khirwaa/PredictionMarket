<template>
  <div class="max-w-4xl mx-auto px-4 py-8">
    <div class="mb-8">
      <h1 class="text-3xl font-bold text-white">Portfolio</h1>
      <p class="text-slate-400 mt-1">Your open positions and trade history.</p>
    </div>

    <!-- Summary -->
    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-8">
      <div class="card p-5">
        <p class="text-xs text-slate-500 uppercase tracking-wide mb-1">Portfolio Value</p>
        <p class="text-2xl font-bold text-white">${{ positions.totalValue.toFixed(2) }}</p>
      </div>
      <div class="card p-5">
        <p class="text-xs text-slate-500 uppercase tracking-wide mb-1">Total Invested</p>
        <p class="text-2xl font-bold text-white">${{ positions.totalCost.toFixed(2) }}</p>
      </div>
      <div class="card p-5">
        <p class="text-xs text-slate-500 uppercase tracking-wide mb-1">Unrealised P&amp;L</p>
        <p class="text-2xl font-bold" :class="positions.totalPnL >= 0 ? 'text-yes' : 'text-no'">
          {{ positions.totalPnL >= 0 ? '+' : '' }}${{ Math.abs(positions.totalPnL).toFixed(2) }}
        </p>
      </div>
    </div>

    <!-- Open positions -->
    <section class="mb-8">
      <h2 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-3">Open Positions</h2>
      <div v-if="positions.positions.length === 0" class="card p-10 text-center text-slate-500">
        No positions yet.
        <RouterLink to="/" class="text-brand-light hover:underline ml-1">Browse markets →</RouterLink>
      </div>
      <div v-else class="space-y-2">
        <PositionCard
          v-for="(pos, i) in positions.positions"
          :key="i"
          :position="pos"
        />
      </div>
    </section>

    <!-- Trade history -->
    <section>
      <h2 class="text-xs font-semibold text-slate-500 uppercase tracking-wide mb-3">Trade History</h2>
      <div v-if="positions.tradeHistory.length === 0" class="card p-10 text-center text-slate-500">
        No trades yet.
      </div>
      <div v-else class="card overflow-hidden">
        <table class="w-full text-sm">
          <thead>
            <tr class="border-b border-surface-border">
              <th class="text-left text-xs text-slate-500 font-medium px-4 py-3">Market</th>
              <th class="text-center text-xs text-slate-500 font-medium px-4 py-3">Side</th>
              <th class="text-right text-xs text-slate-500 font-medium px-4 py-3">Shares</th>
              <th class="text-right text-xs text-slate-500 font-medium px-4 py-3">Avg Price</th>
              <th class="text-right text-xs text-slate-500 font-medium px-4 py-3">Cost</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(trade, i) in positions.tradeHistory"
              :key="i"
              class="border-b border-surface-border last:border-0 hover:bg-surface-raised transition-colors"
            >
              <td class="px-4 py-3 max-w-[200px]">
                <RouterLink
                  :to="`/market/${trade.marketId}`"
                  class="text-slate-300 hover:text-white transition-colors line-clamp-1 block"
                >
                  {{ getMarketTitle(trade.marketId) }}
                </RouterLink>
              </td>
              <td class="px-4 py-3 text-center">
                <span
                  class="badge"
                  :class="trade.side === 'yes' ? 'bg-yes/10 text-yes' : 'bg-no/10 text-no'"
                >{{ trade.side.toUpperCase() }}</span>
              </td>
              <td class="px-4 py-3 text-right font-mono text-slate-300">{{ trade.shares.toFixed(2) }}</td>
              <td class="px-4 py-3 text-right font-mono text-slate-300">${{ trade.price.toFixed(3) }}</td>
              <td class="px-4 py-3 text-right font-mono text-white font-medium">
                ${{ (trade.shares * trade.price).toFixed(2) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>

<script setup>
import { usePositionsStore } from '@/stores/positions.js'
import { getMarket } from '@/lib/mockData.js'
import PositionCard from '@/components/PositionCard.vue'

const positions = usePositionsStore()

function getMarketTitle(id) {
  const m = getMarket(id)
  if (!m) return id
  return m.title.length > 45 ? m.title.slice(0, 45) + '…' : m.title
}
</script>
