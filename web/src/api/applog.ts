import { http } from "@/utils/http";
import { formatToken, getToken } from "@/utils/auth";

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

/** ip 快照里的设备资产（主机名/MAC/网桥/在线状态）。 */
export interface AssetRow {
  sender: string;
  dev: string;
  hostname?: string;
  mac?: string;
  bridge?: string;
  vendor?: string;
  vlan?: number;
  ipver?: number;
  inblacklist?: number;
  online_ms?: number;
  live?: number;
  conns?: number;
  in_bytes?: number;
  out_bytes?: number;
  in_bps?: number;
  out_bps?: number;
  in_bps_1s?: number;
  out_bps_1s?: number;
  in_bps_60s?: number;
  out_bps_60s?: number;
  rate_1s_valid?: number;
  rate_60s_valid?: number;
  last_ts: string;
  /** 最近 24h 内最后一条 flow 时间；仅用于在线判定辅助。 */
  last_flow_ts?: string;
}

export const getAssets = (params: { sender?: string; search?: string; limit?: number }) =>
  http.request<{ rows: AssetRow[] }>("get", "/api/v1/assets", {
    params: cleanParams(params)
  });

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
  app_category?: string;
  bytes_in?: number;
  bytes_out?: number;
  bytes_total?: number;
  pkts?: number;
  flows?: number;
  hits?: number;
  conns_max?: number;
  rate_in_max?: number;
  rate_out_max?: number;
  avg_in_bps?: number;
  avg_out_bps?: number;
  samples?: number;
  country?: string;
  province?: string;
  city?: string;
  isp?: string;
  geo_iso?: string;
  devices?: number;
  share?: number;
  in_pct?: number;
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
  categories: ProtocolRow[];
}

export type TopDim =
  | "app"
  | "domain"
  | "peer"
  | "dev"
  | "port"
  | "ifname"
  | "country"
  | "district"
  | "isp"
  | "vlan";
export type TopSortField =
  | "bytes_total"
  | "bytes_in"
  | "bytes_out"
  | "pkts"
  | "flows"
  | "conns_max"
  | "rate_in_max"
  | "rate_out_max"
  | "samples";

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
  dev?: string;
  search?: string;
  page: number;
  limit: number;
  sort?: TopSortField | "";
  order?: "asc" | "desc";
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
  flow_id?: string;
  app_source?: string;
  domain_source?: string;
  sni?: string;
  host?: string;
  tls_version?: number;
  vlan?: number;
  close_reason?: string;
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
  country?: string;
  province?: string;
  city?: string;
  district?: string;
  isp?: string;
  asn?: number;
  sender?: string;
}

