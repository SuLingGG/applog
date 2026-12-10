<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import ReChart from "@/components/ReChart/index.vue";
import TimeRange from "@/components/TimeRange/index.vue";
import {
  getDevices,
  getOverview,
  getSessions,
  getTop,
  type DeviceRow,
  type OverviewResult,
  type SessionRow,
  type TopRow
} from "@/api/applog";
import { useChartTheme } from "@/utils/chartTheme";
import {
  formatBytes,
  formatDuration,
  formatNumber,
  formatRate,
  formatTimestamp,
  presetRange,
  resolveTimeRange,
  type TimePreset
} from "@/utils/time";

defineOptions({ name: "DeviceDetail" });

const route = useRoute();
const router = useRouter();
const dev = computed(() => String(route.params.dev ?? ""));
const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const sender = ref("");
const preset = ref<TimePreset>("24h");
const range = ref(presetRange("24h"));
const overview = ref<OverviewResult | null>(null);
const {
  palette: chartPalette,
  text: chartText,
  splitLine: chartSplit,
  tooltip: chartTooltip,
  legend: chartLegend
} = useChartTheme();
const apps = ref<TopRow[]>([]);
const peers = ref<TopRow[]>([]);
const sessions = ref<SessionRow[]>([]);

const kpi = computed(() => overview.value?.kpi ?? {});
const trendOption = computed(() => {
  const points = overview.value?.trend ?? [];
  const showSymbol = points.length <= 2;
  return {
    animation: false,
    color: [chartPalette.value[4], chartPalette.value[1], chartPalette.value[6]],
    tooltip: {
      trigger: "axis",
      ...chartTooltip.value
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
    grid: { left: 56, right: 56, top: 40, bottom: 28 },
    xAxis: {
      type: "category",
      boundaryGap: false,
      data: points.map(p => formatTimestamp(p.ts).slice(5, 16)),
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: chartText.value, fontSize: 11 }
    },
    yAxis: [
      {
        type: "value",
        axisLine: { show: false },
        axisTick: { show: false },
        splitLine: { lineStyle: { color: chartSplit.value, type: "dashed" } },
        axisLabel: { color: chartText.value, fontSize: 11 }
      },
      {
        type: "value",
        axisLine: { show: false },
        axisTick: { show: false },
        splitLine: { show: false },
        axisLabel: { color: chartText.value, fontSize: 11 }
      }
    ],
    dataZoom: [{ type: "inside", start: 0, end: 100 }],
    series: [
      {
        name: "下行",
        type: "line",
        smooth: true,
        showSymbol,
        symbolSize: 5,
        lineStyle: { width: 2 },
        areaStyle: { opacity: 0.1 },
        data: points.map(p => Number(((p.bytes_in ?? 0) / 1024).toFixed(2)))
      },
      {
        name: "上行",
        type: "line",
        smooth: true,
        showSymbol,
        symbolSize: 5,
        lineStyle: { width: 2 },
        areaStyle: { opacity: 0.1 },
        data: points.map(p => Number(((p.bytes_out ?? 0) / 1024).toFixed(2)))
      },
      {
        name: "连接数",
        type: "line",
        yAxisIndex: 1,
        smooth: true,
        showSymbol,
        symbolSize: 5,
        data: points.map(p => p.conns ?? 0)
      }
    ]
  };
});

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender, value: item.sender }))
);

async function loadDevices() {
  try {
    const res = await getDevices();
    devices.value = res?.rows ?? [];
  } catch {
    devices.value = [];
  }
}

async function load() {
  if (!dev.value) return;
  range.value = resolveTimeRange(preset.value, range.value);
  loading.value = true;
  try {
    const params = { from: range.value.from, to: range.value.to, sender: sender.value, dev: dev.value };
    const [ov, appRes, peerRes, sessionRes] = await Promise.all([
      getOverview(params),
      getTop({ dim: "app", metric: "bytes", ...params, page: 1, limit: 10 }),
      getTop({ dim: "peer", metric: "bytes", ...params, page: 1, limit: 10 }),
      getSessions({ ...params, limit: 20 })
    ]);
    overview.value = ov;
    apps.value = appRes?.rows ?? [];
    peers.value = peerRes?.rows ?? [];
    sessions.value = sessionRes?.rows ?? [];
  } catch {
    overview.value = null;
    apps.value = [];
    peers.value = [];
    sessions.value = [];
  } finally {
    loading.value = false;
  }
}

function handleTimeChange(payload: { preset: TimePreset; from: string; to: string }) {
  preset.value = payload.preset;
  range.value = { from: payload.from, to: payload.to };
  void load();
}

function back() {
  router.push("/devices");
}

function toSessions() {
  router.push({
    path: "/sessions",
    query: { dev: dev.value, from: range.value.from, to: range.value.to }
  });
}

onMounted(async () => {
  await loadDevices();
  await load();
});

watch(dev, () => void load());
</script>

