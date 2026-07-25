<template>
  <div class="card p-4 flex items-center gap-4">
    <div
      class="shrink-0 w-10 h-10 rounded-xl flex items-center justify-center font-bold text-sm"
      :class="
        position.side === 'yes'
          ? 'bg-yes/10 text-yes border border-yes/20'
          : 'bg-no/10 text-no border border-no/20'
      "
    >
      {{ position.side.toUpperCase() }}
    </div>

    <div class="flex-1 min-w-0">
      <RouterLink
        :to="`/market/${position.marketId}`"
        class="text-sm font-medium text-white hover:text-brand-light transition-colors line-clamp-1"
      >
        {{ market?.title ?? position.marketId }}
      </RouterLink>
      <p class="text-xs text-slate-500 mt-0.5">
        {{ position.shares.toFixed(2) }} shares · avg ${{ position.avgPrice.toFixed(3) }}
      </p>
    </div>

    <div class="text-right shrink-0">
      <p class="font-mono text-sm font-semibold" :class="pnl >= 0 ? 'text-yes' : 'text-no'">
        {{ pnl >= 0 ? '+' : '' }}${{ Math.abs(pnl).toFixed(2) }}
      </p>
      <p class="text-xs text-slate-500">${{ currentValue.toFixed(2) }} value</p>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { getMarket } from '@/lib/mockData.js'

const props = defineProps({
  position: { type: Object, required: true },
})

const market = computed(() => getMarket(props.position.marketId))
const currentPrice = computed(() => {
  if (!market.value) return props.position.avgPrice
  return props.position.side === 'yes' ? market.value.yesPrice : 1 - market.value.yesPrice
})
const currentValue = computed(() => props.position.shares * currentPrice.value)
const costBasis = computed(() => props.position.shares * props.position.avgPrice)
const pnl = computed(() => currentValue.value - costBasis.value)
</script>
