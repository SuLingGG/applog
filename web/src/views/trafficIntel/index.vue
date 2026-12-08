<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import { getDevices, getTrafficIntel, type DeviceRow, type TrafficIntelResult } from "@/api/applog";
import { formatNumber, formatTimestamp, presetRange } from "@/utils/time";

defineOptions({ name: "TrafficIntel" });

const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const data = ref<TrafficIntelResult | null>(null);
const range = ref(presetRange("24h"));
const filters = reactive({ sender: "" });

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender || "未知 sender", value: item.sender }))
);

async function load() {
  loading.value = true;
  try {
    data.value = await getTrafficIntel({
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
  <div class="traffic-intel-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="reset">
      <el-form-item label="设备">
        <el-select v-model="filters.sender" clearable placeholder="全部 sender" style="width: 210px">
          <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
    </QueryForm>

    <div class="kpi-row">
      <el-card shadow="never" class="kpi-card"><div class="kpi-label">命中次数</div><div class="kpi-value">{{ formatNumber(data?.total) }}</div></el-card>
      <el-card shadow="never" class="kpi-card"><div class="kpi-label">涉及设备</div><div class="kpi-value">{{ formatNumber(data?.devices) }}</div></el-card>
      <el-card shadow="never" class="kpi-card"><div class="kpi-label">策略数</div><div class="kpi-value">{{ formatNumber(data?.policies) }}</div></el-card>
      <el-card shadow="never" class="kpi-card"><div class="kpi-label">Dryrun</div><div class="kpi-value">{{ formatNumber(data?.dryrun) }}</div></el-card>
    </div>

    <div class="grid">
      <el-card shadow="never" class="table-card">
        <template #header>策略命中</template>
        <vxe-table :data="data?.policy_rows ?? []" :loading="loading" height="100%" size="small" show-overflow empty-text="暂无策略命中">
          <vxe-column field="policy_id" title="策略" width="80" />
          <vxe-column field="kind" title="类型" width="100" />
          <vxe-column field="mode" title="模式" width="90" />
          <vxe-column field="app" title="应用" min-width="130" />
          <vxe-column field="hits" title="次数" width="80" align="right" />
          <vxe-column field="devices" title="设备" width="70" align="right" />
          <vxe-column field="last" title="最近" width="150">
            <template #default="{ row }">{{ formatTimestamp(row.last) }}</template>
          </vxe-column>
        </vxe-table>
      </el-card>

      <el-card shadow="never" class="table-card">
        <template #header>设备命中</template>
        <vxe-table :data="data?.device_rows ?? []" :loading="loading" height="100%" size="small" show-overflow empty-text="暂无设备命中">
          <vxe-column field="dev" title="内网 IP" min-width="140" />
          <vxe-column field="hits" title="次数" width="80" align="right" />
          <vxe-column field="policies" title="策略数" width="80" align="right" />
          <vxe-column field="dsts" title="目的数" width="80" align="right" />
          <vxe-column field="last" title="最近" width="150">
            <template #default="{ row }">{{ formatTimestamp(row.last) }}</template>
          </vxe-column>
        </vxe-table>
      </el-card>
    </div>
  </div>
</template>

<style scoped>
.traffic-intel-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - 56px);
  overflow: hidden;
  padding-bottom: 16px;
}
.kpi-row {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}
.kpi-card { border-radius: var(--rp-radius-card); }
.kpi-label { color: var(--app-text-secondary); font-size: 12px; }
.kpi-value { margin-top: 6px; font-size: 22px; font-weight: 600; }
.grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; flex: 1; min-height: 0; }
.table-card { border-radius: var(--rp-radius-card); min-height: 0; }
.table-card :deep(.el-card__body) { height: calc(100% - 57px); }
</style>
