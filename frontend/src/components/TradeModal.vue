<template>
  <Teleport to="body">
    <Transition name="modal">
      <div
        v-if="modelValue"
        class="fixed inset-0 z-50 flex items-end sm:items-center justify-center p-4"
        @click.self="$emit('update:modelValue', false)"
      >
        <div class="absolute inset-0 bg-black/60 backdrop-blur-sm" @click="$emit('update:modelValue', false)"></div>

        <div class="relative w-full max-w-md bg-surface-card border border-surface-border rounded-2xl shadow-2xl overflow-hidden">
          <!-- Header -->
          <div class="px-6 py-4 border-b border-surface-border flex items-center justify-between">
            <h2 class="font-semibold text-white">Place Trade</h2>
            <button class="text-slate-500 hover:text-white transition-colors" @click="$emit('update:modelValue', false)">
              <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
                <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>

          <div class="px-6 py-5 space-y-5">
            <!-- Market title -->
            <p class="text-sm text-slate-300 leading-snug line-clamp-2">{{ market.title }}</p>

            <!-- YES / NO toggle -->
            <div>
              <label class="block text-xs text-slate-500 mb-2 uppercase tracking-wide">Outcome</label>
              <div class="grid grid-cols-2 gap-2">
                <button
                  :class="[
                    'py-3 rounded-xl font-semibold text-sm transition-all border',
                    side === 'yes'
                      ? 'bg-yes/20 border-yes text-yes'
                      : 'bg-surface-raised border-surface-border text-slate-400 hover:border-yes/40',
                  ]"
                  @click="side = 'yes'"
                >
                  YES &nbsp;{{ formatPct(market.yesPrice) }}
                </button>
                <button
                  :class="[
                    'py-3 rounded-xl font-semibold text-sm transition-all border',
                    side === 'no'
                      ? 'bg-no/20 border-no text-no'
                      : 'bg-surface-raised border-surface-border text-slate-400 hover:border-no/40',
                  ]"
                  @click="side = 'no'"
                >
                  NO &nbsp;{{ formatPct(1 - market.yesPrice) }}
                </button>
              </div>
            </div>

            <!-- Amount -->
            <div>
              <label class="block text-xs text-slate-500 mb-2 uppercase tracking-wide">Amount (USDC)</label>
              <div class="relative">
                <span class="absolute left-4 top-1/2 -translate-y-1/2 text-slate-500 text-sm">$</span>
                <input
                  v-model.number="amount"
                  type="number"
                  min="1"
                  step="1"
                  class="input-field pl-7"
                  placeholder="0"
                />
              </div>
              <div class="flex gap-2 mt-2">
                <button
                  v-for="q in [10, 50, 100, 500]"
                  :key="q"
                  class="flex-1 py-1.5 text-xs rounded-lg bg-surface-raised border border-surface-border text-slate-400 hover:text-white transition-colors"
                  @click="amount = q"
                >
                  ${{ q }}
                </button>
              </div>
            </div>

            <!-- Summary -->
            <div class="bg-surface-raised rounded-xl px-4 py-3 space-y-2 text-sm">
              <div class="flex justify-between text-slate-400">
                <span>Price per share</span>
                <span class="text-white font-mono">${{ sharePrice.toFixed(3) }}</span>
              </div>
              <div class="flex justify-between text-slate-400">
                <span>Shares received</span>
                <span class="text-white font-mono">{{ sharesOut.toFixed(2) }}</span>
              </div>
              <div class="flex justify-between text-slate-400">
                <span>Max payout</span>
                <span class="font-mono" :class="side === 'yes' ? 'text-yes' : 'text-no'">
                  ${{ sharesOut.toFixed(2) }}
                </span>
              </div>
              <div class="border-t border-surface-border pt-2 flex justify-between font-semibold">
                <span class="text-slate-300">Potential profit</span>
                <span class="text-yes font-mono">+${{ potentialProfit.toFixed(2) }}</span>
              </div>
            </div>

            <!-- Submit -->
            <button
              class="w-full py-3 rounded-xl font-semibold text-sm transition-all border active:scale-95 disabled:opacity-40 disabled:cursor-not-allowed"
              :class="
                side === 'yes'
                  ? 'bg-yes/20 border-yes text-yes hover:bg-yes/30'
                  : 'bg-no/20 border-no text-no hover:bg-no/30'
              "
              :disabled="!amount || amount <= 0"
              @click="submitTrade"
            >
              Buy {{ side.toUpperCase() }} — ${{ amount || 0 }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref, computed } from 'vue'
import { usePositionsStore } from '@/stores/positions.js'
import { formatPct } from '@/lib/mockData.js'

const props = defineProps({
  modelValue: { type: Boolean, required: true },
  market: { type: Object, required: true },
})
const emit = defineEmits(['update:modelValue', 'traded'])

const positions = usePositionsStore()
const side = ref('yes')
const amount = ref(50)

const sharePrice = computed(() =>
  side.value === 'yes' ? props.market.yesPrice : 1 - props.market.yesPrice
)
const sharesOut = computed(() => (amount.value > 0 ? amount.value / sharePrice.value : 0))
const potentialProfit = computed(() => Math.max(0, sharesOut.value - (amount.value || 0)))

function submitTrade() {
  if (!amount.value || amount.value <= 0) return
  positions.addTrade({
    marketId: props.market.id,
    side: side.value,
    shares: sharesOut.value,
    price: sharePrice.value,
  })
  emit('update:modelValue', false)
  emit('traded', { side: side.value, amount: amount.value, shares: sharesOut.value })
  amount.value = 50
}
</script>

<style scoped>
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.2s ease;
}
.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}
</style>