export interface SessionsParams {
  from: string;
  to: string;
  sender?: string;
  dev?: string;
  peer?: string;
  domain?: string;
  ifname?: string;
  flow_id?: string;
  close_reason?: string;
  app_source?: string;
  domain_source?: string;
  vlan?: number | string;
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
  dev?: string;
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


/** DNS 行（GET /api/v1/dns） */
export interface DnsRow {
  id: number;
  ts: string | number;
  dev?: string;
  peer?: string;
  qname: string;
  qtype?: number;
  a?: string;
  app_id?: number;
  app_name?: string;
  app_category?: string;
  rcode?: number;
  direction?: string;
  dns_id?: number;
  query_ts?: number;
  elapsed_ms?: number;
  status?: string;
  answers_count?: number;
  min_ttl?: number;
  aaaa?: string;
  cname?: string;
  query_size?: number;
  response_size?: number;
  tc?: number;
  mac?: string;
  country?: string;
  province?: string;
  city?: string;
  district?: string;
  isp?: string;
  asn?: number;
  sender?: string;
}

export interface DnsParams {
  from: string;
  to: string;
  sender?: string;
  dev?: string;
  qname?: string;
  app_id?: number | string;
  qtype?: number | string;
  rcode?: number | string;
  direction?: string;
  status?: string;
  limit?: number;
  cursor?: string;
}

export interface DnsResult {
  rows: DnsRow[];
  next_cursor: string;
  has_more: boolean;
}

export const getDNS = (params: DnsParams) =>
  http.request<DnsResult>("get", "/api/v1/dns", {
    params: cleanParams(params)
  });

/** DNS 健康分析（GET /api/v1/dns/health） */
export interface DNSBucketRow {
  key: string;
  hits: number;
}

export interface DNSUPstreamRow {
  peer: string;
  hits: number;
  queries?: number;
  responses?: number;
  timeouts?: number;
  noerror?: number;
  nxdomain: number;
  other: number;
  p50_ms?: number;
  p95_ms?: number;
  country?: string;
  province?: string;
  city?: string;
  isp?: string;
}

export interface DNSFailureRow {
  qname: string;
  hits: number;
  fails: number;
  nxdomain: number;
  devices: number;
}

export interface DNSHealthResult {
  from: string;
  to: string;
  total: number;
  queries?: number;
  responses?: number;
  timeouts?: number;
  paired?: number;
  pairing_rate?: number;
  legacy?: boolean;
  legacy_rows?: number;
  noerror_rate?: number;
  answer_rate?: number;
  empty_answer?: number;
  slow_count?: number;
  p50_ms?: number;
  p95_ms?: number;
  unique_qnames: number;
  devices: number;
  upstreams: number;
  noerror: number;
  nxdomain: number;
  servfail: number;
  refused: number;
  other: number;
  trunc: number;
  any: number;
  qtype_rows: DNSBucketRow[];
  rcode_rows: DNSBucketRow[];
  status_rows: DNSBucketRow[];
  upstream_rows: DNSUPstreamRow[];
  failure_rows: DNSFailureRow[];
}

export interface DNSRepeatRow {
  dev: string;
  qname: string;
  qtype: number;
  hits: number;
  repeats: number;
  first: string;
  last: string;
}

export interface DNSRepeatResult {
  from: string;
  to: string;
  window_seconds: number;
  queries: number;
  repeat_queries: number;
  pairs: number;
  repeated_pairs: number;
  repeat_rate: number;
  rows: DNSRepeatRow[];
}

export const getDNSHealth = (params: { from: string; to: string; sender?: string; limit?: number }) =>
  http.request<DNSHealthResult>("get", "/api/v1/dns/health", {
    params: cleanParams(params)
  });

export const getDNSRepeat = (params: { from: string; to: string; sender?: string; limit?: number }) =>
  http.request<DNSRepeatResult>("get", "/api/v1/dns/repeat", {
    params: cleanParams(params)
  });

/** 策略/阻断事件行（GET /api/v1/traffic） */
export interface TrafficRow {
  id: number;
  ts: string | number;
  schema?: number;
  time?: string;
  phase?: string;
  hit_ts?: number;
  flow_id?: string;
  type?: string;
  action?: string;
  mode?: string;
  policy_id?: number;
  rule_desc?: string;
  sched?: string;
  desc?: string;
  dev?: string;
  dst?: string;
  sport?: number;
  dport?: number;
  proto?: number;
  ipver?: number;
  ifname?: string;
  app_id?: number;
  appname?: string;
  appcname?: string;
  app_category?: string;
  app_cat_id?: number;
  app_flags?: number;
  app_source?: string;
  domain?: string;
  domain_source?: string;
  src_mac?: string;
  src_host?: string;
  country?: string;
  province?: string;
  city?: string;
  district?: string;
  isp?: string;
  asn?: number;
  geo_iso?: string;
  geo_source?: string;
  pipe?: number;
  pipe_name?: string;
  ttl_s?: number;
  pri?: number;
  tos?: number;
  duration_ms?: number;
  first_seen_ms?: number;
  last_seen_ms?: number;
  bytes_c2s?: number;
  bytes_s2c?: number;
  pkts_c2s?: number;
  pkts_s2c?: number;
  rtt_us?: number;
  clnt_us?: number;
  mss?: number;
  retrans_c2s?: number;
  retrans_s2c?: number;
  ja3_known?: number;
  tcp_state?: number;
  rulepack?: string;
  sender?: string;
}

export interface TrafficParams {
  from: string;
  to: string;
  sender?: string;
  dev?: string;
  dst?: string;
  flow_id?: string;
  type?: string;
  action?: string;
  phase?: string;
  mode?: string;
  policy_id?: number | string;
  limit?: number;
  cursor?: string;
}

export interface TrafficResult {
  rows: TrafficRow[];
  next_cursor: string;
  has_more: boolean;
}

export const getTraffic = (params: TrafficParams) =>
  http.request<TrafficResult>("get", "/api/v1/traffic", {
    params: cleanParams(params)
  });

export interface QualityError {
  id: number;
  received_at: string;
  sender?: string;
  type?: string;
  seq?: number;
  reason: string;
}

export interface QualityDev {
  sender: string;
  last_seen: string;
  lag_seconds: number;
  rulepack?: string;
  sampling?: Record<string, number>;
}

export interface FieldCoverageRow {
  sender: string;
  type: string;
  field: string;
  rows: number;
  filled: number;
  fill_rate: number;
  declared: boolean;
}

export interface QualityResult {
  batches: number;
  records: number;
  accepted: number;
  duplicates: number;
  rejected: number;
  expired: number;
  last_batch_at?: string;
  devices: QualityDev[];
  recent_errors: QualityError[];
  field_coverage: FieldCoverageRow[];
}

export const getQuality = (params: { from: string; to: string }) =>
  http.request<QualityResult>("get", "/api/v1/quality", {
    params: cleanParams(params)
  });


/** 触发浏览器下载服务端 CSV；保留 Bearer 鉴权，避免直接开新窗口丢 token。 */
export async function exportCSV(
  path: string,
  params: Record<string, unknown>
): Promise<void> {
  const query = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== "") {
      query.set(key, String(value));
    }
  });
  const token = getToken();
  const res = await fetch(`${path}?${query.toString()}`, {
    headers: token ? { Authorization: formatToken(token) } : undefined
  });
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(text || `导出失败（HTTP ${res.status}）`);
  }
  const blob = await res.blob();
  const disposition = res.headers.get("Content-Disposition") || "";
  const matched = disposition.match(/filename="([^"]+)"/);
  const filename = matched?.[1] || "applog-export.csv";
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}

