"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { startMarketStream } from "@/lib/grpc/browserClient";
import type { TokenView } from "@/lib/models";

type Props = {
  initialTokens: TokenView[];
};

type SortKey =
  | "symbol"
  | "priceUsd"
  | "change1hPct"
  | "change24hPct"
  | "change7dPct"
  | "volume24hUsd"
  | "marketCapUsd";

type SortState = {
  key: SortKey;
  direction: "asc" | "desc";
};

export default function LivePriceTable({ initialTokens }: Props) {
  const [tokensBySymbol, setTokensBySymbol] = useState<
    Record<string, TokenView>
  >(() =>
    Object.fromEntries(
      initialTokens.map((token) => [token.symbol.toUpperCase(), token]),
    ),
  );
  const [streamError, setStreamError] = useState("");
  const [sortState, setSortState] = useState<SortState>({
    key: "marketCapUsd",
    direction: "desc",
  });

  const symbols = useMemo(
    () => initialTokens.map((token) => token.symbol.toUpperCase()),
    [initialTokens],
  );

  useEffect(() => {
    const stop = startMarketStream(
      symbols,
      (nextToken) => {
        setTokensBySymbol((prev) => ({
          ...prev,
          [nextToken.symbol.toUpperCase()]: nextToken,
        }));
      },
      (message) => {
        setStreamError(message);
      },
    );

    return () => stop();
  }, [symbols]);

  const rows = useMemo(() => {
    const list = Object.values(tokensBySymbol);
    const directionFactor = sortState.direction === "asc" ? 1 : -1;

    return list.sort((a, b) => {
      if (sortState.key === "symbol") {
        return directionFactor * a.symbol.localeCompare(b.symbol);
      }

      return directionFactor * (a[sortState.key] - b[sortState.key]);
    });
  }, [sortState, tokensBySymbol]);

  function onSort(nextKey: SortKey) {
    setSortState((prev) => {
      if (prev.key === nextKey) {
        return {
          key: nextKey,
          direction: prev.direction === "asc" ? "desc" : "asc",
        };
      }

      return {
        key: nextKey,
        direction: "desc",
      };
    });
  }

  function sortIndicator(key: SortKey) {
    if (sortState.key !== key) {
      return "";
    }
    return sortState.direction === "asc" ? " ↑" : " ↓";
  }

  function formatPercent(value: number) {
    const sign = value > 0 ? "+" : "";
    return `${sign}${value.toFixed(2)}%`;
  }

  function formatCompactUSD(value: number) {
    return new Intl.NumberFormat("en-US", {
      notation: "compact",
      maximumFractionDigits: 2,
    }).format(value);
  }

  return (
    <section className="panel">
      <div className="panelHeader">
        <h2>Live Market</h2>
        <p>Initial data is SSR. Prices update via gRPC-web streaming.</p>
      </div>

      {streamError ? <p className="errorText">Stream: {streamError}</p> : null}

      <div className="tableWrap">
        <table className="marketTable">
          <colgroup>
            <col style={{ width: "96px" }} />
            <col style={{ width: "90px" }} />
            <col style={{ width: "70px" }} />
            <col style={{ width: "70px" }} />
            <col style={{ width: "70px" }} />
            <col style={{ width: "120px" }} />
            <col style={{ width: "120px" }} />
          </colgroup>
          <thead>
            <tr>
              <th>
                <button
                  type="button"
                  className="sortBtn"
                  onClick={() => onSort("symbol")}
                >
                  Coin{sortIndicator("symbol")}
                </button>
              </th>
              <th>
                <button
                  type="button"
                  className="sortBtn"
                  onClick={() => onSort("priceUsd")}
                >
                  Price{sortIndicator("priceUsd")}
                </button>
              </th>
              <th>
                <button
                  type="button"
                  className="sortBtn"
                  onClick={() => onSort("change1hPct")}
                >
                  1h{sortIndicator("change1hPct")}
                </button>
              </th>
              <th>
                <button
                  type="button"
                  className="sortBtn"
                  onClick={() => onSort("change24hPct")}
                >
                  24h{sortIndicator("change24hPct")}
                </button>
              </th>
              <th>
                <button
                  type="button"
                  className="sortBtn"
                  onClick={() => onSort("change7dPct")}
                >
                  7d{sortIndicator("change7dPct")}
                </button>
              </th>
              <th>
                <button
                  type="button"
                  className="sortBtn"
                  onClick={() => onSort("volume24hUsd")}
                >
                  24h Volume{sortIndicator("volume24hUsd")}
                </button>
              </th>
              <th>
                <button
                  type="button"
                  className="sortBtn"
                  onClick={() => onSort("marketCapUsd")}
                >
                  Market Cap{sortIndicator("marketCapUsd")}
                </button>
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((token) => (
              <tr key={token.symbol}>
                <td>
                  <Link href={`/token/${token.symbol.toLowerCase()}`}>
                    {token.symbol}
                  </Link>
                </td>
                <td>${token.priceUsd.toFixed(2)}</td>
                <td className={token.change1hPct >= 0 ? "up" : "down"}>
                  {formatPercent(token.change1hPct)}
                </td>
                <td className={token.change24hPct >= 0 ? "up" : "down"}>
                  {formatPercent(token.change24hPct)}
                </td>
                <td className={token.change7dPct >= 0 ? "up" : "down"}>
                  {formatPercent(token.change7dPct)}
                </td>
                <td>${formatCompactUSD(token.volume24hUsd)}</td>
                <td>${formatCompactUSD(token.marketCapUsd)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}
