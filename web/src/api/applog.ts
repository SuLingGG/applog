import { http } from "@/utils/http";

/** 设备列表（GET /api/v1/devices） */
export interface DeviceRow {
  sender: string;
  schema_version?: number;
  engine?: string;
  rulepack?: string;
  app_top_n?: number;
  geoip?: string;
  sampling?: Record<string, number>;
  capabilities_by_type?: Record<string, unknown>;
  first_seen?: string;
  last_seen?: string;
}

export interface DevicesResult {
  rows: DeviceRow[];
}

/** 总览 KPI */
export interface OverviewKpi {
  bytes_in?: number;
  bytes_out?: number;
  bytes_total?: number;
  pkts?: number;
  flows?: number;
  sessions?: number;
  dns?: number;
  traffic?: number;
  devices?: number;
  apps?: number;
  domains?: number;
  peak_in_bps?: number;
  peak_out_bps?: number;
  avg_in_bps?: number;
  avg_out_bps?: number;
  peak_conns?: number;
}

export interface TrendRow {
  ts: string;
  bytes_in?: number;
  bytes_out?: number;
  conns?: number;
}

export interface TopRow {
  key: string;
  label: string;
  app_id?: number;
  bytes_in?: number;
  bytes_out?: number;
  bytes_total?: number;
  pkts?: number;
  flows?: number;
  conns_max?: number;
  rate_in_max?: number;
  rate_out_max?: number;
  samples?: number;
}

export interface ProtocolRow {
  key: string;
  label: string;
  bytes_total?: number;
}

export interface OverviewResult {
  from: string;
  to: string;
  interval: string;
  sampling: Record<string, number>;
  sampled: boolean;
  kpi: OverviewKpi;
  trend: TrendRow[];
  top_apps: TopRow[];
  top_domains: TopRow[];
  top_peers: TopRow[];
  top_devs: TopRow[];
  protocols: ProtocolRow[];
}

export type TopDim = "app" | "domain" | "peer" | "dev" | "port";
export type TopMetric =
  | "bytes"
  | "bytes_in"
  | "bytes_out"
  | "pkts"
  | "flows"
  | "conns"
  | "rate";

export interface TopParams {
  dim: TopDim;
  metric: TopMetric;
  from: string;
  to: string;
  sender?: string;
  search?: string;
  page: number;
  limit: number;
}

export interface TopResult {
  total: number;
  page: number;
  limit: number;
  rows: TopRow[];
}

/** 会话行（GET /api/v1/sessions） */
export interface SessionRow {
  id: number;
  ts: string | number;
  end_ts?: string | number;
  dev?: string;
  peer?: string;
  ipver?: number;
  proto?: number;
  sport?: number;
  dport?: number;
  app_id?: number;
  app_name?: string;
  app_name_zh?: string;
  app_category?: string;
  domain?: string;
  pkts_c2s?: number;
  pkts_s2c?: number;
  bytes_c2s?: number;
  bytes_s2c?: number;
  bytes_total?: number;
  dur_ms?: number;
  first_seen_ms?: number;
  last_seen_ms?: number;
  tcp_state?: number;
  rtt_us?: number;
  clnt_us?: number;
  mss?: number;
  retrans_c2s?: number;
  retrans_s2c?: number;
  ifname?: string;
  mac?: string;
  sender?: string;
}

export interface SessionsParams {
  from: string;
  to: string;
  sender?: string;
  dev?: string;
  peer?: string;
  domain?: string;
  app_id?: number | string;
  proto?: number | string;
  sport?: number | string;
  dport?: number | string;
  min_bytes?: number | string;
  limit?: number;
  cursor?: string;
}

export interface SessionsResult {
  rows: SessionRow[];
  next_cursor: string;
  has_more: boolean;
}

/** 去掉 undefined / null / 空字符串，避免向后端传空参数 */
function cleanParams(params: object): Record<string, unknown> {
  const source = params as Record<string, unknown>;
  const out: Record<string, unknown> = {};
  Object.keys(source).forEach(key => {
    const value = source[key];
    if (value !== undefined && value !== null && value !== "") {
      out[key] = value;
    }
  });
  return out;
}

export const getDevices = () =>
  http.request<DevicesResult>("get", "/api/v1/devices");

export const getOverview = (params: {
  from: string;
  to: string;
  sender?: string;
}) =>
  http.request<OverviewResult>("get", "/api/v1/overview", {
    params: cleanParams(params)
  });

export const getTop = (params: TopParams) =>
  http.request<TopResult>("get", "/api/v1/top", {
    params: cleanParams(params)
  });

export const getSessions = (params: SessionsParams) =>
  http.request<SessionsResult>("get", "/api/v1/sessions", {
    params: cleanParams(params)
  });
