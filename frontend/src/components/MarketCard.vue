<template>
  <RouterLink
    :to="`/market/${market.id}`"
    class="card p-5 hover:border-brand/40 hover:bg-surface-raised transition-all duration-200 block group"
  >
    <!-- Category + close date -->
    <div class="flex items-center justify-between mb-3">
      <span class="badge bg-brand/10 text-brand-light border border-brand/20">{{ market.category }}</span>
      <span class="text-xs text-slate-500">Closes {{ market.closesAt }}</span>
    </div>

    <!-- Title -->
    <h3 class="font-semibold text-white text-sm leading-snug mb-4 group-hover:text-brand-light transition-colors line-clamp-2">
      {{ market.title }}
    </h3>

    <!-- Probability bar -->
    <div class="mb-3">
      <div class="flex justify-between text-xs mb-1.5">
        <span class="text-yes font-medium">YES {{ formatPct(market.yesPrice) }}</span>
        <span class="text-no font-medium">NO {{ formatPct(1 - market.yesPrice) }}</span>
      </div>
      <div class="h-2 bg-surface rounded-full overflow-hidden">
        <div
          class="h-full bg-gradient-to-r from-yes to-yes/70 rounded-full transition-all"
          :style="{ width: `${market.yesPrice * 100}%` }"
        ></div>
      </div>
    </div>

    <!-- Stats -->
    <div class="flex items-center gap-4 text-xs text-slate-500 pt-2 border-t border-surface-border">
      <span>Vol {{ formatUSD(market.volume) }}</span>
      <span>Liq {{ formatUSD(market.liquidity) }}</span>
    </div>
  </RouterLink>
</template>

<script setup>
import { formatUSD, formatPct } from '@/lib/mockData.js'

defineProps({
  market: { type: Object, required: true },
})
</script>
