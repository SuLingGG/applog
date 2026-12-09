<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import type { EChartsCoreOption } from "echarts/core";
import ReChart from "@/components/ReChart/index.vue";
import QueryForm from "@/components/QueryForm/index.vue";
import {
  getDevices,
  getExperience,
  type DeviceRow,
  type ExperienceResult
} from "@/api/applog";
import { formatBytes, formatNumber, presetRange } from "@/utils/time";
import { useChartTheme } from "@/utils/chartTheme";

defineOptions({ name: "Experience" });

const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const range = ref(presetRange("24h"));
const data = ref<ExperienceResult | null>(null);
const filters = reactive({ sender: "", dim: "app" as "app" | "ifname" | "domain" });

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender || "未知 sender", value: item.sender }))
);
const rows = computed(() => data.value?.rows ?? []);
const {
  palette: chartPalette,
  text: chartText,
  splitLine: chartSplit,
  tooltip: chartTooltip
} = useChartTheme();

const scatterOption = computed<EChartsCoreOption>(() => {
  const points = rows.value
    .filter(row => row.rtt_p95_us > 0 && row.flows > 0)
    .map(row => ({
      name: row.label,
      value: [row.rtt_p95_us / 1000, row.retrans_rate * 100, row.flows]
    }));
  return {
    animation: false,
    tooltip: {
      ...chartTooltip.value,
      formatter: (p: any) =>
        `${p.marker}${p.name}<br/>RTT p95: ${formatNumber(p.value[0])} ms<br/>重传率: ${p.value[1].toFixed(2)}%<br/>流数: ${formatNumber(p.value[2])}`
    },
    grid: { left: 58, right: 24, top: 28, bottom: 48 },
    xAxis: {
      type: "value",
      name: "RTT p95 / ms",
      nameTextStyle: { color: chartText.value, fontSize: 11 },
      axisLabel: { color: chartText.value, fontSize: 10 },
      splitLine: { lineStyle: { color: chartSplit.value, type: "dashed" } }
    },
    yAxis: {
      type: "value",
      name: "重传率 / %",
      nameTextStyle: { color: chartText.value, fontSize: 11 },
      axisLabel: { color: chartText.value, fontSize: 10 },
      splitLine: { lineStyle: { color: chartSplit.value, type: "dashed" } }
    },
    visualMap: {
      show: false,
      dimension: 1,
      pieces: [
        { lt: 0.5, color: chartPalette.value[1] },
        { gte: 0.5, lt: 2, color: chartPalette.value[6] },
        { gte: 2, color: chartPalette.value[3] }
      ]
    },
    series: [
      {
        type: "scatter",
        data: points,
        symbolSize: (value: number[]) => Math.max(6, Math.min(20, Math.sqrt(value[2]) * 1.35)),
        itemStyle: {
          opacity: 0.48,
          borderWidth: 0
        },
        emphasis: {
          scale: 1.2,
          itemStyle: { opacity: 0.9 },
          label: { show: true, formatter: "{b}", position: "top", fontSize: 11 }
        },
        label: { show: false }
      }
    ]
  };
});

async function load() {
  loading.value = true;
  try {
    data.value = await getExperience({
      from: range.value.from,
      to: range.value.to,
      sender: filters.sender,
      dim: filters.dim,
      limit: 50
    });
  } catch {
    data.value = null;
  } finally {
    loading.value = false;
  }
}

function handleSearch(payload: { from: string; to: string }) {
  range.value = { ...payload };
  load();
}

function reset(payload: { from: string; to: string }) {
  filters.sender = "";
  filters.dim = "app";
  range.value = { ...payload };
  load();
}

function pct(value?: number): string {
  return `${((value ?? 0) * 100).toFixed(2)}%`;
}

function us(value?: number): string {
  const v = value ?? 0;
  if (v >= 1_000_000) return `${(v / 1_000_000).toFixed(2)} s`;
  if (v >= 1000) return `${(v / 1000).toFixed(1)} ms`;
  return `${v} µs`;
}

