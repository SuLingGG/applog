<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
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
const warnCount = computed(() => items.value.filter(i => i.severity === "warn").length);

const kindLabel: Record<string, string> = {
  retrans: "重传",
  rtt: "时延",
  fanout: "Fan-out",
  mac_conflict: "IP↔MAC",
  ip_conflict: "MAC↔IP",
  nxdomain: "NXDOMAIN"
};

function displayValue(item: AnomalyItem): string {
  if (item.metric === "retrans_rate" || item.metric === "nxdomain_rate") return `${(item.value * 100).toFixed(1)}%`;
  if (item.metric === "rtt_p95_us") return `${(item.value / 1000).toFixed(0)} ms`;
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
        <el-select v-model="filters.sender" clearable placeholder="全部 sender" style="width: 210px">
          <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
    </QueryForm>

    <div class="kpi-row">
      <el-card shadow="never" class="kpi-card"><div class="kpi-label">异常总数</div><div class="kpi-value">{{ formatNumber(items.length) }}</div></el-card>
      <el-card shadow="never" class="kpi-card"><div class="kpi-label">需关注</div><div class="kpi-value">{{ formatNumber(warnCount) }}</div></el-card>
      <el-card shadow="never" class="kpi-card"><div class="kpi-label">时间范围</div><div class="kpi-value small">{{ range.from.slice(5,16) }} ~ {{ range.to.slice(5,16) }}</div></el-card>
    </div>

    <el-card shadow="never" class="table-card">
      <div class="table-fill">
        <vxe-table :data="items" :loading="loading" height="100%" size="medium" show-overflow empty-text="当前窗口未发现异常">
          <vxe-column field="severity" title="级别" width="80">
            <template #default="{ row }">
              <el-tag :type="row.severity === 'warn' ? 'warning' : 'info'" size="small">
                {{ row.severity === "warn" ? "关注" : "提示" }}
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
  height: calc(100vh - 56px);
  overflow: hidden;
  padding-bottom: 16px;
}
.kpi-row { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
.kpi-card { border-radius: 12px; }
.kpi-label { color: var(--app-text-secondary); font-size: 12px; }
.kpi-value { margin-top: 6px; font-size: 22px; font-weight: 600; }
.kpi-value.small { font-size: 15px; }
.table-card { flex: 1; min-height: 0; }
.table-fill { height: 100%; }
</style>
