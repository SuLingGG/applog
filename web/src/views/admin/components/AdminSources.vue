<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { ElMessage } from "element-plus";
import {
  getDevices,
  getQuality,
  type DeviceRow,
  type QualityResult
} from "@/api/applog";
import { formatNumber, formatTimestamp, presetRange } from "@/utils/time";

const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const quality = ref<QualityResult | null>(null);
const range = presetRange("24h");

const activeCount = computed(() => {
  const now = Date.now();
  return devices.value.filter(d => d.last_seen && now - new Date(d.last_seen).getTime() <= 86400000)
    .length;
});

function samplingText(sampling?: Record<string, number>): string {
  if (!sampling) return "—";
  return `flow 1/${sampling.flow ?? 1} · dns 1/${sampling.dns ?? 1}`;
}

function capsText(caps?: Record<string, unknown>): string {
  if (!caps) return "—";
  return Object.entries(caps)
    .map(([kind, fields]) => `${kind}:${Array.isArray(fields) ? fields.length : 0}`)
    .join(" · ");
}

async function load() {
  loading.value = true;
  try {
    const [d, q] = await Promise.all([
      getDevices(),
      getQuality({ from: range.from, to: range.to })
    ]);
    devices.value = d?.rows ?? [];
    quality.value = q;
  } catch {
    ElMessage.error("加载数据源失败");
    devices.value = [];
    quality.value = null;
  } finally {
    loading.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div v-loading="loading" class="sources">
    <div class="kpi-grid">
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">发送端</div>
        <div class="kpi-value">{{ formatNumber(devices.length) }}</div>
        <div class="kpi-hint">{{ activeCount }} 台 24h 内有数据</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">Batch</div>
        <div class="kpi-value">{{ formatNumber(quality?.batches) }}</div>
        <div class="kpi-hint">接收 {{ formatNumber(quality?.accepted) }} 条</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">重复 / 死信</div>
        <div class="kpi-value">{{ formatNumber(quality?.duplicates) }} / {{ formatNumber(quality?.rejected) }}</div>
        <div class="kpi-hint">幂等去重不重复计数</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">最后批次</div>
        <div class="kpi-value small">{{ formatTimestamp(quality?.last_batch_at) }}</div>
        <div class="kpi-hint">UTC 接收时间</div>
      </el-card>
    </div>

    <el-card shadow="never" class="panel">
      <template #header>数据源</template>
      <vxe-table :data="devices" size="small" max-height="360" show-overflow empty-text="暂无发送端">
        <vxe-column field="sender" title="Sender" width="160" />
        <vxe-column field="last_seen" title="最后上报" width="180">
          <template #default="{ row }">{{ formatTimestamp(row.last_seen) }}</template>
        </vxe-column>
        <vxe-column field="rulepack" title="规则库" width="160" />
        <vxe-column title="采样率" width="170">
          <template #default="{ row }">{{ samplingText(row.sampling) }}</template>
        </vxe-column>
        <vxe-column title="能力声明" min-width="260">
          <template #default="{ row }">{{ capsText(row.capabilities_by_type) }}</template>
        </vxe-column>
      </vxe-table>
    </el-card>

    <el-card shadow="never" class="panel">
      <template #header>最近死信</template>
      <vxe-table :data="quality?.recent_errors ?? []" size="small" max-height="240" show-overflow empty-text="没有死信">
        <vxe-column field="received_at" title="接收时间" width="180">
          <template #default="{ row }">{{ formatTimestamp(row.received_at) }}</template>
        </vxe-column>
        <vxe-column field="sender" title="Sender" width="150" />
        <vxe-column field="type" title="类型" width="100" />
        <vxe-column field="reason" title="原因" min-width="320" />
      </vxe-table>
    </el-card>
  </div>
</template>

<style scoped>
.sources { display: flex; flex-direction: column; gap: 12px; }
.kpi-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
.kpi-card { border-radius: var(--rp-radius-card); }
.kpi-label { color: var(--app-text-secondary); font-size: 12px; }
.kpi-value { margin-top: 6px; font-size: 22px; font-weight: 600; }
.kpi-value.small { font-size: 15px; }
.kpi-hint { margin-top: 4px; color: var(--app-muted); font-size: 12px; }
.panel { border-radius: var(--rp-radius-card); }
</style>
