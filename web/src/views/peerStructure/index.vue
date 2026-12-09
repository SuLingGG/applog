<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import { getPeerStructure, type PeerStructureResult } from "@/api/applog";
import { formatBytes, formatNumber, presetRange } from "@/utils/time";

defineOptions({ name: "PeerStructure" });

const loading = ref(false);
const range = ref(presetRange("24h"));
const data = ref<PeerStructureResult | null>(null);

const insights = computed<InsightItem[]>(() => {
  const d = data.value;
  if (!d) return [];
  return [
    {
      label: "对端数",
      value: formatNumber(d.peers),
      hint: `${formatNumber(d.total_flows)} 条流`,
      color: "var(--rp-c1)"
    },
    {
      label: "总流量",
      value: formatBytes(d.total_bytes),
      hint: "窗口内聚合值",
      color: "var(--rp-c2)"
    },
    {
      label: "Top1 集中度",
      value: `${d.top1_share.toFixed(1)}%`,
      hint: `Top5 ${d.top5_share.toFixed(1)}% · Top10 ${d.top10_share.toFixed(1)}%`,
      color: "var(--rp-c3)",
    },
    {
      label: "下行占比",
      value: `${d.in_pct.toFixed(1)}%`,
      hint: `上行 ${(100 - d.in_pct).toFixed(1)}%`,
      color: "var(--rp-foam)",
    }
  ];
});

async function load() {
  loading.value = true;
  try {
    data.value = await getPeerStructure({
      from: range.value.from,
      to: range.value.to,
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
  range.value = { ...payload };
  load();
}

onMounted(() => {
  load();
});
</script>

<template>
  <div class="peer-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="reset" />

    <PageInsight :items="insights" />

    <el-card shadow="never" class="table-card">
      <template #header>
        <div class="card-head">
          <span>对端流量结构</span>
          <span class="muted">
            按对端聚合；bytes_in=下行（s2c），bytes_out=上行（c2s）。地理来自 peer_geo 最新态，缺失显示“—”，不做 ASN 推断；占比基于窗口内对端快照总流量，表展示 Top 50；与 flow 总量可能有采样差异。
          </span>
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
          empty-text="暂无对端数据"
        >
          <vxe-column field="peer" title="对端 IP" min-width="190" />
          <vxe-column title="国家 / 地区" min-width="140">
            <template #default="{ row }">
              {{ [row.country, row.province, row.city].filter(Boolean).join(" / ") || row.geo_iso || "—" }}
            </template>
          </vxe-column>
          <vxe-column title="运营商" width="120">
            <template #default="{ row }">{{ row.isp || "—" }}</template>
          </vxe-column>
          <vxe-column field="bytes_total" title="总流量" width="120" align="right">
            <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
          </vxe-column>
          <vxe-column field="share" title="占比" width="100" align="right">
            <template #default="{ row }">{{ row.share.toFixed(2) }}%</template>
          </vxe-column>
          <vxe-column field="bytes_in" title="下行（入）" width="120" align="right">
            <template #default="{ row }">{{ formatBytes(row.bytes_in) }}</template>
          </vxe-column>
          <vxe-column field="bytes_out" title="上行（出）" width="120" align="right">
            <template #default="{ row }">{{ formatBytes(row.bytes_out) }}</template>
          </vxe-column>
          <vxe-column field="in_pct" title="下行占比" width="105" align="right">
            <template #default="{ row }">{{ row.in_pct.toFixed(1) }}%</template>
          </vxe-column>
          <vxe-column field="flows" title="流数" width="100" align="right">
            <template #default="{ row }">{{ formatNumber(row.flows) }}</template>
          </vxe-column>
          <vxe-column field="devices" title="设备数" width="90" align="right" />
        </vxe-table>
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.peer-page {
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
