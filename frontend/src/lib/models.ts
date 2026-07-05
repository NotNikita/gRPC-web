export type TokenView = {
  symbol: string;
  name: string;
  priceUsd: number;
  updatedAtMs: number;
  source: string;
  change1hPct: number;
  change24hPct: number;
  change7dPct: number;
  volume24hUsd: number;
  marketCapUsd: number;
};

export const DEFAULT_SYMBOLS: string[] = [];
