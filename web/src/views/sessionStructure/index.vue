<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import { getSessionStructure, type SessionStructureResult } from "@/api/applog";
import { formatBytes, formatNumber, formatTimestamp, presetRange } from "@/utils/time";

defineOptions({ name: "SessionStructure" });

const loading = ref(false);
const range = ref(presetRange("24h"));
const data = ref<SessionStructureResult | null>(null);

function pct(value: number, total: number): string {
  return total ? `${((value / total) * 100).toFixed(1)}%` : "0.0%";
}

function duration(ms?: number): string {
  if (!ms || ms <= 0) return "-";
  if (ms < 1000) return `${Math.round(ms)} ms`;
  if (ms < 60000) return `${(ms / 1000).toFixed(1)} s`;
  return `${(ms / 60000).toFixed(1)} min`;
}

const insights = computed<InsightItem[]>(() => {
  const d = data.value;
  if (!d) return [];
  const knownRate = d.flows ? (d.dur_known / d.flows) * 100 : 0;
  return [
    {
      label: "会话数",
      value: formatNumber(d.flows),
      hint: `${formatNumber(d.dur_known)} 条有时长 · ${knownRate.toFixed(1)}%`,
      color: "var(--rp-c1)"
    },
    {
      label: "短会话",
      value: pct(d.short_1s, d.flows),
      hint: `<1s · ${formatNumber(d.short_1s)} 条`,
      color: "var(--rp-c3)",
      progress: d.flows ? (d.short_1s / d.flows) * 100 : 0
    },
    {
      label: "长会话",
      value: pct(d.long_60s, d.flows),
      hint: `≥60s · ${formatNumber(d.long_60s)} 条`,
      color: "var(--rp-gold)",
      progress: d.flows ? (d.long_60s / d.flows) * 100 : 0
    },
    {
      label: "P95 时长",
      value: duration(d.p95),
      hint: `P50 ${duration(d.p50)} · 按有时长样本`,
      color: "var(--rp-c2)"
    }
  ];
});

async function load() {
  loading.value = true;
  try {
    data.value = await getSessionStructure({
      from: range.value.from,
      to: range.value.to,
      limit: 20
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
  <div class="session-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="reset" />

    <PageInsight :items="insights" />

    <div class="data-note">
      flow 可能按采样率抽样；dur_ms 覆盖约 67%。短/长会话占比以总会话为分母，p50/p95
      只统计有时长样本；应用/域名仅作特征列，不进入全局分母。
    </div>

    <div class="structure-grid">
      <el-card shadow="never" class="panel">
        <template #header>时长分布</template>
        <div class="table-fill">
          <vxe-table
            :data="data?.duration_rows ?? []"
            :loading="loading"
            height="100%"
            size="small"
            show-overflow
            empty-text="暂无会话数据"
          >
            <vxe-column field="label" title="时长" min-width="130" />
            <vxe-column field="flows" title="会话" width="90" align="right">
              <template #default="{ row }">{{ formatNumber(row.flows) }}</template>
            </vxe-column>
            <vxe-column field="pct" title="占比" width="90" align="right">
              <template #default="{ row }">{{ row.pct.toFixed(1) }}%</template>
            </vxe-column>
            <vxe-column field="bytes" title="流量" width="110" align="right">
              <template #default="{ row }">{{ formatBytes(row.bytes) }}</template>
            </vxe-column>
          </vxe-table>
        </div>
      </el-card>

      <el-card shadow="never" class="panel">
        <template #header>大小分布</template>
        <div class="table-fill">
          <vxe-table
            :data="data?.size_rows ?? []"
            :loading="loading"
            height="100%"
            size="small"
            show-overflow
            empty-text="暂无会话数据"
          >
            <vxe-column field="label" title="单会话大小" min-width="130" />
            <vxe-column field="flows" title="会话" width="90" align="right">
              <template #default="{ row }">{{ formatNumber(row.flows) }}</template>
            </vxe-column>
            <vxe-column field="pct" title="占比" width="90" align="right">
              <template #default="{ row }">{{ row.pct.toFixed(1) }}%</template>
            </vxe-column>
            <vxe-column field="bytes" title="流量" width="110" align="right">
              <template #default="{ row }">{{ formatBytes(row.bytes) }}</template>
            </vxe-column>
          </vxe-table>
        </div>
      </el-card>
    </div>

    <el-card shadow="never" class="panel longest-panel">
      <template #header>
        <div class="card-head">
          <span>长连接 Top</span>
          <span class="muted">
            时长按“有时长样本”排序；应用/域名是 20%–50% 特征列，仅展示，不做全局分母。
          </span>
        </div>
      </template>
      <div class="table-fill">
        <vxe-table
          :data="data?.longest ?? []"
          :loading="loading"
          height="100%"
          size="small"
          show-overflow
          empty-text="暂无长连接"
        >
          <vxe-column field="ts" title="时间" width="160">
            <template #default="{ row }">{{ formatTimestamp(row.ts) }}</template>
          </vxe-column>
          <vxe-column field="dev" title="内网 IP" width="150" />
          <vxe-column field="peer" title="对端 IP" width="150" />
          <vxe-column field="ifname" title="接口" width="100" />
          <vxe-column field="dur_ms" title="时长" width="100" align="right">
            <template #default="{ row }">{{ duration(row.dur_ms) }}</template>
          </vxe-column>
          <vxe-column field="bytes_total" title="流量" width="100" align="right">
            <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
          </vxe-column>
          <vxe-column field="app_name" title="应用" min-width="130">
            <template #default="{ row }">{{ row.app_name && row.app_name !== "Unknown" ? row.app_name : "—" }}</template>
          </vxe-column>
          <vxe-column field="domain" title="域名" min-width="180">
            <template #default="{ row }">{{ row.domain || "—" }}</template>
          </vxe-column>
        </vxe-table>
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.session-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - var(--app-header-height, 52px));
  padding: 16px;
  overflow-y: auto;
  box-sizing: border-box;
}

.data-note {
  padding: 0 2px;
  color: var(--app-text-secondary);
  font-size: 12px;
  line-height: 1.5;
}

.structure-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  flex: none;
}

.panel {
  height: 360px;
  border-radius: var(--rp-radius-card);
}

.panel :deep(.el-card__header) {
  padding: 10px 14px;
  font-size: 13px;
  font-weight: 600;
}

.panel :deep(.el-card__body) {
  height: calc(100% - 42px);
  padding: 0;
}

.table-fill {
  height: 100%;
}

.longest-panel {
  height: 320px;
  flex: none;
}

.card-head {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: baseline;
  font-size: 13px;
  font-weight: 600;
}

.card-head .muted {
  color: var(--app-text-secondary);
  font-size: 12px;
  font-weight: 400;
}

@media (max-width: 980px) {
  .data-note {
  padding: 0 2px;
  color: var(--app-text-secondary);
  font-size: 12px;
  line-height: 1.5;
}

.structure-grid {
    grid-template-columns: 1fr;
  }
}
</style>