async function loadDevices() {
  try {
    const res = await getDevices();
    devices.value = res?.rows ?? [];
  } catch {
    devices.value = [];
  }
}

onMounted(async () => {
  await loadDevices();
  await load();
});
</script>

<template>
  <div class="experience-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="reset">
      <el-form-item label="范围">
        <el-segmented
          v-model="filters.dim"
          :options="[
            { label: '应用', value: 'app' },
            { label: '接口', value: 'ifname' },
            { label: '域名', value: 'domain' }
          ]"
          @change="load"
        />
      </el-form-item>
      <el-form-item label="设备">
        <el-select v-model="filters.sender" clearable placeholder="全部采集端" style="width: 210px">
          <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
    </QueryForm>

    <div class="kpi-row">
      <el-card v-for="card in [
        { label: '会话数', value: formatNumber(data?.flows) },
        { label: 'RTT p95', value: us(data?.rtt_p95_us) },
        { label: '重传率', value: pct(data?.retrans_rate) },
        { label: '平均 MSS', value: formatNumber(data?.mss_avg) },
        { label: '流量', value: formatBytes(data?.bytes) }
      ]" :key="card.label" shadow="never" class="kpi-card">
        <div class="kpi-label">{{ card.label }}</div>
        <div class="kpi-value">{{ card.value }}</div>
      </el-card>
    </div>

    <div class="main-grid">
      <el-card shadow="never" class="panel chart-panel">
        <template #header>
          <div class="panel-head">
            <span class="panel-title">体验象限</span>
            <span class="panel-hint">气泡=流数 · 颜色=重传率（绿 &lt;0.5% / 黄 0.5–2% / 红 &gt;2%）</span>
          </div>
        </template>
        <ReChart :option="scatterOption" :loading="loading" height="320px" />
      </el-card>
      <el-card shadow="never" class="panel table-panel">
        <div class="table-fill">
          <vxe-table :data="rows" :loading="loading" height="100%" size="medium" show-overflow empty-text="暂无体验数据">
            <vxe-column field="label" title="应用/接口" min-width="160" />
            <vxe-column field="flows" title="流数" width="90" align="right">
              <template #default="{ row }">{{ formatNumber(row.flows) }}</template>
            </vxe-column>
            <vxe-column field="rtt_p95_us" title="RTT p95" width="110" align="right">
              <template #default="{ row }">{{ us(row.rtt_p95_us) }}</template>
            </vxe-column>
            <vxe-column field="retrans_rate" title="重传率" width="100" align="right">
              <template #default="{ row }">{{ pct(row.retrans_rate) }}</template>
            </vxe-column>
            <vxe-column field="mss_avg" title="MSS" width="90" align="right" />
            <vxe-column field="bytes" title="流量" width="110" align="right">
              <template #default="{ row }">{{ formatBytes(row.bytes) }}</template>
            </vxe-column>
            <vxe-column field="rtt_missing" title="无 RTT" width="90" align="right" />
          </vxe-table>
        </div>
      </el-card>
    </div>
  </div>
</template>

<style scoped>
.experience-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - var(--app-header-height, 52px));
  overflow: hidden;
  padding: 16px;
}
.kpi-row {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
}
.kpi-card {
  border-radius: var(--rp-radius-card);
}
.kpi-label {
  color: var(--app-text-secondary);
  font-size: 12px;
}
.kpi-value {
  margin-top: 6px;
  font-size: 22px;
  font-weight: 600;
}
.main-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  flex: 1;
  min-height: 0;
}
.panel {
  border-radius: var(--rp-radius-card);
  min-height: 0;
}
.panel-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
}
.panel-title {
  font-size: 15px;
  font-weight: 600;
}
.panel-hint {
  color: var(--app-text-secondary);
  font-size: 12px;
}
.table-panel :deep(.el-card__body) {
  height: 100%;
}
.table-fill {
  height: calc(100% - 0px);
}
@media (max-width: 1100px) {
  .kpi-row {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .main-grid {
    grid-template-columns: 1fr;
  }
}
</style>
