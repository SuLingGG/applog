<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import { getAssets, getDevices, type AssetRow, type DeviceRow } from "@/api/applog";
import { formatBytes, formatNumber, formatRate, formatTimestamp } from "@/utils/time";

defineOptions({ name: "Assets" });

const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const rows = ref<AssetRow[]>([]);
const filters = reactive({ sender: "", search: "" });

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender || "未知 sender", value: item.sender }))
);

const hasField = (field: keyof AssetRow) => {
  if (!rows.value.length) return false;
  const filled = rows.value.filter(row => Boolean(row[field])).length;
  return filled / rows.value.length >= 0.2;
};

async function load() {
  loading.value = true;
  try {
    const res = await getAssets({ ...filters, limit: 500 });
    rows.value = res?.rows ?? [];
  } catch {
    rows.value = [];
  } finally {
    loading.value = false;
  }
}

async function loadDevices() {
  try {
    const res = await getDevices();
    devices.value = res?.rows ?? [];
  } catch {
    devices.value = [];
  }
}

function reset() {
  filters.sender = "";
  filters.search = "";
  load();
}

function online(ms?: number): string {
  if (ms === undefined || ms === null) return "-";
  const sec = Math.floor(ms / 1000);
  if (sec < 60) return `${sec} 秒`;
  if (sec < 3600) return `${Math.floor(sec / 60)} 分`;
  if (sec < 86400) return `${Math.floor(sec / 3600)} 时`;
  return `${Math.floor(sec / 86400)} 天`;
}

onMounted(async () => {
  await loadDevices();
  await load();
});
</script>

<template>
  <div class="assets-page">
    <QueryForm :loading="loading" @search="load" @reset="reset">
      <el-form-item label="设备">
        <el-select v-model="filters.sender" clearable placeholder="全部采集端" style="width: 210px">
          <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
      <el-form-item label="搜索">
        <el-input v-model="filters.search" clearable placeholder="IP / 主机名 / MAC" style="width: 220px" />
      </el-form-item>
    </QueryForm>

    <el-card shadow="never" class="table-card">
      <div class="table-fill">
        <vxe-table
          :data="rows"
          :loading="loading"
          show-overflow
          height="100%"
          size="medium"
          :row-config="{ isHover: true, isCurrent: true }"
          empty-text="暂无设备资产（检查 ip 快照是否开启）"
        >
          <vxe-column field="dev" title="内网 IP" width="140" />
          <vxe-column v-if="hasField('hostname')" field="hostname" title="主机名" min-width="160" />
          <vxe-column field="mac" title="MAC" width="150" />
          <vxe-column v-if="hasField('vendor')" field="vendor" title="厂商" width="110" />
          <vxe-column field="bridge" title="网桥" width="110" />
          <vxe-column v-if="hasField('vlan')" field="vlan" title="VLAN" width="80" align="right" />
          <vxe-column field="ipver" title="IPv" width="70" align="right" />
          <vxe-column field="online_ms" title="在线时长" width="100" align="right">
            <template #default="{ row }">{{ online(row.online_ms) }}</template>
          </vxe-column>
          <vxe-column field="live" title="在线" width="70" align="center">
            <template #default="{ row }">
              <el-tag v-if="row.live === 1" type="success" size="small">在线</el-tag>
              <el-tag v-else-if="row.live === 0" type="info" size="small">离线</el-tag>
              <span v-else>—</span>
            </template>
          </vxe-column>
          <vxe-column field="conns" title="连接数" width="90" align="right">
            <template #default="{ row }">{{ formatNumber(row.conns) }}</template>
          </vxe-column>
          <vxe-column title="当前下行" width="120" align="right">
            <template #default="{ row }">
              <span v-if="row.rate_60s_valid === 1 && row.in_bps_60s != null">{{ formatRate(row.in_bps_60s) }}</span>
              <span v-else-if="row.rate_1s_valid === 1 && row.in_bps_1s != null">{{ formatRate(row.in_bps_1s) }}</span>
              <span v-else-if="row.in_bps == null">—</span>
              <span v-else>{{ formatRate(row.in_bps) }}</span>
            </template>
          </vxe-column>
          <vxe-column title="当前上行" width="120" align="right">
            <template #default="{ row }">
              <span v-if="row.rate_60s_valid === 1 && row.out_bps_60s != null">{{ formatRate(row.out_bps_60s) }}</span>
              <span v-else-if="row.rate_1s_valid === 1 && row.out_bps_1s != null">{{ formatRate(row.out_bps_1s) }}</span>
              <span v-else-if="row.out_bps == null">—</span>
              <span v-else>{{ formatRate(row.out_bps) }}</span>
            </template>
          </vxe-column>
          <vxe-column field="in_bytes" title="累计下行" width="110" align="right">
            <template #default="{ row }">{{ formatBytes(row.in_bytes) }}</template>
          </vxe-column>
          <vxe-column field="out_bytes" title="累计上行" width="110" align="right">
            <template #default="{ row }">{{ formatBytes(row.out_bytes) }}</template>
          </vxe-column>
          <vxe-column v-if="hasField('inblacklist')" field="inblacklist" title="黑名单" width="90" align="center">
            <template #default="{ row }">
              <el-tag v-if="row.inblacklist === 1" type="danger" size="small">是</el-tag>
              <span v-else>—</span>
            </template>
          </vxe-column>
          <vxe-column field="last_ts" title="最后上报" width="180">
            <template #default="{ row }">{{ formatTimestamp(row.last_ts) }}</template>
          </vxe-column>
        </vxe-table>
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.assets-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - var(--app-header-height, 52px));
  overflow: hidden;
  padding: 16px;
}
.table-card {
  flex: 1;
  min-height: 0;
}
.table-fill {
  height: 100%;
}
</style>
