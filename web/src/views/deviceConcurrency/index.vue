<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import { getDeviceConcurrency, type DeviceConcurrencyResult } from "@/api/applog";
import { formatNumber, formatTimestamp, presetRange } from "@/utils/time";

defineOptions({ name: "DeviceConcurrency" });

const loading = ref(false);
const range = ref(presetRange("24h"));
const data = ref<DeviceConcurrencyResult | null>(null);

function duration(ms?: number): string {
  if (!ms || ms <= 0) return "-";
  const min = Math.round(ms / 60000);
  if (min < 60) return `${min} 分钟`;
  const h = Math.floor(min / 60);
  return `${h} 小时 ${min % 60} 分`;
}

const insights = computed<InsightItem[]>(() => {
  const d = data.value;
  if (!d) return [];
  const activeRate = d.devices ? (d.active_devices / d.devices) * 100 : 0;
  return [
    {
      label: "设备数",
      value: formatNumber(d.devices),
      hint: `${formatNumber(d.total_samples)} 条 ip 快照`,
      color: "var(--rp-c1)"
    },
    {
      label: "活跃设备",
      value: formatNumber(d.active_devices),
      hint: `占 ${activeRate.toFixed(1)}% · conns > 0`,
      color: "var(--rp-foam)",
      progress: activeRate
    },
    {
      label: "活跃并发 P95",
      value: formatNumber(Math.round(d.p95)),
      hint: `全局活跃样本 p50 ${formatNumber(Math.round(d.p50))}`,
      color: "var(--rp-c3)"
    },
    {
      label: "峰值连接数",
      value: formatNumber(d.peak),
      hint: "单设备单快照最大值",
      color: "var(--rp-c4)"
    }
  ];
});

async function load() {
  loading.value = true;
  try {
    data.value = await getDeviceConcurrency({
      from: range.value.from,
      to: range.value.to,
      limit: 200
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
  range.value = { ...payload };
  load();
}

onMounted(() => {
  load();
});
</script>

<template>
  <div class="concurrency-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="reset" />

    <PageInsight :items="insights" />

    <el-card shadow="never" class="table-card">
      <template #header>
        <div class="card-head">
          <span>设备并发基线</span>
          <span class="muted">p50/p95 只统计 conns &gt; 0 的活跃样本；conns=0 表示离线或空闲，不算缺失</span>
        </div>
      </template>
      <div class="table-fill">
        <vxe-table
          :data="data?.rows ?? []"
          :loading="loading"
          height="100%"
          size="small"
          show-overflow
          :row-config="{ isHover: true }"
          empty-text="暂无 ip 快照"
        >
          <vxe-column field="dev" title="内网 IP" min-width="150" />
          <vxe-column field="mac" title="MAC" width="150" />
          <vxe-column field="bridge" title="接口" width="120" />
          <vxe-column field="active_samples" title="活跃样本" width="140" align="right">
            <template #default="{ row }">
              {{ formatNumber(row.active_samples) }} / {{ formatNumber(row.samples) }}
            </template>
          </vxe-column>
          <vxe-column field="p50" title="P50" width="80" align="right">
            <template #default="{ row }">{{ Math.round(row.p50) }}</template>
          </vxe-column>
          <vxe-column field="p95" title="P95" width="80" align="right">
            <template #default="{ row }">{{ Math.round(row.p95) }}</template>
          </vxe-column>
          <vxe-column field="peak" title="峰值" width="90" align="right" />
          <vxe-column field="peak_ratio" title="峰值/P50" width="100" align="right">
            <template #default="{ row }">{{ row.peak_ratio ? `${row.peak_ratio.toFixed(1)}x` : "—" }}</template>
          </vxe-column>
          <vxe-column field="online_ms" title="在线时长" width="110">
            <template #default="{ row }">{{ duration(row.online_ms) }}</template>
          </vxe-column>
          <vxe-column field="last_seen" title="最近样本" width="160">
            <template #default="{ row }">{{ formatTimestamp(row.last_seen) }}</template>
          </vxe-column>
        </vxe-table>
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.concurrency-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - var(--app-header-height, 52px));
  padding: 16px;
  overflow: hidden;
  box-sizing: border-box;
}

.table-card {
  flex: 1;
  min-height: 0;
  border-radius: var(--rp-radius-card);
}

.table-card :deep(.el-card__body) {
  height: calc(100% - 54px);
  padding: 0;
}

.table-fill {
  height: 100%;
}

.card-head {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: baseline;
  font-size: 14px;
  font-weight: 600;
}

.card-head .muted {
  color: var(--app-text-secondary);
  font-size: 12px;
  font-weight: 400;
}
</style>