export type ExportKind = "top" | "sessions" | "dns";

export interface ExportJob {
  id: number;
  created_at: string;
  created_by: string;
  kind: ExportKind;
  params: string;
  status: "pending" | "running" | "done" | "failed";
  filename?: string;
  error?: string;
  started_at?: string;
  finished_at?: string;
}

export const createExportJob = (kind: ExportKind, params: Record<string, unknown>) =>
  http.request<ExportJob>("post", "/api/v1/export/jobs", { data: { kind, params } });

export const getExportJobs = (limit = 50) =>
  http.request<{ rows: ExportJob[] }>("get", "/api/v1/export/jobs", { params: { limit } });

/** 下载后台导出文件，保留 Bearer 鉴权。 */
export async function downloadExportJob(job: ExportJob): Promise<void> {
  const token = getToken();
  const res = await fetch(`/api/v1/export/jobs/${job.id}/download`, {
    headers: token ? { Authorization: formatToken(token) } : undefined
  });
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(text || `下载失败（HTTP ${res.status}）`);
  }
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = job.filename || `export-${job.id}.csv`;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}

export interface ExperienceRow {
  key: string;
  label: string;
  flows: number;
  bytes: number;
  pkts: number;
  rtt_p50_us: number;
  rtt_p95_us: number;
  clnt_p95_us: number;
  mss_avg: number;
  retrans_c2s: number;
  retrans_s2c: number;
  retrans_flows?: number;
  retrans_pkts?: number;
  retrans_rate: number;
  rtt_flows: number;
  rtt_missing: number;
}

export interface ExperienceResult {
  from: string;
  to: string;
  dim: "app" | "ifname" | "domain";
  flows: number;
  bytes: number;
  pkts: number;
  rtt_p50_us: number;
  rtt_p95_us: number;
  clnt_p95_us: number;
  mss_avg: number;
  retrans: number;
  retrans_flows?: number;
  retrans_pkts?: number;
  retrans_rate: number;
  rtt_flows: number;
  rows: ExperienceRow[];
}

export const getExperience = (params: {
  from: string;
  to: string;
  dim?: string;
  sender?: string;
  limit?: number;
}) =>
  http.request<ExperienceResult>("get", "/api/v1/experience", {
    params: cleanParams(params)
  });

export interface DomainIntelRow {
  qname: string;
  hits: number;
  prev_hits: number;
  delta: number;
  change: number;
  devices: number;
  prev_devices: number;
  nxdomain: number;
  ok: number;
  answers: number;
  linked: number;
}

export interface DomainIntelResult {
  from: string;
  to: string;
  prev_from: string;
  rows: DomainIntelRow[];
}

