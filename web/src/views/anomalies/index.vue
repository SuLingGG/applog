<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import { getAnomalies, getDevices, type AnomalyItem, type DeviceRow } from "@/api/applog";
import { formatNumber, presetRange } from "@/utils/time";

defineOptions({ name: "Anomalies" });

const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const items = ref<AnomalyItem[]>([]);
const range = ref(presetRange("24h"));
const filters = reactive({ sender: "" });

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender || "未知 sender", value: item.sender }))
);
const criticalCount = computed(() => items.value.filter(i => i.severity === "critical").length);
const warnCount = computed(() => items.value.filter(i => i.severity === "warn").length);

const pageInsights = computed<InsightItem[]>(() => {
  const counts = new Map<string, number>();
  items.value.forEach(item => {
    counts.set(item.kind, (counts.get(item.kind) ?? 0) + 1);
  });
    const kinds = [...counts.entries()].sort((a, b) => b[1] - a[1]);
  return [
    {
      label: "异常总数",
      value: formatNumber(items.value.length),
      hint: "当前窗口",
      color: "var(--rp-c1)"
    },
    {
      label: "需关注",
      value: formatNumber(criticalCount.value + warnCount.value),
      hint: criticalCount.value ? `${criticalCount.value} 条 critical，建议优先处理` : warnCount.value ? "建议优先处理" : "暂无高危项",
      color: "var(--rp-gold)"
    },
    {
      label: "类型分布",
      value: kinds[0] ? `${kindLabel[kinds[0][0]] ?? kinds[0][0]} 最多` : "暂无异常",
      hint: kinds.map(([kind, value]) => `${kindLabel[kind] ?? kind} ${value}`).join(" · ") || "当前窗口无数据",
      color: "var(--rp-c2)"
    },
    {
      label: "时间范围",
      value: range.value.from.slice(5, 16).replace("T", " "),
      hint: `至 ${range.value.to.slice(5, 16).replace("T", " ")}`,
      color: "var(--rp-c3)"
    }
  ];
});

const kindLabel: Record<string, string> = {
  retrans: "重传",
  rtt: "时延",
  fanout: "Fan-out",
  mac_conflict: "IP↔MAC",
  ip_conflict: "MAC↔IP",
  nxdomain: "NXDOMAIN",
  dns_timeout: "DNS 超时",
  dns_slow: "DNS 慢解析",
  dns_upstream_timeout: "上游 DNS 超时",
  dns_upstream_nx: "上游 NXDOMAIN",
  dns_failure: "DNS 失败",
  dns_pairing: "DNS 配对",
  dns_legacy_mixed: "DNS 旧数据",
  dns_client_fanout: "DNS 客户端扇出",
  tcp_rst: "TCP RST",
  qoe_missing: "QoE 缺失",
  traffic_flow_join: "策略↔flow",
  rate_validity: "速率有效性",
  identification_coverage: "识别覆盖"
};

function displayValue(item: AnomalyItem): string {
  const percent = ["retrans_rate", "nxdomain_rate", "timeout_rate", "rst_rate", "join_coverage",
    "rtt_missing_rate", "noerror_rate", "pairing_rate", "rate_1s_valid_rate"].includes(item.metric);
  if (percent) return `${(item.value * 100).toFixed(1)}%`;
  if (item.metric === "rtt_p95_us") return `${(item.value / 1000).toFixed(0)} ms`;
  if (item.metric === "p95_ms") return `${item.value.toFixed(0)} ms`;
  return formatNumber(item.value);
}

async function load() {
  loading.value = true;
  try {
    const res = await getAnomalies({ from: range.value.from, to: range.value.to, sender: filters.sender });
    items.value = res?.items ?? [];
  } catch {
    items.value = [];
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
  range.value = { ...payload };
  load();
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
  <div class="anomaly-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="reset">
      <el-form-item label="设备">
        <el-select v-model="filters.sender" clearable placeholder="全部采集端" style="width: 210px">
          <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
    </QueryForm>

    <PageInsight :items="pageInsights" />

    <el-card shadow="never" class="table-card">
      <div class="table-fill">
        <vxe-table :data="items" :loading="loading" height="100%" size="medium" show-overflow empty-text="当前窗口未发现异常">
          <vxe-column field="severity" title="级别" width="80">
            <template #default="{ row }">
              <el-tag :type="row.severity === 'critical' ? 'danger' : row.severity === 'warn' ? 'warning' : 'info'" size="small">
                {{ row.severity === "critical" ? "严重" : row.severity === "warn" ? "关注" : "提示" }}
              </el-tag>
            </template>
          </vxe-column>
          <vxe-column field="kind" title="类型" width="110">
            <template #default="{ row }">{{ kindLabel[row.kind] ?? row.kind }}</template>
          </vxe-column>
          <vxe-column field="entity" title="对象" min-width="220" />
          <vxe-column title="数值" width="110" align="right">
            <template #default="{ row }">{{ displayValue(row) }}</template>
          </vxe-column>
          <vxe-column field="detail" title="说明" min-width="260" />
        </vxe-table>
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.anomaly-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - 52px);
  padding: 16px;
  overflow: hidden;
  box-sizing: border-box;
}
.table-card { flex: 1; min-height: 0; }
.table-fill { height: 100%; }
</style>
