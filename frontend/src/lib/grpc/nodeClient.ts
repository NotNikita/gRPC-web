import path from "node:path";
import grpc from "@grpc/grpc-js";
import protoLoader from "@grpc/proto-loader";
import type { TokenView } from "@/lib/models";

type DashboardResponse = {
  tokens?: unknown[];
  tokensList?: unknown[];
};

type TokenResponse = {
  token?: unknown;
};

type GrpcClient = {
  getDashboardSnapshot: (
    req: { symbols: string[] },
    cb: (err: grpc.ServiceError | null, resp: DashboardResponse) => void,
  ) => void;
  getTokenSummary: (
    req: { symbol: string },
    cb: (err: grpc.ServiceError | null, resp: TokenResponse) => void,
  ) => void;
};

let cachedClient: GrpcClient | null = null;

function resolveProtoPath(): string {
  if (process.env.PROTO_FILE_PATH) {
    return process.env.PROTO_FILE_PATH;
  }
  return path.resolve(process.cwd(), "../proto/crypto/v1/price.proto");
}

function resolveGrpcClient(): GrpcClient {
  if (cachedClient) {
    return cachedClient;
  }

  const protoPath = resolveProtoPath();
  const packageDefinition = protoLoader.loadSync(protoPath, {
    keepCase: false,
    longs: String,
    enums: String,
    defaults: true,
    oneofs: true,
  });

  const packageObject = grpc.loadPackageDefinition(
    packageDefinition,
  ) as unknown as {
    crypto: {
      v1: {
        CryptoMarketService: new (
          address: string,
          credentials: grpc.ChannelCredentials,
        ) => GrpcClient;
      };
    };
  };

  const target = process.env.GRPC_SERVER_ADDR ?? "localhost:50051";
  cachedClient = new packageObject.crypto.v1.CryptoMarketService(
    target,
    grpc.credentials.createInsecure(),
  );

  return cachedClient;
}

function normalizeToken(raw: unknown): TokenView | null {
  if (!raw || typeof raw !== "object") {
    return null;
  }

  const token = raw as {
    symbol?: string;
    name?: string;
    priceUsd?: number;
    updatedAtMs?: number | string;
    source?: string;
    change1hPct?: number;
    change24hPct?: number;
    change7dPct?: number;
    volume24hUsd?: number;
    marketCapUsd?: number;
  };

  if (!token.symbol || !token.name) {
    return null;
  }

  const updatedAtMs = Number(token.updatedAtMs ?? Date.now());
  return {
    symbol: token.symbol,
    name: token.name,
    priceUsd: Number(token.priceUsd ?? 0),
    updatedAtMs: Number.isFinite(updatedAtMs) ? updatedAtMs : Date.now(),
    source: token.source || "unknown",
    change1hPct: Number(token.change1hPct ?? 0),
    change24hPct: Number(token.change24hPct ?? 0),
    change7dPct: Number(token.change7dPct ?? 0),
    volume24hUsd: Number(token.volume24hUsd ?? 0),
    marketCapUsd: Number(token.marketCapUsd ?? 0),
  };
}

export async function getDashboardSnapshot(
  symbols: string[],
): Promise<TokenView[]> {
  const client = resolveGrpcClient();

  return new Promise((resolve, reject) => {
    client.getDashboardSnapshot({ symbols }, (err, resp) => {
      if (err) {
        reject(err);
        return;
      }

      const rawTokens = resp.tokens ?? resp.tokensList ?? [];
      const tokens = rawTokens
        .map(normalizeToken)
        .filter((value): value is TokenView => Boolean(value));
      resolve(tokens);
    });
  });
}

export async function getTokenSummary(
  symbol: string,
): Promise<TokenView | null> {
  const client = resolveGrpcClient();

  return new Promise((resolve, reject) => {
    client.getTokenSummary({ symbol }, (err, resp) => {
      if (err) {
        reject(err);
        return;
      }

      resolve(normalizeToken(resp.token));
    });
  });
}
