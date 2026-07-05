import LivePriceTable from "@/components/LivePriceTable";
import { getDashboardSnapshot } from "@/lib/grpc/nodeClient";
import { DEFAULT_SYMBOLS } from "@/lib/models";
import type { TokenView } from "@/lib/models";

export const dynamic = "force-dynamic";

export default async function Home() {
  let tokens: TokenView[] = [];
  let error = "";

  try {
    tokens = await getDashboardSnapshot(DEFAULT_SYMBOLS);
  } catch {
    error =
      "Initial unary request failed. Check backend, Envoy, and gRPC target config.";
  }

  return (
    <main className="screen">
      <header className="titleRow">
        <div>
          <h1>Crypto Live Dashboard</h1>
          <p>
            SSR seeded by unary gRPC request, then hydrated with gRPC-web stream
            updates.
          </p>
        </div>
      </header>

      {error ? <p className="errorText">{error}</p> : null}
      <LivePriceTable initialTokens={tokens} />
    </main>
  );
}
