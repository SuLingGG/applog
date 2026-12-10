<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { ElMessage } from "element-plus";
import type { EChartsCoreOption } from "echarts/core";
import ReChart from "@/components/ReChart/index.vue";
import Sparkline from "@/components/Sparkline/index.vue";
import TimeRange from "@/components/TimeRange/index.vue";
import {
  getDevices,
  getOverview,
  getTop,
  getTrafficIntel,
  type DeviceRow,
  type OverviewResult,
  type TopRow
} from "@/api/applog";
import { useChartTheme } from "@/utils/chartTheme";
import {
  formatAxisTime,
  formatBytes,
  formatNumber,
  formatRate,
  presetRange,
  resolveTimeRange,
  type TimePreset
} from "@/utils/time";

defineOptions({ name: "Dashboard" });

const loading = ref(false);
const devicesLoading = ref(false);
const devices = ref<DeviceRow[]>([]);
const sender = ref("");
const preset = ref<TimePreset>("24h");
const range = ref(presetRange("24h"));
const data = ref<OverviewResult | null>(null);
const policyRisk = ref({ total: 0, deny: 0, enforce: 0, dryrun: 0 });
const rankRows = ref<{
  apps: TopRow[];
  domains: TopRow[];
  peers: TopRow[];
  devs: TopRow[];
}>({ apps: [], domains: [], peers: [], devs: [] });
const {
  palette: chartPalette,
  text: chartText,
  splitLine: chartSplit,
  surface: chartSurface,
  onColor: chartOnColor,
  tooltip: chartTooltip,
  legend: chartLegend
} = useChartTheme();

const senders = computed(() =>
  (devices.value || []).map(item => ({
    label: item.sender || "未知 sender",
    value: item.sender
  }))
);

const kpi = computed(() => data.value?.kpi ?? {});
const trend = computed(() => data.value?.trend ?? []);

const peakRate = computed(() =>
  Math.max(Number(kpi.value.peak_in_bps ?? 0), Number(kpi.value.peak_out_bps ?? 0))
);

const intervalSeconds = computed(() => {
  const match = /^(\d+)([smhd])$/.exec(data.value?.interval || "");
  if (match) {
    const unit = { s: 1, m: 60, h: 3600, d: 86400 }[match[2]] ?? 3600;
    return Number(match[1]) * unit;
  }
  const span =
    (new Date(data.value?.to ?? Date.now()).getTime() -
      new Date(data.value?.from ?? Date.now()).getTime()) /
    1000;
  return trend.value.length ? span / trend.value.length : 3600;
});

const sparkSeries = computed(() => {
  const rows = trend.value;
  const perBucketRate = rows.map(
    item =>
      ((Number(item.bytes_in ?? 0) + Number(item.bytes_out ?? 0)) * 8) /
      Math.max(intervalSeconds.value, 1)
  );
  return {
    total: rows.map(item => Number(item.bytes_in ?? 0) + Number(item.bytes_out ?? 0)),
    inbound: rows.map(item => Number(item.bytes_in ?? 0)),
    outbound: rows.map(item => Number(item.bytes_out ?? 0)),
    conns: rows.map(item => Number(item.conns ?? 0)),
    rate: perBucketRate
  };
});