export const getDNSIntel = (params: {
  from: string;
  to: string;
  sender?: string;
  limit?: number;
}) =>
  http.request<DomainIntelResult>("get", "/api/v1/dns/intel", {
    params: cleanParams(params)
  });

export interface BehaviorRow {
  dev: string;
  hostname?: string;
  mac?: string;
  first_seen?: string;
  last_seen?: string;
  flows: number;
  bytes: number;
  peers: number;
  domains: number;
  short_flows: number;
  new: boolean;
  fanout_alert: boolean;
}

export interface BehaviorResult {
  from: string;
  to: string;
  rows: BehaviorRow[];
  new_devices: number;
  conflict_ips: Array<{ dev: string; macs: number }>;
  conflict_macs: Array<{ mac: string; devs: number }>;
}

export const getBehavior = (params: {
  from: string;
  to: string;
  sender?: string;
  limit?: number;
}) =>
  http.request<BehaviorResult>("get", "/api/v1/assets/behavior", {
    params: cleanParams(params)
  });

/** 设备并发基线（GET /api/v1/devices/concurrency） */
export interface DeviceConcurrencyRow {
  dev: string;
  mac?: string;
  bridge?: string;
  samples: number;
  active_samples: number;
  p50: number;
  p95: number;
  peak: number;
  peak_ratio: number;
  online_ms: number;
  last_seen?: string;
}

export interface DeviceConcurrencyResult {
  from: string;
  to: string;
  devices: number;
  active_devices: number;
  total_samples: number;
  p50: number;
  p95: number;
  peak: number;
  rows: DeviceConcurrencyRow[];
}

export const getDeviceConcurrency = (params: {
  from: string;
  to: string;
  sender?: string;
  limit?: number;
}) =>
  http.request<DeviceConcurrencyResult>("get", "/api/v1/devices/concurrency", {
    params: cleanParams(params)
  });

/** 对端聚合摘要（Top 对端维度使用，GET /api/v1/peers/structure） */
export interface PeerStructureRow {
  peer: string;
  bytes_in: number;
  bytes_out: number;
  bytes_total: number;
  flows: number;
  devices: number;
  share: number;
  in_pct: number;
  country?: string;
  province?: string;
  city?: string;
  isp?: string;
  geo_iso?: string;
  geo_source?: string;
}

export interface PeerStructureResult {
  from: string;
  to: string;
  peers: number;
  total_bytes: number;
  total_flows: number;
  in_pct: number;
  top1_share: number;
  top5_share: number;
  top10_share: number;
  rows: PeerStructureRow[];
}

export const getPeerStructure = (params: {
  from: string;
  to: string;
  sender?: string;
  limit?: number;
}) =>
  http.request<PeerStructureResult>("get", "/api/v1/peers/structure", {
    params: cleanParams(params)
  });

/** 会话结构（GET /api/v1/sessions/structure） */
export interface StructureBucket {
  key: string;
  label: string;
  flows: number;
  bytes: number;
  pct: number;
}

export interface SessionStructureRow {
  ts: string;
  dev: string;
  peer: string;
  ifname?: string;
  dur_ms: number;
  bytes_total: number;
  app_name?: string;
  domain?: string;
}

export interface SessionStructureResult {
  from: string;
  to: string;
  flows: number;
  dur_known: number;
  short_1s: number;
  long_60s: number;
  p50: number;
  p95: number;
  bytes_up: number;
  bytes_down: number;
  pkts: number;
  duration_rows: StructureBucket[];
  size_rows: StructureBucket[];
  close_rows: StructureBucket[];
  tcp_flows: number;
  close_known: number;
  rst_flows: number;
  longest: SessionStructureRow[];
}

export const getSessionStructure = (params: {
  from: string;
  to: string;
  sender?: string;
  limit?: number;
}) =>
  http.request<SessionStructureResult>("get", "/api/v1/sessions/structure", {
    params: cleanParams(params)
  });

export interface TrafficPolicyRow {
  policy_id: number;
  kind: string;
  action?: string;
  mode: string;
  rule_desc?: string;
  app?: string;
  hits: number;
  devices: number;
  dsts: number;
  first: string;
  last: string;
}

export interface TrafficActionRow {
  action: string;
  kind?: string;
  hits: number;
  devices: number;
}

export interface TrafficAppRow {
  app: string;
  category?: string;
  hits: number;
  bytes: number;
}

