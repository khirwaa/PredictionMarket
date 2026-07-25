import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { getMarket } from '@/lib/mockData.js'

export const usePositionsStore = defineStore('positions', () => {
  const positions = ref([])
  const tradeHistory = ref([])

  const totalValue = computed(() =>
    positions.value.reduce((sum, p) => {
      const market = getMarket(p.marketId)
      if (!market) return sum
      const price = p.side === 'yes' ? market.yesPrice : 1 - market.yesPrice
      return sum + p.shares * price
    }, 0)
  )

  const totalCost = computed(() =>
    positions.value.reduce((sum, p) => sum + p.shares * p.avgPrice, 0)
  )

  const totalPnL = computed(() => totalValue.value - totalCost.value)

  function addTrade({ marketId, side, shares, price }) {
    const existing = positions.value.find((p) => p.marketId === marketId && p.side === side)
    if (existing) {
      const prevCost = existing.shares * existing.avgPrice
      existing.shares += shares
      existing.avgPrice = (prevCost + shares * price) / existing.shares
    } else {
      positions.value.push({ marketId, side, shares, avgPrice: price, timestamp: Date.now() })
    }
    tradeHistory.value.unshift({ marketId, side, shares, price, timestamp: Date.now() })
  }

  function getPosition(marketId) {
    return positions.value.filter((p) => p.marketId === marketId)
  }

  return { positions, tradeHistory, totalValue, totalCost, totalPnL, addTrade, getPosition }
})
