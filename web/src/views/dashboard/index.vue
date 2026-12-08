<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { ElMessage } from "element-plus";
import type { EChartsCoreOption } from "echarts/core";
import ReChart from "@/components/ReChart/index.vue";
import TimeRange from "@/components/TimeRange/index.vue";
import {
  getDevices,
  getOverview,
  type DeviceRow,
  type OverviewResult,
  type TopRow
} from "@/api/applog";
import {
  formatAxisTime,
  formatBytes,
  formatNumber,
  formatRate,
  presetRange,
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

const kpiCards = computed(() => [
  {
    label: "总流量",
    value: formatBytes(kpi.value.bytes_total),
    sub: `${formatNumber(kpi.value.pkts)} 个包 / ${formatNumber(kpi.value.flows)} 条流`
  },
  {
    label: "上行流量",
    value: formatBytes(kpi.value.bytes_in),
    sub: `平均 ${formatRate(kpi.value.avg_in_bps)}`
  },
  {
    label: "下行流量",
    value: formatBytes(kpi.value.bytes_out),
    sub: `平均 ${formatRate(kpi.value.avg_out_bps)}`
  },
  {
    label: "会话数",
    value: formatNumber(kpi.value.sessions),
    sub: `${formatNumber(kpi.value.devices)} 台设备 / ${formatNumber(kpi.value.apps)} 个应用`
  },
  {
    label: "DNS 请求",
    value: formatNumber(kpi.value.dns),
    sub: `${formatNumber(kpi.value.domains)} 个域名`
  },
  {
    label: "峰值速率",
    value: formatRate(peakRate.value),
    sub: `上行 ${formatRate(kpi.value.peak_in_bps)} / 下行 ${formatRate(kpi.value.peak_out_bps)}`
  },
  {
    label: "峰值连接数",
    value: formatNumber(kpi.value.peak_conns),
    sub: "区间内并发连接峰值"
  }
]);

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

function topRows(rows?: TopRow[]) {
  return rows ?? [];
}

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
    tooltip: {
      backgroundColor: "#fff",
      borderColor: "#e8e8e8",
      textStyle: { color: "#1f1f1f", fontSize: 12 },
      extraCssText: "box-shadow: 0 6px 16px rgba(0,0,0,.08); border-radius: 8px;",
      formatter: (p: any) =>
        `${days[p.value[1]]} ${String(p.value[0]).padStart(2, "0")}:00<br/>${formatBytes(p.value[2])}`
    },
    grid: { left: 56, right: 24, top: 16, bottom: 40 },
    xAxis: {
      type: "category",
      data: Array.from({ length: 24 }, (_, i) => `${i}`),
      splitArea: { show: true },
      axisLabel: { color: "#8c8c8c", fontSize: 10, formatter: (v: string) => `${v}:00` }
    },
    yAxis: {
      type: "category",
      data: days,
      splitArea: { show: true },
      axisLabel: { color: "#8c8c8c", fontSize: 10 }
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
      textStyle: { fontSize: 10, color: "#8c8c8c" },
      inRange: { color: ["#eef4ff", "#bcd4ff", "#6fa1ff", "#1677ff", "#0b3d91"] }
    },
    series: [
      {
        name: "流量",
        type: "heatmap",
        data,
        label: { show: false },
        itemStyle: { borderColor: "#fff", borderWidth: 2, borderRadius: 2 },
        emphasis: { itemStyle: { shadowBlur: 6, shadowColor: "rgba(0,0,0,.2)" } }
      }
    ]
  };
});

