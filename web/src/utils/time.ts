/** 时间范围与展示格式化工具。所有请求参数统一 RFC3339（UTC，带 Z）。 */

export type TimePreset =
  | "1h"
  | "24h"
  | "7d"
  | "30d"
  | "custom";

export const TIME_PRESETS: Array<{ label: string; value: TimePreset }> = [
  { label: "近 1 小时", value: "1h" },
  { label: "近 24 小时", value: "24h" },
  { label: "近 7 天", value: "7d" },
  { label: "近 30 天", value: "30d" },
  { label: "自定义", value: "custom" }
];

const PRESET_MS: Record<Exclude<TimePreset, "custom">, number> = {
  "1h": 60 * 60 * 1000,
  "24h": 24 * 60 * 60 * 1000,
  "7d": 7 * 24 * 60 * 60 * 1000,
  "30d": 30 * 24 * 60 * 60 * 1000
};

/** 本地 Date -> RFC3339（UTC） */
export function toRFC3339(value: Date | number | string): string {
  const date = value instanceof Date ? value : new Date(value);
  return date.toISOString();
}

/** 按快捷范围生成 from/to（RFC3339） */
export function presetRange(preset: TimePreset): { from: string; to: string } {
  const to = new Date();
  const key = preset === "custom" ? "24h" : preset;
  const from = new Date(to.getTime() - PRESET_MS[key]);
  return { from: toRFC3339(from), to: toRFC3339(to) };
}

/** 查询按钮使用：快捷范围以点击查询的时刻为基准重新计算；自定义范围保持固定。 */
export function resolveTimeRange(
  preset: TimePreset,
  range: { from: string; to: string }
): { from: string; to: string } {
  return preset === "custom" ? { ...range } : presetRange(preset);
}

/** 自定义 Date 区间 -> RFC3339；调用方保证两个值都存在 */
export function customRange(from: Date, to: Date): { from: string; to: string } {
  return { from: toRFC3339(from), to: toRFC3339(to) };
}

/** 字节数展示 */
export function formatBytes(value?: number | null): string {
  if (value === null || value === undefined) return "—";
  const n = Number(value);
  if (!Number.isFinite(n) || n <= 0) return "0 B";
  const units = ["B", "KiB", "MiB", "GiB", "TiB", "PiB"];
  const i = Math.min(Math.floor(Math.log(n) / Math.log(1024)), units.length - 1);
  const num = n / Math.pow(1024, i);
  return `${num >= 100 || i === 0 ? num.toFixed(0) : num.toFixed(2)} ${units[i]}`;
}

/** 速率展示（bit/s） */
export function formatRate(bps?: number | null): string {
  if (bps === null || bps === undefined) return "—";
  const n = Number(bps);
  if (!Number.isFinite(n) || n <= 0) return "0 bps";
  const units = ["bps", "Kbps", "Mbps", "Gbps", "Tbps"];
  const i = Math.min(Math.floor(Math.log(n) / Math.log(1000)), units.length - 1);
  const num = n / Math.pow(1000, i);
  return `${num >= 100 || i === 0 ? num.toFixed(0) : num.toFixed(2)} ${units[i]}`;
}

/** 整数/小数的易读展示 */
export function formatNumber(value?: number | null): string {
  const n = Number(value ?? 0);
  if (!Number.isFinite(n)) return "0";
  return n.toLocaleString("zh-CN");
}

/** 毫秒时长展示 */
export function formatDuration(ms?: number | null): string {
  const n = Number(ms ?? 0);
  if (!Number.isFinite(n) || n <= 0) return "0 ms";
  if (n < 1000) return `${n.toFixed(0)} ms`;
  if (n < 60_000) return `${(n / 1000).toFixed(2)} s`;
  if (n < 3_600_000) return `${(n / 60_000).toFixed(1)} min`;
  return `${(n / 3_600_000).toFixed(1)} h`;
}

/** unix 秒 / RFC3339 / 毫秒 -> 本地时间字符串 */
export function formatTimestamp(value?: number | string | null): string {
  if (value === null || value === undefined || value === "") return "-";
  let date: Date;
  if (typeof value === "number") {
    date = new Date(value < 1e12 ? value * 1000 : value);
  } else {
    date = new Date(value);
  }
  if (Number.isNaN(date.getTime())) return String(value);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(
    date.getDate()
  )} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(
    date.getSeconds()
  )}`;
}

/** 图表坐标轴时间标签 */
export function formatAxisTime(value: string | number): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return String(value);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(
    date.getHours()
  )}:${pad(date.getMinutes())}`;
}
