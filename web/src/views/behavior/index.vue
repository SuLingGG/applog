<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import { getBehavior, getDevices, type BehaviorResult, type DeviceRow } from "@/api/applog";
import { formatBytes, formatNumber, presetRange } from "@/utils/time";

defineOptions({ name: "Behavior" });

const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const data = ref<BehaviorResult | null>(null);
const range = ref(presetRange("24h"));
const filters = reactive({ sender: "" });

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender || "未知 sender", value: item.sender }))
);
const rows = computed(() => data.value?.rows ?? []);
const alerts = computed(() => rows.value.filter(row => row.fanout_alert).length);

async function load() {
  loading.value = true;
  try {
    data.value = await getBehavior({
      from: range.value.from,
      to: range.value.to,
      sender: filters.sender,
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
  <div class="behavior-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="reset">
      <el-form-item label="设备">
        <el-select v-model="filters.sender" clearable placeholder="全部采集端" style="width: 210px">
          <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
    </QueryForm>

    <div class="kpi-row">
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">新设备</div>
        <div class="kpi-value">{{ formatNumber(data?.new_devices) }}</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">Fan-out 异常</div>
        <div class="kpi-value">{{ formatNumber(alerts) }}</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">IP 多 MAC</div>
        <div class="kpi-value">{{ formatNumber(data?.conflict_ips.length) }}</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">MAC 多 IP</div>
        <div class="kpi-value">{{ formatNumber(data?.conflict_macs.length) }}</div>
      </el-card>
    </div>

    <el-card shadow="never" class="table-card">
      <div class="table-fill">
        <vxe-table :data="rows" :loading="loading" height="100%" size="medium" show-overflow empty-text="暂无设备行为">
          <vxe-column field="dev" title="内网 IP" width="140" />
          <vxe-column v-if="rows.some(row => !!row.hostname)" field="hostname" title="主机名" min-width="150" />
          <vxe-column field="mac" title="MAC" width="150" />
          <vxe-column field="flows" title="流数" width="90" align="right">
            <template #default="{ row }">{{ formatNumber(row.flows) }}</template>
          </vxe-column>
          <vxe-column field="peers" title="独立对端" width="100" align="right" />
          <vxe-column field="domains" title="独立域名" width="100" align="right" />
          <vxe-column field="short_flows" title="短连接" width="90" align="right" />
          <vxe-column field="bytes" title="流量" width="110" align="right">
            <template #default="{ row }">{{ formatBytes(row.bytes) }}</template>
          </vxe-column>
          <vxe-column title="标记" width="160">
            <template #default="{ row }">
              <el-tag v-if="row.new" type="success" size="small" class="tag-gap">新设备</el-tag>
              <el-tag v-if="row.fanout_alert" type="danger" size="small" class="tag-gap">fan-out</el-tag>
              <span v-if="!row.new && !row.fanout_alert">—</span>
            </template>
          </vxe-column>
        </vxe-table>
      </div>
    </el-card>

    <div class="conflict-grid">
      <el-card shadow="never">
        <template #header>IP ↔ MAC 冲突</template>
        <div v-if="!data?.conflict_ips.length" class="empty">无</div>
        <div v-for="item in data?.conflict_ips" :key="item.dev" class="conflict-row">
          <span>{{ item.dev }}</span><span>{{ item.macs }} 个 MAC</span>
        </div>
      </el-card>
      <el-card shadow="never">
        <template #header>MAC ↔ IP 冲突</template>
        <div v-if="!data?.conflict_macs.length" class="empty">无</div>
        <div v-for="item in data?.conflict_macs" :key="item.mac" class="conflict-row">
          <span>{{ item.mac }}</span><span>{{ item.devs }} 个 IP</span>
        </div>
      </el-card>
    </div>
  </div>
</template>

<style scoped>
.behavior-page {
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
.tag-gap {
  margin-right: 4px;
}
.conflict-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  max-height: 180px;
}
.conflict-row {
  display: flex;
  justify-content: space-between;
  padding: 4px 0;
  font-size: 13px;
}
.empty {
  color: var(--app-text-secondary);
  font-size: 13px;
}
</style>