const trendOption = computed<EChartsCoreOption>(() => {
  const rows = trend.value;
  return {
    color: ["#409eff", "#67c23a", "#e6a23c"],
    tooltip: {
      trigger: "axis",
      backgroundColor: "#fff",
      borderColor: "#e8e8e8",
      textStyle: { color: "#1f1f1f", fontSize: 12 },
      extraCssText: "box-shadow: 0 6px 16px rgba(0,0,0,.08); border-radius: 8px;",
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
      data: ["上行", "下行", "连接数"],
      top: 0,
      left: 0,
      icon: "circle",
      itemWidth: 8,
      itemHeight: 8,
      itemGap: 16,
      textStyle: { fontSize: 12, color: "#737373" }
    },
    grid: { left: 56, right: 56, top: 36, bottom: 56 },
    xAxis: {
      type: "category",
      boundaryGap: false,
      data: rows.map(item => item.ts),
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: {
        color: "#8c8c8c",
        fontSize: 11,
        formatter: (value: string) => formatAxisTime(value)
      }
    },
    yAxis: [
      {
        type: "value",
        axisLine: { show: false },
        axisTick: { show: false },
        splitLine: { lineStyle: { color: "#f0f0f0", type: "dashed" } },
        axisLabel: {
          color: "#8c8c8c",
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
          color: "#8c8c8c",
          fontSize: 11,
          formatter: (value: number) => formatNumber(value)
        }
      }
    ],
    dataZoom: [
      { type: "inside", start: 0, end: 100 },
      { type: "slider", height: 20, bottom: 8, start: 0, end: 100 }
    ],
    series: [
      {
        name: "上行",
        type: "line",
        smooth: true,
        showSymbol: rows.length <= 2,
        symbolSize: 5,
        lineStyle: { width: 2 },
        areaStyle: { opacity: 0.08 },
        data: rows.map(item => Number(item.bytes_in ?? 0))
      },
      {
        name: "下行",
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

const protocolOption = computed<EChartsCoreOption>(() => {
  const rows = (data.value?.protocols ?? []).filter(
    item => Number(item.bytes_total ?? 0) > 0
  );
  const total = rows.reduce((sum, item) => sum + Number(item.bytes_total ?? 0), 0);
  return {
    color: ["#1677ff", "#5ad8a6", "#f6bd16", "#6f5ef9", "#6dc8ec", "#945fb9", "#ff9845", "#5d7092"],
    tooltip: {
      backgroundColor: "#fff",
      borderColor: "#e8e8e8",
      textStyle: { color: "#1f1f1f", fontSize: 12 },
      extraCssText: "box-shadow: 0 6px 16px rgba(0,0,0,.08); border-radius: 8px;",
      formatter: (params: any) => {
        const pct = total ? ((Number(params.value) / total) * 100).toFixed(1) : "0";
        return `${params.marker}${params.name}<br/>${formatBytes(params.value)}（${pct}%）`;
      }
    },
    series: [
      {
        name: "协议流量",
        type: "treemap",
        top: 4,
        left: 0,
        right: 0,
        bottom: 0,
        roam: false,
        nodeClick: "zoomToNode",
        breadcrumb: { show: false },
        label: {
          show: true,
          formatter: (params: any) => {
            const pct = total ? ((Number(params.value) / total) * 100).toFixed(1) : "0";
            return `${params.name}\n${pct}%`;
          },
          fontSize: 12,
          color: "#fff",
          textShadowBlur: 2,
          textShadowColor: "rgba(0,0,0,.25)"
        },
        upperLabel: { show: false },
        itemStyle: { borderColor: "#fff", borderWidth: 3, gapWidth: 3, borderRadius: 6 },
        levels: [
          { itemStyle: { borderColor: "#fff", borderWidth: 0, gapWidth: 3 } },
          { colorSaturation: [0.35, 0.65], itemStyle: { borderColor: "#fff", borderWidth: 2, gapWidth: 2 } }
        ],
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

async function loadOverview() {
  loading.value = true;
  try {
    data.value = await getOverview({
      from: range.value.from,
      to: range.value.to,
      sender: sender.value
    });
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

function topTableRows(rows?: TopRow[]) {
  return topRows(rows);
}

const topTables = computed(() => [
  { title: "Top 应用", rows: topTableRows(data.value?.top_apps) },
  { title: "Top 域名", rows: topTableRows(data.value?.top_domains) },
  { title: "Top 对端", rows: topTableRows(data.value?.top_peers) },
  { title: "Top 设备", rows: topTableRows(data.value?.top_devs) }
]);
</script>

<template>
  <div class="dashboard-page">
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
      <el-button class="refresh-btn" :loading="loading" @click="refresh">刷新</el-button>
    </div>

    <div v-loading="loading" class="kpi-grid">
      <el-card v-for="card in kpiCards" :key="card.label" shadow="never" class="kpi-card">
        <div class="kpi-label">{{ card.label }}</div>
        <div class="kpi-value">{{ card.value }}</div>
        <div class="kpi-sub">{{ card.sub }}</div>
      </el-card>
    </div>

    <div class="main-grid">
      <el-card shadow="never" class="panel">
        <template #header>
          <div class="panel-head">
            <span class="panel-title">上下行流量与连接数趋势</span>
            <el-radio-group v-model="trendMode" size="small">
              <el-radio-button value="line">趋势</el-radio-button>
              <el-radio-button value="heatmap">热力</el-radio-button>
            </el-radio-group>
          </div>
        </template>
        <ReChart :option="trendMode === 'heatmap' ? heatmapOption : trendOption" :loading="loading" height="340px" />
      </el-card>

      <el-card shadow="never" class="panel pie-panel">
        <template #header>
          <div class="panel-head">
            <span class="panel-title">协议流量构成</span>
            <span class="panel-hint">面积 = 字节数 · 点击色块下钻</span>
          </div>
        </template>
        <ReChart :option="protocolOption" :loading="loading" height="340px" />
      </el-card>
    </div>

    <el-card shadow="never" class="panel top-panel">
      <template #header>
        <div class="panel-head">
          <span class="panel-title">Top 排行</span>
          <span class="panel-hint">按总流量排序</span>
        </div>
      </template>
      <div class="top-grid">
        <div v-for="table in topTables" :key="table.title" class="top-block">
          <div class="top-title">{{ table.title }}</div>
          <vxe-table
            :data="table.rows"
            height="220"
            size="small"
            show-overflow
            :row-config="{ isHover: true }"
            empty-text="暂无数据"
          >
            <vxe-column type="seq" width="46" title="#" />
            <vxe-column field="label" title="名称" min-width="120">
              <template #default="{ row }">
                {{ row.label || row.key || "-" }}
              </template>
            </vxe-column>
            <vxe-column field="bytes_in" title="上行" width="92" align="right">
              <template #default="{ row }">{{ formatBytes(row.bytes_in) }}</template>
            </vxe-column>
            <vxe-column field="bytes_out" title="下行" width="92" align="right">
              <template #default="{ row }">{{ formatBytes(row.bytes_out) }}</template>
            </vxe-column>
            <vxe-column field="bytes_total" title="总流量" width="100" align="right">
              <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
            </vxe-column>
          </vxe-table>
        </div>
      </div>
    </el-card>
    </div>
</template>

<style scoped>
.dashboard-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
}

.page-head {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 0;
}

.head-title {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: baseline;
}

.page-title {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
}

.page-subtitle {
  margin: 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  word-break: break-all;
}

.head-actions {
  display: flex;
  gap: 10px;
  align-items: center;
}

.sampling-alert {
  margin-bottom: 14px;
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  align-items: center;
  padding: 12px 16px;
  margin-bottom: 0;
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-radius: 12px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.03), 0 4px 12px rgba(0, 0, 0, 0.04);
}

.refresh-btn {
  margin-left: auto;
}

.sender-select {
  width: 240px;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 0;
}

.kpi-card {
  border-radius: 12px;
}

.kpi-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.kpi-value {
  margin: 8px 0 6px;
  font-size: 26px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-primary);
  word-break: break-all;
}

.kpi-sub {
  overflow: hidden;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.panel {
  margin-bottom: 0;
  border-radius: 12px;
}

.panel-head {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  justify-content: space-between;
}

.panel-title {
  font-size: 15px;
  font-weight: 600;
}

.panel-hint {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.main-grid {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(300px, 1fr);
  gap: 12px;
  align-items: stretch;
}

.top-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.top-title {
  margin-bottom: 6px;
  font-size: 13px;
  font-weight: 600;
}

@media (width <= 1200px) {
  .main-grid {
    grid-template-columns: 1fr;
  }
}

@media (width <= 1100px) {
  .kpi-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (width <= 768px) {
  .top-grid,
  .kpi-grid {
    grid-template-columns: 1fr;
  }

  .sender-select {
    width: 100%;
  }
}
</style>