export interface TrafficRegionRow {
  country?: string;
  province?: string;
  city?: string;
  district?: string;
  hits: number;
}

export interface TrafficIntelResult {
  from: string;
  to: string;
  total: number;
  total_bytes: number;
  devices: number;
  policies: number;
  dryrun: number;
  enforce: number;
  allow: number;
  deny: number;
  shape: number;
  hit: number;
  end: number;
  policy_rows: TrafficPolicyRow[];
  device_rows: Array<{
    dev: string;
    hits: number;
    bytes: number;
    policies: number;
    dsts: number;
    first: string;
    last: string;
  }>;
  action_rows: TrafficActionRow[];
  app_rows: TrafficAppRow[];
  region_rows: TrafficRegionRow[];
  phase_rows: Array<{ phase: string; hits: number }>;
}

export const getTrafficIntel = (params: { from: string; to: string; sender?: string; limit?: number }) =>
  http.request<TrafficIntelResult>("get", "/api/v1/traffic/intel", {
    params: cleanParams(params)
  });

export interface AnomalyItem {
  kind: string;
  severity: "critical" | "warn" | "info";
  entity: string;
  metric: string;
  value: number;
  denominator?: number;
  window_seconds?: number;
  detail: string;
}

export const getAnomalies = (params: { from: string; to: string; sender?: string }) =>
  http.request<{ from: string; to: string; items: AnomalyItem[] }>("get", "/api/v1/anomalies", {
    params: cleanParams(params)
  });

export interface TrafficJoinRow {
  policy_id: number;
  action: string;
  flows: number;
  matched: number;
}

export interface TrafficJoinResult {
  from: string;
  to: string;
  total: number;
  with_flow_id: number;
  matched: number;
  unmatched: number;
  coverage: number;
  rows: TrafficJoinRow[];
}

export const getTrafficJoin = (params: { from: string; to: string; sender?: string }) =>
  http.request<TrafficJoinResult>("get", "/api/v1/traffic/join", {
    params: cleanParams(params)
  });

export interface IdentificationSourceRow {
  source: string;
  flows: number;
  bytes_total: number;
  share: number;
}

export interface IdentificationUnknownRow {
  key: string;
  label: string;
  flows: number;
  bytes_total: number;
}

export interface IdentificationDeviceRow {
  dev: string;
  flows: number;
  bytes_total: number;
  app_covered: number;
  domain_covered: number;
  double_unknown: number;
  app_rate: number;
  domain_rate: number;
}

export interface IdentificationResult {
  from: string;
  to: string;
  flows: number;
  bytes_total: number;
  app_covered: number;
  domain_covered: number;
  double_unknown: number;
  legacy: number;
  modern_flows: number;
  app_rate: number;
  domain_rate: number;
  double_unknown_rate: number;
  app_sources: IdentificationSourceRow[];
  domain_sources: IdentificationSourceRow[];
  unknown_top: IdentificationUnknownRow[];
  devices: IdentificationDeviceRow[];
}

export const getIdentification = (params: { from: string; to: string; sender?: string; limit?: number }) =>
  http.request<IdentificationResult>("get", "/api/v1/identification/coverage", {
    params: cleanParams(params)
  });

export interface SavedView {
  id: number;
  username: string;
  name: string;
  path: string;
  params: string;
  created_at: string;
}

export const getSavedViews = () =>
  http.request<{ rows: SavedView[] }>("get", "/api/v1/views");
export const createSavedView = (name: string, path: string, params: Record<string, unknown>) =>
  http.request<SavedView>("post", "/api/v1/views", { data: { name, path, params } });
export const deleteSavedView = (id: number) =>
  http.request<{ ok: boolean }>("delete", `/api/v1/views/${id}`);

export interface ReportSchedule {
  id: number;
  name: string;
  kind: string;
  interval_hours: number;
  webhook?: string;
  enabled: boolean;
  last_run_at?: string;
  last_status?: string;
  last_report?: string;
  created_by: string;
  created_at: string;
}

export const getReports = () =>
  http.request<{ rows: ReportSchedule[] }>("get", "/api/v1/reports");
export const createReport = (name: string, interval_hours: number, webhook: string) =>
  http.request<ReportSchedule>("post", "/api/v1/reports", { data: { name, interval_hours, webhook } });
export const deleteReport = (id: number) =>
  http.request<{ ok: boolean }>("delete", `/api/v1/reports/${id}`);
