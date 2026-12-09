<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import { getDevices, getDNSIntel, type DeviceRow, type DomainIntelResult } from "@/api/applog";
import { formatNumber, presetRange } from "@/utils/time";

defineOptions({ name: "DomainIntel" });

const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const data = ref<DomainIntelResult | null>(null);
const range = ref(presetRange("24h"));
const filters = reactive({ sender: "" });

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender || "未知 sender", value: item.sender }))
);
const rows = computed(() => data.value?.rows ?? []);
const counts = computed(() => {
  let created = 0, up = 0, down = 0;
  rows.value.forEach(row => {
    if (row.prev_hits === 0 && row.hits > 0) created++;
    else if (row.change > 0.2) up++;
    else if (row.change < -0.2) down++;
  });
  return { created, up, down };
});

function trend(row: { hits: number; prev_hits: number; change: number }): { text: string; type: "success" | "danger" | "info" | "warning" } {
  if (row.prev_hits === 0 && row.hits > 0) return { text: "新增", type: "success" };
  if (row.change > 0.2) return { text: `↑ ${(row.change * 100).toFixed(0)}%`, type: "warning" };
  if (row.change < -0.2) return { text: `↓ ${(Math.abs(row.change) * 100).toFixed(0)}%`, type: "danger" };
  return { text: "平稳", type: "info" };
}

function nxRate(row: { nxdomain: number; hits: number }): string {
  if (!row.hits) return "0%";
  return `${((row.nxdomain / row.hits) * 100).toFixed(1)}%`;
}

function linkRate(row: { linked: number; answers: number }): string {
  if (!row.answers) return "—";
  return `${((row.linked / row.answers) * 100).toFixed(0)}%`;
}

async function load() {
  loading.value = true;
  try {
    data.value = await getDNSIntel({
      from: range.value.from,
      to: range.value.to,
      sender: filters.sender,
      limit: 100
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
  <div class="domain-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="reset">
      <el-form-item label="设备">
        <el-select v-model="filters.sender" clearable placeholder="全部采集端" style="width: 210px">
          <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
    </QueryForm>

    <div class="kpi-row">
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">新增域名</div>
        <div class="kpi-value">{{ formatNumber(counts.created) }}</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">上升域名</div>
        <div class="kpi-value">{{ formatNumber(counts.up) }}</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">下降域名</div>
        <div class="kpi-value">{{ formatNumber(counts.down) }}</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">域名总数</div>
        <div class="kpi-value">{{ formatNumber(rows.length) }}</div>
      </el-card>
    </div>

    <el-card shadow="never" class="table-card">
      <div class="table-fill">
        <vxe-table :data="rows" :loading="loading" height="100%" size="medium" show-overflow empty-text="暂无 DNS 数据">
          <vxe-column field="qname" title="域名" min-width="260" />
          <vxe-column field="hits" title="当前查询" width="110" align="right">
            <template #default="{ row }">{{ formatNumber(row.hits) }}</template>
          </vxe-column>
          <vxe-column field="prev_hits" title="上一窗口" width="110" align="right">
            <template #default="{ row }">{{ formatNumber(row.prev_hits) }}</template>
          </vxe-column>
          <vxe-column title="趋势" width="110">
            <template #default="{ row }">
              <el-tag :type="trend(row).type" size="small">{{ trend(row).text }}</el-tag>
            </template>
          </vxe-column>
          <vxe-column field="devices" title="设备数" width="90" align="right" />
          <vxe-column title="NXDOMAIN" width="110" align="right">
            <template #default="{ row }">{{ nxRate(row) }}</template>
          </vxe-column>
          <vxe-column title="DNS→flow" width="110" align="right">
            <template #default="{ row }">{{ linkRate(row) }}</template>
          </vxe-column>
          <vxe-column field="answers" title="应答数" width="100" align="right">
            <template #default="{ row }">{{ formatNumber(row.answers) }}</template>
          </vxe-column>
        </vxe-table>
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.domain-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - var(--app-header-height, 52px));
  overflow: hidden;
  padding: 16px;
}
.kpi-row {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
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
.table-card {
  flex: 1;
  min-height: 0;
}
.table-fill {
  height: 100%;
}
</style>
