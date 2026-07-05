import * as jspb from 'google-protobuf'



export class GetDashboardSnapshotRequest extends jspb.Message {
  getSymbolsList(): Array<string>;
  setSymbolsList(value: Array<string>): GetDashboardSnapshotRequest;
  clearSymbolsList(): GetDashboardSnapshotRequest;
  addSymbols(value: string, index?: number): GetDashboardSnapshotRequest;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): GetDashboardSnapshotRequest.AsObject;
  static toObject(includeInstance: boolean, msg: GetDashboardSnapshotRequest): GetDashboardSnapshotRequest.AsObject;
  static serializeBinaryToWriter(message: GetDashboardSnapshotRequest, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): GetDashboardSnapshotRequest;
  static deserializeBinaryFromReader(message: GetDashboardSnapshotRequest, reader: jspb.BinaryReader): GetDashboardSnapshotRequest;
}

export namespace GetDashboardSnapshotRequest {
  export type AsObject = {
    symbolsList: Array<string>;
  };
}

export class GetDashboardSnapshotResponse extends jspb.Message {
  getTokensList(): Array<TokenSummary>;
  setTokensList(value: Array<TokenSummary>): GetDashboardSnapshotResponse;
  clearTokensList(): GetDashboardSnapshotResponse;
  addTokens(value?: TokenSummary, index?: number): TokenSummary;

  getGeneratedAtMs(): number;
  setGeneratedAtMs(value: number): GetDashboardSnapshotResponse;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): GetDashboardSnapshotResponse.AsObject;
  static toObject(includeInstance: boolean, msg: GetDashboardSnapshotResponse): GetDashboardSnapshotResponse.AsObject;
  static serializeBinaryToWriter(message: GetDashboardSnapshotResponse, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): GetDashboardSnapshotResponse;
  static deserializeBinaryFromReader(message: GetDashboardSnapshotResponse, reader: jspb.BinaryReader): GetDashboardSnapshotResponse;
}

export namespace GetDashboardSnapshotResponse {
  export type AsObject = {
    tokensList: Array<TokenSummary.AsObject>;
    generatedAtMs: number;
  };
}

export class StreamMarketRequest extends jspb.Message {
  getSymbolsList(): Array<string>;
  setSymbolsList(value: Array<string>): StreamMarketRequest;
  clearSymbolsList(): StreamMarketRequest;
  addSymbols(value: string, index?: number): StreamMarketRequest;

  getIntervalMs(): number;
  setIntervalMs(value: number): StreamMarketRequest;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): StreamMarketRequest.AsObject;
  static toObject(includeInstance: boolean, msg: StreamMarketRequest): StreamMarketRequest.AsObject;
  static serializeBinaryToWriter(message: StreamMarketRequest, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): StreamMarketRequest;
  static deserializeBinaryFromReader(message: StreamMarketRequest, reader: jspb.BinaryReader): StreamMarketRequest;
}

export namespace StreamMarketRequest {
  export type AsObject = {
    symbolsList: Array<string>;
    intervalMs: number;
  };
}

export class MarketUpdate extends jspb.Message {
  getToken(): TokenSummary | undefined;
  setToken(value?: TokenSummary): MarketUpdate;
  hasToken(): boolean;
  clearToken(): MarketUpdate;

  getGeneratedAtMs(): number;
  setGeneratedAtMs(value: number): MarketUpdate;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): MarketUpdate.AsObject;
  static toObject(includeInstance: boolean, msg: MarketUpdate): MarketUpdate.AsObject;
  static serializeBinaryToWriter(message: MarketUpdate, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): MarketUpdate;
  static deserializeBinaryFromReader(message: MarketUpdate, reader: jspb.BinaryReader): MarketUpdate;
}

export namespace MarketUpdate {
  export type AsObject = {
    token?: TokenSummary.AsObject;
    generatedAtMs: number;
  };
}

export class GetTokenSummaryRequest extends jspb.Message {
  getSymbol(): string;
  setSymbol(value: string): GetTokenSummaryRequest;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): GetTokenSummaryRequest.AsObject;
  static toObject(includeInstance: boolean, msg: GetTokenSummaryRequest): GetTokenSummaryRequest.AsObject;
  static serializeBinaryToWriter(message: GetTokenSummaryRequest, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): GetTokenSummaryRequest;
  static deserializeBinaryFromReader(message: GetTokenSummaryRequest, reader: jspb.BinaryReader): GetTokenSummaryRequest;
}

export namespace GetTokenSummaryRequest {
  export type AsObject = {
    symbol: string;
  };
}

export class GetTokenSummaryResponse extends jspb.Message {
  getToken(): TokenSummary | undefined;
  setToken(value?: TokenSummary): GetTokenSummaryResponse;
  hasToken(): boolean;
  clearToken(): GetTokenSummaryResponse;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): GetTokenSummaryResponse.AsObject;
  static toObject(includeInstance: boolean, msg: GetTokenSummaryResponse): GetTokenSummaryResponse.AsObject;
  static serializeBinaryToWriter(message: GetTokenSummaryResponse, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): GetTokenSummaryResponse;
  static deserializeBinaryFromReader(message: GetTokenSummaryResponse, reader: jspb.BinaryReader): GetTokenSummaryResponse;
}

export namespace GetTokenSummaryResponse {
  export type AsObject = {
    token?: TokenSummary.AsObject;
  };
}

export class TokenSummary extends jspb.Message {
  getSymbol(): string;
  setSymbol(value: string): TokenSummary;

  getName(): string;
  setName(value: string): TokenSummary;

  getPriceUsd(): number;
  setPriceUsd(value: number): TokenSummary;

  getUpdatedAtMs(): number;
  setUpdatedAtMs(value: number): TokenSummary;

  getSource(): string;
  setSource(value: string): TokenSummary;

  getChange1hPct(): number;
  setChange1hPct(value: number): TokenSummary;

  getChange24hPct(): number;
  setChange24hPct(value: number): TokenSummary;

  getChange7dPct(): number;
  setChange7dPct(value: number): TokenSummary;

  getVolume24hUsd(): number;
  setVolume24hUsd(value: number): TokenSummary;

  getMarketCapUsd(): number;
  setMarketCapUsd(value: number): TokenSummary;

  serializeBinary(): Uint8Array;
  toObject(includeInstance?: boolean): TokenSummary.AsObject;
  static toObject(includeInstance: boolean, msg: TokenSummary): TokenSummary.AsObject;
  static serializeBinaryToWriter(message: TokenSummary, writer: jspb.BinaryWriter): void;
  static deserializeBinary(bytes: Uint8Array): TokenSummary;
  static deserializeBinaryFromReader(message: TokenSummary, reader: jspb.BinaryReader): TokenSummary;
}

export namespace TokenSummary {
  export type AsObject = {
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
}

