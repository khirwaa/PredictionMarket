<template>
  <div class="max-w-6xl mx-auto px-4 py-8">
    <div class="mb-8">
      <h1 class="text-3xl font-bold text-white">Markets</h1>
      <p class="text-slate-400 mt-1">Trade on real-world outcomes.</p>
    </div>

    <!-- Category filter -->
    <div class="flex items-center gap-2 mb-6 flex-wrap">
      <button
        v-for="cat in categories"
        :key="cat"
        :class="[
          'px-4 py-1.5 rounded-full text-sm font-medium transition-all border',
          activeCategory === cat
            ? 'bg-brand/20 border-brand/50 text-brand-light'
            : 'bg-surface-raised border-surface-border text-slate-400 hover:text-white',
        ]"
        @click="activeCategory = cat"
      >
        {{ cat }}
      </button>
    </div>

    <!-- Grid -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      <MarketCard
        v-for="market in filteredMarkets"
        :key="market.id"
        :market="market"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { MARKETS } from '@/lib/mockData.js'
import MarketCard from '@/components/MarketCard.vue'

const categories = ['All', ...new Set(MARKETS.map((m) => m.category))]
const activeCategory = ref('All')

const filteredMarkets = computed(() =>
  activeCategory.value === 'All'
    ? MARKETS
    : MARKETS.filter((m) => m.category === activeCategory.value)
)
</script>