const kpiCards = computed(() => [
  {
    label: "总流量",
    value: formatBytes(kpi.value.bytes_total),
    sub: `${formatNumber(kpi.value.pkts)} 个包 / ${formatNumber(kpi.value.flows)} 条流`,
    values: sparkSeries.value.total,
    color: chartPalette.value[0],
    tone: "pine"
  },
  {
    label: "下行流量",
    value: formatBytes(kpi.value.bytes_in),
    sub: `平均 ${formatRate(kpi.value.avg_in_bps)}`,
    values: sparkSeries.value.inbound,
    color: chartPalette.value[3],
    tone: "rose"
  },
  {
    label: "上行流量",
    value: formatBytes(kpi.value.bytes_out),
    sub: `平均 ${formatRate(kpi.value.avg_out_bps)}`,
    values: sparkSeries.value.outbound,
    color: chartPalette.value[1],
    tone: "foam"
  },
  {
    label: "会话数",
    value: formatNumber(kpi.value.sessions),
    sub: `${formatNumber(kpi.value.devices)} 台设备 / ${formatNumber(kpi.value.apps)} 个应用`,
    values: sparkSeries.value.conns,
    color: chartPalette.value[2],
    tone: "iris"
  },
  {
    label: "峰值速率",
    value: formatRate(peakRate.value),
    sub: `下行 ${formatRate(kpi.value.peak_in_bps)} / 上行 ${formatRate(kpi.value.peak_out_bps)}`,
    values: sparkSeries.value.rate,
    color: chartPalette.value[6],
    tone: "gold"
  }
]);

const rangeLabel = computed(() =>
  data.value
    ? `${formatAxisTime(data.value.from)} – ${formatAxisTime(data.value.to)}`
    : "正在加载时间范围"
);

const samplingDetail = computed(() => {
  const sampling = data.value?.sampling ?? {};
  const entries = Object.entries(sampling).filter(([, value]) => Number(value) > 1);
  return entries.map(([key, value]) => `${key}=${value}`).join("，");
});

const isSampled = computed(() => {
  if (data.value?.sampled) return true;
  const sampling = data.value?.sampling ?? {};
  return Object.entries(sampling).some(
    ([key, value]) => key !== "flow_min_bytes" && Number(value) > 1
  );
});

const trendMode = ref<"line" | "heatmap">("line");