<template>
  <div class="detail-page">
    <div class="page-head">
      <div class="title-row">
        <el-button link type="primary" @click="back">← 内网设备</el-button>
        <h2 class="page-title">{{ dev || "设备详情" }}</h2>
        <span class="page-subtitle">单设备流量与最近会话</span>
      </div>
      <div class="head-actions">
        <TimeRange v-model="preset" @change="handleTimeChange" />
        <el-select v-model="sender" clearable placeholder="全部采集端" style="width: 190px" @change="load">
          <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
        <el-button :loading="loading" @click="load">刷新</el-button>
        <el-button @click="toSessions">查看全部会话</el-button>
      </div>
    </div>

    <el-alert
      v-if="overview?.sampled"
      type="warning"
      show-icon
      :closable="false"
      title="当前展示为采样数据，非全量"
    />

    <div class="kpi-grid">
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">总流量</div>
        <div class="kpi-value">{{ formatBytes(kpi.bytes_total) }}</div>
        <div class="kpi-hint">{{ formatNumber(kpi.pkts) }} 个包 / {{ formatNumber(kpi.flows) }} 条流</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">下行</div>
        <div class="kpi-value">{{ formatBytes(kpi.bytes_in) }}</div>
        <div class="kpi-hint">平均 {{ formatRate(kpi.avg_in_bps) }}</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">上行</div>
        <div class="kpi-value">{{ formatBytes(kpi.bytes_out) }}</div>
        <div class="kpi-hint">平均 {{ formatRate(kpi.avg_out_bps) }}</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">峰值下行</div>
        <div class="kpi-value">{{ formatRate(kpi.peak_in_bps) }}</div>
        <div class="kpi-hint">上行 {{ formatRate(kpi.peak_out_bps) }}</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">峰值连接</div>
        <div class="kpi-value">{{ formatNumber(kpi.peak_conns) }}</div>
        <div class="kpi-hint">{{ formatNumber(kpi.sessions) }} 条会话事件</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">应用 / DNS</div>
        <div class="kpi-value">{{ formatNumber(kpi.apps) }} / {{ formatNumber(kpi.dns) }}</div>
        <div class="kpi-hint">{{ formatNumber(kpi.domains) }} 个域名</div>
      </el-card>
    </div>

    <el-card shadow="never" class="panel">
      <template #header>
        <span class="panel-title">上下行流量与连接数趋势</span>
      </template>
      <ReChart :option="trendOption" :loading="loading" height="300px" />
    </el-card>

    <div class="top-grid">
      <el-card shadow="never" class="panel">
        <template #header><span class="panel-title">应用 Top 10</span></template>
        <vxe-table :data="apps" border show-overflow size="small" height="260" empty-text="暂无应用数据">
          <vxe-column field="label" title="应用" min-width="160" />
          <vxe-column title="总流量" width="110" align="right">
            <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
          </vxe-column>
          <vxe-column title="峰值速率" width="110" align="right">
            <template #default="{ row }">{{ formatRate(Math.max(row.rate_in_max ?? 0, row.rate_out_max ?? 0)) }}</template>
          </vxe-column>
          <vxe-column field="conns_max" title="连接" width="80" align="right" />
        </vxe-table>
      </el-card>
      <el-card shadow="never" class="panel">
        <template #header><span class="panel-title">对端 Top 10</span></template>
        <vxe-table :data="peers" border show-overflow size="small" height="260" empty-text="暂无对端数据">
          <vxe-column field="label" title="对端 IP" min-width="160" />
          <vxe-column title="下行" width="100" align="right">
            <template #default="{ row }">{{ formatBytes(row.bytes_in) }}</template>
          </vxe-column>
          <vxe-column title="上行" width="100" align="right">
            <template #default="{ row }">{{ formatBytes(row.bytes_out) }}</template>
          </vxe-column>
          <vxe-column title="峰值" width="100" align="right">
            <template #default="{ row }">{{ formatRate(Math.max(row.rate_in_max ?? 0, row.rate_out_max ?? 0)) }}</template>
          </vxe-column>
        </vxe-table>
      </el-card>
    </div>

    <el-card shadow="never" class="panel">
      <template #header><span class="panel-title">最近会话（{{ sessions.length }} 条）</span></template>
      <vxe-table :data="sessions" border show-overflow size="small" height="260" empty-text="暂无会话（flow 日志可能未开启）">
        <vxe-column field="ts" title="时间" width="170">
          <template #default="{ row }">{{ formatTimestamp(row.ts) }}</template>
        </vxe-column>
        <vxe-column field="peer" title="对端" min-width="140" />
        <vxe-column field="app_name_zh" title="应用" min-width="140">
          <template #default="{ row }">{{ row.app_name_zh || row.app_name || "-" }}</template>
        </vxe-column>
        <vxe-column field="domain" title="域名" min-width="180" />
        <vxe-column title="协议/端口" width="140">
          <template #default="{ row }">
            {{ row.proto === 6 ? "TCP" : row.proto === 17 ? "UDP" : row.proto ?? "-" }} ·
            {{ row.sport ?? "-" }}→{{ row.dport ?? "-" }}
          </template>
        </vxe-column>
        <vxe-column title="字节" width="110" align="right">
          <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
        </vxe-column>
        <vxe-column title="用时" width="100" align="right">
          <template #default="{ row }">{{ formatDuration(row.dur_ms) }}</template>
        </vxe-column>
      </vxe-table>
    </el-card>
  </div>
</template>

<style scoped>
.detail-page {
  padding: 16px;
}

.page-head {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.title-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 12px;
  align-items: baseline;
}

.page-title {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
}

.page-subtitle {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.head-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
  margin: 12px 0;
}

.kpi-label {
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.kpi-value {
  margin-top: 6px;
  font-size: 24px;
  font-weight: 600;
}

.kpi-hint {
  margin-top: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.panel {
  margin-bottom: 14px;
  border-radius: var(--rp-radius-card);
}

.panel-title {
  font-size: 14px;
  font-weight: 600;
}

.top-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

@media (width <= 1100px) {
  .top-grid {
    grid-template-columns: 1fr;
  }
}
</style>
