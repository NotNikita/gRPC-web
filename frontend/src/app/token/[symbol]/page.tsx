import Link from "next/link";
import { getTokenSummary } from "@/lib/grpc/nodeClient";

type Props = {
  params: Promise<{ symbol: string }>;
};

export const dynamic = "force-dynamic";

export default async function TokenPage({ params }: Props) {
  const { symbol } = await params;
  const normalized = symbol.toUpperCase();

  let token = null;
  let error = "";
  try {
    token = await getTokenSummary(normalized);
  } catch {
    error = "Failed to load token summary from gRPC backend.";
  }

  return (
    <main className="screen">
      <header className="titleRow">
        <div>
          <h1>Token: {normalized}</h1>
          <p>Minimal token page powered by unary gRPC request.</p>
        </div>
        <Link href="/" className="backLink">
          Back to dashboard
        </Link>
      </header>

      <section className="panel">
        {error ? <p className="errorText">{error}</p> : null}
        {!token && !error ? <p>Token not found.</p> : null}
        {token ? (
          <div className="tokenGrid">
            <div>
              <strong>Name</strong>
              <p>{token.name}</p>
            </div>
            <div>
              <strong>Symbol</strong>
              <p>{token.symbol}</p>
            </div>
            <div>
              <strong>Latest Price</strong>
              <p>${token.priceUsd.toFixed(2)} USD</p>
            </div>
            <div>
              <strong>Updated</strong>
              <p>{new Date(token.updatedAtMs).toLocaleString()}</p>
            </div>
          </div>
        ) : null}
      </section>
    </main>
  );
}
