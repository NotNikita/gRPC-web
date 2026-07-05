"use client";

import { CryptoMarketServiceClient } from "@/gen/crypto/v1/PriceServiceClientPb";
import { StreamMarketRequest } from "@/gen/crypto/v1/price_pb";
import type { TokenView } from "@/lib/models";

export function startMarketStream(
  symbols: string[],
  onToken: (token: TokenView) => void,
  onError: (message: string) => void,
): () => void {
  const endpoint =
    process.env.NEXT_PUBLIC_GRPC_WEB_ENDPOINT ?? "http://localhost:8080";
  const client = new CryptoMarketServiceClient(endpoint, null, null);

  const request = new StreamMarketRequest();
  request.setSymbolsList(symbols);
  request.setIntervalMs(1500);

  const stream = client.streamMarket(request, {});
  stream.on("data", (update) => {
    const raw = update.getToken()?.toObject();
    if (!raw) {
      return;
    }

    onToken({
      symbol: raw.symbol,
      name: raw.name,
      priceUsd: raw.priceUsd,
      updatedAtMs: raw.updatedAtMs,
      source: raw.source,
      change1hPct: raw.change1hPct,
      change24hPct: raw.change24hPct,
      change7dPct: raw.change7dPct,
      volume24hUsd: raw.volume24hUsd,
      marketCapUsd: raw.marketCapUsd,
    });
  });

  stream.on("error", (err) => {
    onError(err.message || "stream error");
  });

  return () => {
    stream.cancel();
  };
}
