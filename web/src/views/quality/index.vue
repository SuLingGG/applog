<script setup lang="ts">
import { onMounted, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import { getQuality, type QualityResult } from "@/api/applog";
import { formatNumber, formatTimestamp, presetRange } from "@/utils/time";

defineOptions({ name: "Quality" });

const loading = ref(false);
const data = ref<QualityResult | null>(null);
const range = ref(presetRange("24h"));

function samplingText(sampling?: Record<string, number>): string {
  if (!sampling) return "-";
  const flow = sampling.flow ?? 1;
  const dns = sampling.dns ?? 1;
  return `flow 1/${flow} · dns 1/${dns}`;
}

function lagType(seconds?: number): "danger" | "warning" | "success" {
  if ((seconds ?? 0) > 300) return "danger";
  if ((seconds ?? 0) > 60) return "warning";
  return "success";
}

async function load() {
  loading.value = true;
  try {
    data.value = await getQuality({ from: range.value.from, to: range.value.to });
  } catch {
    data.value = null;
  } finally {
    loading.value = false;
  }
}

function handleSearch(payload: { from: string; to: string }) {
  range.value = { ...payload };
  void load();
}

onMounted(load);
</script>

<template>
  <div class="quality-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="handleSearch" />

    <div class="kpi-grid">
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">Batch 数</div>
        <div class="kpi-value">{{ formatNumber(data?.batches) }}</div>
        <div class="kpi-hint">区间内 ingest 请求</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">记录数</div>
        <div class="kpi-value">{{ formatNumber(data?.records) }}</div>
        <div class="kpi-hint">接收 {{ formatNumber(data?.accepted) }} 条</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">重复</div>
        <div class="kpi-value">{{ formatNumber(data?.duplicates) }}</div>
        <div class="kpi-hint">幂等键去重，未重复计数</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">死信 / 过期</div>
        <div class="kpi-value">{{ formatNumber(data?.rejected) }} / {{ formatNumber(data?.expired) }}</div>
        <div class="kpi-hint">见下方最近死信</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">最后批次</div>
        <div class="kpi-value small">{{ formatTimestamp(data?.last_batch_at) }}</div>
        <div class="kpi-hint">UTC 接收时间</div>
      </el-card>
    </div>

    <el-card shadow="never" class="panel">
      <template #header><span class="panel-title">设备接入状态</span></template>
      <vxe-table :data="data?.devices ?? []" show-overflow size="small" max-height="280"
          :sort-config="{ trigger: 'cell' }" empty-text="暂无设备">
        <vxe-column field="sender" title="Sender" min-width="160"  sortable />
        <vxe-column field="last_seen" title="最后数据" width="180" sortable>
          <template #default="{ row }">{{ formatTimestamp(row.last_seen) }}</template>
        </vxe-column>
        <vxe-column field="lag_seconds" title="滞后" width="120" align="right" sortable>
          <template #default="{ row }">
            <el-tag :type="lagType(row.lag_seconds)" size="small">{{ row.lag_seconds }} s</el-tag>
          </template>
        </vxe-column>
        <vxe-column field="rulepack" title="规则库" min-width="170"  sortable />
        <vxe-column title="采样率" min-width="180">
          <template #default="{ row }">{{ samplingText(row.sampling) }}</template>
        </vxe-column>
      </vxe-table>
    </el-card>

    <el-card shadow="never" class="panel">
      <template #header>
        <div class="panel-head">
          <span class="panel-title">字段可观测性</span>
          <span class="panel-sub">声明来自 capabilities；NULL 表示旧数据/未采集，不是 0</span>
        </div>
      </template>
      <vxe-table :data="data?.field_coverage ?? []" show-overflow size="small" max-height="420"
          :sort-config="{ trigger: 'cell' }" empty-text="暂无字段覆盖数据">
        <vxe-column field="sender" title="Sender" width="150" sortable />
        <vxe-column field="type" title="类型" width="90" sortable />
        <vxe-column field="field" title="字段" width="150" sortable />
        <vxe-column field="rows" title="样本" width="100" align="right" sortable />
        <vxe-column field="filled" title="有值" width="100" align="right" sortable />
        <vxe-column field="fill_rate" title="填充率" width="110" align="right" sortable>
          <template #default="{ row }">{{ ((row.fill_rate ?? 0) * 100).toFixed(1) }}%</template>
        </vxe-column>
        <vxe-column field="declared" title="capability" width="110" align="center">
          <template #default="{ row }">
            <el-tag :type="row.declared ? 'success' : 'info'" size="small">
              {{ row.declared ? "已声明" : "未声明" }}
            </el-tag>
          </template>
        </vxe-column>
      </vxe-table>
    </el-card>

    <el-card shadow="never" class="panel">
      <template #header><span class="panel-title">最近死信（最多 20 条）</span></template>
      <vxe-table :data="data?.recent_errors ?? []" show-overflow size="small" max-height="240"
          :sort-config="{ trigger: 'cell' }" empty-text="没有死信，接入正常">
        <vxe-column field="received_at" title="接收时间" width="180" sortable>
          <template #default="{ row }">{{ formatTimestamp(row.received_at) }}</template>
        </vxe-column>
        <vxe-column field="sender" title="Sender" width="150"  sortable />
        <vxe-column field="type" title="类型" width="100"  sortable />
        <vxe-column field="seq" title="Seq" width="90" align="right"  sortable />
        <vxe-column field="reason" title="原因" min-width="320"  sortable />
      </vxe-table>
    </el-card>
  </div>
</template>

<style scoped>
.quality-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 16px;
}

.page-head {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: baseline;
  margin-bottom: 8px;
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

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
  margin-bottom: 0;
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

.kpi-value.small {
  font-size: 15px;
  font-weight: 500;
}

.kpi-hint {
  margin-top: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.panel {
  margin-bottom: 0;
  border-radius: var(--rp-radius-card);
}

.panel-head {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 10px;
  align-items: baseline;
}

.panel-title {
  font-size: 14px;
  font-weight: 600;
}

.panel-sub {
  color: var(--app-text-secondary);
  font-size: 12px;
}
</style>
