export const MARKETS = [
  {
    id: 'btc-200k-2025',
    title: 'Will Bitcoin reach $200K before January 2026?',
    category: 'Crypto',
    description:
      'Resolves YES if the BTC/USD price on any major exchange exceeds $200,000 at any point before January 1, 2026.',
    yesPrice: 0.52,
    volume: 1_240_000,
    liquidity: 320_000,
    closesAt: '2025-12-31',
    priceHistory: [0.38, 0.41, 0.45, 0.47, 0.50, 0.48, 0.52],
  },
  {
    id: 'us-recession-2025',
    title: 'Will the US avoid a recession in 2025?',
    category: 'Economics',
    description:
      'Resolves YES if no two consecutive quarters of negative GDP growth are officially recorded for the US in calendar year 2025.',
    yesPrice: 0.65,
    volume: 892_000,
    liquidity: 210_000,
    closesAt: '2025-12-31',
    priceHistory: [0.70, 0.68, 0.72, 0.66, 0.63, 0.67, 0.65],
  },
  {
    id: 'openai-gpt5-2025',
    title: 'Will OpenAI publicly release GPT-5 in 2025?',
    category: 'AI',
    description:
      'Resolves YES if OpenAI releases a model officially named or marketed as GPT-5 to the general public before December 31, 2025.',
    yesPrice: 0.78,
    volume: 2_100_000,
    liquidity: 540_000,
    closesAt: '2025-12-31',
    priceHistory: [0.60, 0.65, 0.70, 0.73, 0.76, 0.77, 0.78],
  },
  {
    id: 'apple-stock-300',
    title: 'Will Apple stock ($AAPL) hit $300 by end of 2025?',
    category: 'Stocks',
    description:
      'Resolves YES if AAPL closes at or above $300.00 on any trading day before December 31, 2025.',
    yesPrice: 0.41,
    volume: 760_000,
    liquidity: 190_000,
    closesAt: '2025-12-31',
    priceHistory: [0.35, 0.37, 0.40, 0.38, 0.42, 0.40, 0.41],
  },
  {
    id: 'eth-etf-approved',
    title: 'Will a spot Ethereum ETF launch in the US in 2025?',
    category: 'Crypto',
    description:
      'Resolves YES if a US-listed spot Ethereum ETF begins trading on a regulated US exchange before December 31, 2025.',
    yesPrice: 0.85,
    volume: 3_400_000,
    liquidity: 870_000,
    closesAt: '2025-12-31',
    priceHistory: [0.60, 0.68, 0.74, 0.79, 0.82, 0.83, 0.85],
  },
  {
    id: 'fed-rate-cut-2025',
    title: 'Will the Fed cut rates at least twice in 2025?',
    category: 'Economics',
    description:
      'Resolves YES if the Federal Reserve reduces the federal funds rate target range by at least two 25 bps cuts in calendar year 2025.',
    yesPrice: 0.60,
    volume: 1_050_000,
    liquidity: 280_000,
    closesAt: '2025-12-31',
    priceHistory: [0.72, 0.70, 0.68, 0.63, 0.58, 0.61, 0.60],
  },
]

export function getMarket(id) {
  return MARKETS.find((m) => m.id === id) ?? null
}

export function formatUSD(n) {
  if (n >= 1_000_000) return `$${(n / 1_000_000).toFixed(2)}M`
  if (n >= 1_000) return `$${(n / 1_000).toFixed(1)}K`
  return `$${n.toFixed(2)}`
}

export function formatPct(n) {
  return `${Math.round(n * 100)}%`
}