function dayLabel(input: string): string {
  const d = new Date(input);
  return `${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

const heatmapOption = computed<EChartsCoreOption>(() => {
  const rows = trend.value;
  const days: string[] = [];
  const index = new Map<string, number>();
  const cells = new Map<string, number>();
  rows.forEach(item => {
    const d = new Date(item.ts);
    const day = dayLabel(item.ts);
    if (!index.has(day)) {
      index.set(day, days.length);
      days.push(day);
    }
    const hour = d.getHours();
    const key = `${day}:${hour}`;
    cells.set(key, (cells.get(key) ?? 0) + Number(item.bytes_in ?? 0) + Number(item.bytes_out ?? 0));
  });
  const data: Array<[number, number, number]> = [];
  let max = 0;
  days.forEach((day, y) => {
    for (let h = 0; h < 24; h++) {
      const v = cells.get(`${day}:${h}`) ?? 0;
      max = Math.max(max, v);
      data.push([h, y, v]);
    }
  });
  return {
    animation: false,
    tooltip: {
      ...chartTooltip.value,
      formatter: (p: any) =>
        `${days[p.value[1]]} ${String(p.value[0]).padStart(2, "0")}:00<br/>${formatBytes(p.value[2])}`
    },
    grid: { left: 56, right: 24, top: 16, bottom: 40 },
    xAxis: {
      type: "category",
      data: Array.from({ length: 24 }, (_, i) => `${i}`),
      splitArea: { show: true },
      axisLabel: { color: chartText.value, fontSize: 10, formatter: (v: string) => `${v}:00` }
    },
    yAxis: {
      type: "category",
      data: days,
      splitArea: { show: true },
      axisLabel: { color: chartText.value, fontSize: 10 }
    },
    visualMap: {
      min: 0,
      max: Math.max(max, 1),
      calculable: false,
      orient: "horizontal",
      left: "center",
      bottom: 0,
      itemWidth: 10,
      itemHeight: 70,
      textStyle: { fontSize: 10, color: chartText.value },
      inRange: { color: [chartSurface.value, chartPalette.value[0]] }
    },
    series: [
      {
        name: "流量",
        type: "heatmap",
        data,
        label: { show: false },
        itemStyle: { borderColor: chartSurface.value, borderWidth: 2, borderRadius: 2 },
        emphasis: { itemStyle: { shadowBlur: 6, shadowColor: "rgba(0,0,0,.2)" } }
      }
    ]
  };
});

const trendOption = computed<EChartsCoreOption>(() => {
  const rows = trend.value;
  return {
    animation: false,
    color: [chartPalette.value[4], chartPalette.value[1], chartPalette.value[6]],
    tooltip: {
      trigger: "axis",
      ...chartTooltip.value,
      axisPointer: { type: "cross" },
      formatter: (params: any) => {
        const list = Array.isArray(params) ? params : [params];
        const head = list[0] ? formatAxisTime(list[0].axisValue) : "";
        const lines = list.map((item: any) => {
          const value =
            item.seriesName === "连接数"
              ? formatNumber(item.value)
              : formatBytes(item.value);
          return `${item.marker}${item.seriesName}: ${value}`;
        });
        return [head, ...lines].join("<br/>");
      }
    },
    legend: {
      data: ["下行", "上行", "连接数"],
      top: 0,
      left: 0,
      icon: "circle",
      itemWidth: 8,
      itemHeight: 8,
      itemGap: 16,
      textStyle: { fontSize: 12, color: chartText.value }
    },
    grid: { left: 56, right: 56, top: 36, bottom: 28 },
    xAxis: {
      type: "category",
      boundaryGap: false,
      data: rows.map(item => item.ts),
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: {
        color: chartText.value,
        fontSize: 11,
        formatter: (value: string) => formatAxisTime(value)
      }
    },
    yAxis: [
      {
        type: "value",
        axisLine: { show: false },
        axisTick: { show: false },
        splitLine: { lineStyle: { color: chartSplit.value, type: "dashed" } },
        axisLabel: {
          color: chartText.value,
          fontSize: 11,
          formatter: (value: number) => formatBytes(value)
        }
      },
      {
        type: "value",
        axisLine: { show: false },
        axisTick: { show: false },
        splitLine: { show: false },
        axisLabel: {
          color: chartText.value,
          fontSize: 11,
          formatter: (value: number) => formatNumber(value)
        }
      }
    ],
    dataZoom: [{ type: "inside", start: 0, end: 100 }],
    series: [
      {
        name: "下行",
        type: "line",
        smooth: true,
        showSymbol: rows.length <= 2,
        symbolSize: 5,
        lineStyle: { width: 2 },
        areaStyle: { opacity: 0.08 },
        data: rows.map(item => Number(item.bytes_in ?? 0))
      },
      {
        name: "上行",
        type: "line",
        smooth: true,
        showSymbol: rows.length <= 2,
        symbolSize: 5,
        lineStyle: { width: 2 },
        areaStyle: { opacity: 0.08 },
        data: rows.map(item => Number(item.bytes_out ?? 0))
      },
      {
        name: "连接数",
        type: "line",
        smooth: true,
        showSymbol: rows.length <= 2,
        symbolSize: 5,
        lineStyle: { width: 2 },
        yAxisIndex: 1,
        data: rows.map(item => Number(item.conns ?? 0))
      }
    ]
  };
});

const protocolRows = computed(() => {
  const rows = (data.value?.protocols ?? [])
    .filter(item => Number(item.bytes_total ?? 0) > 0)
    .sort((a, b) => Number(b.bytes_total ?? 0) - Number(a.bytes_total ?? 0));
  const head = rows.slice(0, 6);
  const rest = rows.slice(6).reduce((sum, item) => sum + Number(item.bytes_total ?? 0), 0);
  return rest > 0
    ? [...head, { key: "other", label: "其他", bytes_total: rest }]
    : head;
});

const protocolTotal = computed(() =>
  protocolRows.value.reduce((sum, item) => sum + Number(item.bytes_total ?? 0), 0)
);

function protocolPercent(value: number): string {
  if (!protocolTotal.value) return "0";
  return ((value / protocolTotal.value) * 100).toFixed(1);
}

const protocolOption = computed<EChartsCoreOption>(() => {
  const rows = protocolRows.value;
  const total = protocolTotal.value;
  return {
    animation: false,
    color: [
      chartPalette.value[4],
      chartPalette.value[1],
      chartPalette.value[2],
      chartPalette.value[3],
      chartPalette.value[5],
      chartPalette.value[6],
      chartPalette.value[7],
      chartPalette.value[0]
    ],
    tooltip: {
      ...chartTooltip.value,
      trigger: "item",
      formatter: (params: any) => {
        const pct = total ? ((Number(params.value) / total) * 100).toFixed(1) : "0";
        return `${params.marker}${params.name}<br/>${formatBytes(params.value)}（${pct}%）`;
      }
    },
    legend: {
      ...chartLegend.value,
      orient: "vertical",
      right: 0,
      top: "middle",
      itemGap: 11,
      formatter: (name: string) => {
        const row = rows.find(item => (item.label || item.key) === name);
        return `${name}  ${row ? protocolPercent(Number(row.bytes_total ?? 0)) : "0"}%`;
      }
    },
    series: [
      {
        name: "协议流量",
        type: "pie",
        center: ["30%", "50%"],
        radius: ["56%", "80%"],
        avoidLabelOverlap: true,
        itemStyle: {
          borderColor: chartSurface.value,
          borderWidth: 2,
          borderRadius: 4
        },
        label: { show: false },
        labelLine: { show: false },
        emphasis: { scale: true, scaleSize: 5 },
        data: rows.map(item => ({
          name: item.label || item.key,
          value: Number(item.bytes_total ?? 0)
        }))
      }
    ]
  };
});

async function loadDevices() {
  devicesLoading.value = true;
  try {
    const res = await getDevices();
    devices.value = res?.rows ?? [];
  } catch {
    devices.value = [];
  } finally {
    devicesLoading.value = false;
  }
}

async function loadPolicyRisk() {
  try {
    const res = await getTrafficIntel({
      from: range.value.from,
      to: range.value.to,
      sender: sender.value,
      limit: 1
    });
    policyRisk.value = {
      total: Number(res?.total ?? 0),
      deny: Number(res?.deny ?? 0),
      enforce: Number(res?.enforce ?? 0),
      dryrun: Number(res?.dryrun ?? 0)
    };
  } catch {
    policyRisk.value = { total: 0, deny: 0, enforce: 0, dryrun: 0 };
  }
}

async function loadRankings() {
  const params = {
    metric: "bytes" as const,
    from: range.value.from,
    to: range.value.to,
    sender: sender.value,
    page: 1,
    limit: 8
  };
  try {
    const [apps, domains, peers, devs] = await Promise.all([
      getTop({ ...params, dim: "app" }),
      getTop({ ...params, dim: "domain" }),
      getTop({ ...params, dim: "peer" }),
      getTop({ ...params, dim: "dev" })
    ]);
    rankRows.value = {
      apps: apps?.rows ?? [],
      domains: domains?.rows ?? [],
      peers: peers?.rows ?? [],
      devs: devs?.rows ?? []
    };
  } catch {
    rankRows.value = { apps: [], domains: [], peers: [], devs: [] };
  }
}

async function loadOverview() {
  range.value = resolveTimeRange(preset.value, range.value);
  loading.value = true;
  try {
    data.value = await getOverview({
      from: range.value.from,
      to: range.value.to,
      sender: sender.value
    });
    void loadRankings();
    void loadPolicyRisk();
  } catch {
    data.value = null;
  } finally {
    loading.value = false;
  }
}

function handleTimeChange(payload: {
  preset: TimePreset;
  from: string;
  to: string;
}) {
  preset.value = payload.preset;
  range.value = { from: payload.from, to: payload.to };
  loadOverview();
}

function handleSenderChange() {
  loadOverview();
}

function refresh() {
  ElMessage.info("正在刷新总览数据");
  loadOverview();
}

onMounted(async () => {
  await Promise.all([loadDevices(), loadOverview()]);
});

const rankings = computed(() => {
  const entries = [
    {
      title: "Top 应用",
      hint: "按总流量",
      rows: rankRows.value.apps.length ? rankRows.value.apps : data.value?.top_apps,
      color: chartPalette.value[0]
    },
    {
      title: "Top 域名",
      hint: "按总流量",
      rows: rankRows.value.domains.length ? rankRows.value.domains : data.value?.top_domains,
      color: chartPalette.value[3]
    },
    {
      title: "Top 对端",
      hint: "按总流量",
      rows: rankRows.value.peers.length ? rankRows.value.peers : data.value?.top_peers,
      color: chartPalette.value[1]
    },
    {
      title: "Top 设备",
      hint: "按总流量",
      rows: rankRows.value.devs.length ? rankRows.value.devs : data.value?.top_devs,
      color: chartPalette.value[2]
    }
  ];
  return entries.map(entry => {
    const rows = (entry.rows ?? []).slice(0, 8);
    const max = Math.max(1, ...rows.map(row => Number(row.bytes_total ?? 0)));
    return { ...entry, rows, max };
  });
});

function rankPercent(row: TopRow, max: number): string {
  return `${Math.max(3, (Number(row.bytes_total ?? 0) / max) * 100).toFixed(1)}%`;
}
</script>

<template>
  <div class="dashboard-page">
    <div class="page-head">
      <div class="page-head__copy">
        <h1>活动总览</h1>
        <p>{{ rangeLabel }} · {{ sender || "全部设备" }}</p>
      </div>
      <div class="page-head__actions">
        <router-link v-if="policyRisk.total" to="/traffic-intel" class="policy-pill">
          <span class="policy-dot" :class="{ danger: policyRisk.deny > 0 }" />
          策略命中 {{ formatNumber(policyRisk.total) }}
          <em v-if="policyRisk.deny">· deny {{ formatNumber(policyRisk.deny) }}</em>
        </router-link>
        <span class="live-pill"><span class="live-dot" />数据视图</span>
        <el-button :loading="loading" @click="refresh">刷新</el-button>
      </div>
    </div>

    <el-alert
      v-if="isSampled"
      class="sampling-alert"
      type="warning"
      show-icon
      :closable="false"
      title="当前展示为采样数据，非全量"
      :description="`采样参数：${samplingDetail || 'sampled=true'}。请以全量入库数据为准。`"
    />

    <div class="filter-bar">
      <TimeRange v-model="preset" @change="handleTimeChange" />
      <el-select
        v-model="sender"
        class="sender-select"
        clearable
        filterable
        :loading="devicesLoading"
        placeholder="全部设备"
        @change="handleSenderChange"
      >
        <el-option
          v-for="item in senders"
          :key="item.value"
          :label="item.label"
          :value="item.value"
        />
      </el-select>
    </div>

    <div v-loading="loading" class="kpi-grid">
      <div v-for="card in kpiCards" :key="card.label" class="kpi-card">
        <div class="kpi-card__label">{{ card.label }}</div>
        <div class="kpi-card__value">{{ card.value }}</div>
        <div class="kpi-card__sub">{{ card.sub }}</div>
        <Sparkline
          class="kpi-card__spark"
          :values="card.values"
          :color="card.color"
          :height="30"
        />
      </div>
    </div>

    <div class="main-grid">
      <el-card shadow="never" class="panel trend-panel">
        <template #header>
          <div class="panel-head">
            <div class="panel-head__copy">
              <span class="panel-title">流量与连接趋势</span>
              <span class="panel-hint">双轴 · 下行 / 上行 / 连接数</span>
            </div>
            <el-segmented
              v-model="trendMode"
              :options="[
                { label: '趋势', value: 'line' },
                { label: '热力', value: 'heatmap' }
              ]"
              size="small"
            />
          </div>
        </template>
        <ReChart
          :option="trendMode === 'heatmap' ? heatmapOption : trendOption"
          :loading="loading"
          height="300px"
        />
      </el-card>

      <el-card shadow="never" class="panel donut-panel">
        <template #header>
          <div class="panel-head">
            <div class="panel-head__copy">
              <span class="panel-title">协议流量构成</span>
              <span class="panel-hint">按协议字节占比</span>
            </div>
          </div>
        </template>
        <div class="donut-wrap">
          <ReChart :option="protocolOption" :loading="loading" height="300px" />
          <div v-if="protocolTotal" class="donut-center">
            <span>总流量</span>
            <strong>{{ formatBytes(protocolTotal) }}</strong>
          </div>
        </div>
      </el-card>
    </div>

    <div class="rank-grid">
      <section
        v-for="rank in rankings"
        :key="rank.title"
        class="rank-card"
      >
        <header class="rank-head">
          <h3><i class="rank-head__dot" :style="{ background: rank.color }" />{{ rank.title }}</h3>
          <span>{{ rank.hint }}</span>
        </header>
        <div v-if="rank.rows.length" class="rank-list">
          <div
            v-for="(row, index) in rank.rows"
            :key="row.key || row.label"
            class="rank-item"
          >
            <div class="rank-line">
              <span class="rank-name">
                <i>{{ index + 1 }}</i>
                <span>{{ row.label || row.key || "-" }}</span>
              </span>
              <span class="rank-value">{{ formatBytes(row.bytes_total) }}</span>
            </div>
            <div class="rank-bar">
              <span
                :style="{
                  width: rankPercent(row, rank.max),
                  background: rank.color
                }"
              />
            </div>
          </div>
        </div>
        <div v-else class="rank-empty">暂无数据</div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.dashboard-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
  max-width: 1680px;
  padding: 16px;
  margin: 0 auto;
}

.page-head {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 16px;
  align-items: flex-end;
  justify-content: space-between;
}

.page-head__copy h1 {
  margin: 0;
  font-size: 22px;
  font-weight: 650;
  line-height: 1.2;
  letter-spacing: -0.01em;
}

.page-head__copy p {
  margin: 4px 0 0;
  font-family: var(--rp-font-mono);
  font-size: 11px;
  color: var(--rp-subtle);
}

.page-head__actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

.policy-pill {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  height: 26px;
  padding: 0 10px;
  font-size: 11px;
  color: var(--rp-subtle);
  text-decoration: none;
  background: var(--rp-overlay);
  border-radius: 999px;
}

.policy-pill:hover {
  color: var(--rp-text);
}

.policy-pill em {
  font-style: normal;
  color: var(--rp-love);
}

.policy-dot {
  width: 5px;
  height: 5px;
  background: var(--rp-gold);
  border-radius: 999px;
}

.policy-dot.danger {
  background: var(--rp-love);
}

.live-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 26px;
  padding: 0 10px;
  font-size: 11px;
  color: var(--rp-subtle);
  background: var(--rp-overlay);
  border-radius: 999px;
}

.live-dot {
  width: 5px;
  height: 5px;
  background: var(--rp-foam);
  border-radius: 999px;
}

.sampling-alert {
  margin: 0;
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  align-items: center;
  padding: 10px 12px;
  background: var(--rp-surface);
  border: 1px solid var(--rp-line);
  border-radius: var(--rp-radius-card);
}

.sender-select {
  width: 220px;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
}

.kpi-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 122px;
  padding: 12px 14px 8px;
  overflow: hidden;
  background: var(--rp-surface);
  border: 1px solid var(--rp-line);
  border-radius: var(--rp-radius-card);
}

.kpi-card__label {
  overflow: hidden;
  font-size: 11px;
  color: var(--rp-subtle);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.kpi-card__value {
  margin-top: 6px;
  overflow: hidden;
  font-size: 25px;
  font-weight: 650;
  line-height: 1.15;
  color: var(--rp-text);
  text-overflow: ellipsis;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.01em;
}

.kpi-card__sub {
  margin-top: 3px;
  overflow: hidden;
  font-size: 10.5px;
  color: var(--rp-subtle);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.kpi-card__spark {
  margin-top: auto;
  opacity: 0.9;
}

.main-grid {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(320px, 1fr);
  gap: 12px;
  align-items: stretch;
}

.panel {
  min-width: 0;
  border-radius: var(--rp-radius-card);
}

.panel :deep(.el-card__header) {
  padding: 11px 14px;
}

.panel :deep(.el-card__body) {
  padding: 8px 12px 12px;
}

.panel-head {
  display: flex;
  gap: 8px;
  align-items: center;
  justify-content: space-between;
}

.panel-head__copy {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: baseline;
  min-width: 0;
}

.panel-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--rp-text);
}

.panel-hint {
  font-size: 10.5px;
  color: var(--rp-subtle);
}

.donut-wrap {
  position: relative;
  min-height: 300px;
}

.donut-center {
  position: absolute;
  top: 50%;
  left: 30%;
  display: flex;
  flex-direction: column;
  gap: 2px;
  align-items: center;
  width: 104px;
  pointer-events: none;
  transform: translate(-50%, -50%);
}

.donut-center span {
  font-size: 10px;
  color: var(--rp-subtle);
}

.donut-center strong {
  font-size: 15px;
  font-weight: 650;
  color: var(--rp-text);
  font-variant-numeric: tabular-nums;
}

.rank-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.rank-card {
  min-width: 0;
  padding: 12px 14px 13px;
  background: var(--rp-surface);
  border: 1px solid var(--rp-line);
  border-radius: var(--rp-radius-card);
}

.rank-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 8px;
}

.rank-head h3 {
  display: flex;
  gap: 6px;
  align-items: center;
  margin: 0;
  font-size: 13px;
  font-weight: 600;
  color: var(--rp-text);
}

.rank-head__dot {
  width: 5px;
  height: 5px;
  border-radius: 999px;
}

.rank-head span {
  font-size: 10px;
  color: var(--rp-subtle);
}

.rank-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.rank-item {
  min-width: 0;
}

.rank-line {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 3px;
}

.rank-name {
  display: flex;
  flex: 1 1 auto;
  gap: 7px;
  align-items: center;
  min-width: 0;
  font-size: 11.5px;
  color: var(--rp-text);
}

.rank-name i {
  flex: 0 0 auto;
  width: 13px;
  font-family: var(--rp-font-mono);
  font-size: 9.5px;
  font-style: normal;
  color: var(--rp-subtle);
}

.rank-name span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rank-value {
  flex: 0 0 auto;
  font-family: var(--rp-font-mono);
  font-size: 10.5px;
  color: var(--rp-subtle);
  font-variant-numeric: tabular-nums;
}

.rank-bar {
  height: 3px;
  overflow: hidden;
  background: var(--rp-hl-low);
  border-radius: 999px;
}

.rank-bar span {
  display: block;
  height: 100%;
  opacity: 0.72;
  border-radius: 999px;
}

.rank-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 118px;
  font-size: 11px;
  color: var(--rp-muted);
  border: 1px dashed var(--rp-line);
  border-radius: 6px;
}

@media (width <= 1200px) {
  .kpi-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .main-grid {
    grid-template-columns: 1fr;
  }
}

@media (width <= 768px) {
  .dashboard-page {
    padding: 12px;
  }

  .kpi-grid,
  .rank-grid {
    grid-template-columns: 1fr;
  }

  .sender-select {
    width: 100%;
  }
}
</style>
