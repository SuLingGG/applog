<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import AppPager from "@/components/AppPager/index.vue";
import {
  getDevices,
  getTraffic,
  type DeviceRow,
  type TrafficRow
} from "@/api/applog";
import { formatTimestamp, presetRange } from "@/utils/time";
import { useCursorPage } from "@/utils/useCursorPage";

defineOptions({ name: "Traffic" });

const devices = ref<DeviceRow[]>([]);
const range = ref(presetRange("24h"));
const pageSize = ref(50);
const drawerVisible = ref(false);
const activeRow = ref<TrafficRow | null>(null);

const filters = reactive({
  sender: "",
  dev: "",
  dst: "",
  type: "",
  mode: "",
  policy_id: ""
});

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender, value: item.sender }))
);

function protoLabel(proto?: number): string {
  if (proto === 6) return "TCP";
  if (proto === 17) return "UDP";
  if (proto === 1) return "ICMP";
  return proto === undefined || proto === null ? "-" : String(proto);
}

function appLabel(row: TrafficRow): string {
  return row.appcname || row.appname || "-";
}

const { rows, loading, page, hasMore, fetchPage, reset, next, prev, handlePageSize } =
  useCursorPage<TrafficRow>(
    cursor =>
      getTraffic({
        from: range.value.from,
        to: range.value.to,
        sender: filters.sender,
        dev: filters.dev,
        dst: filters.dst,
        type: filters.type,
        mode: filters.mode,
        policy_id: filters.policy_id,
        limit: pageSize.value,
        cursor
      }),
    pageSize
  );

function onPageSize(size: number) {
  pageSize.value = size;
  handlePageSize();
}

async function loadDevices() {
  try {
    const res = await getDevices();
    devices.value = res?.rows ?? [];
  } catch {
    devices.value = [];
  }
}

function handleSearch(payload: { from: string; to: string }) {
  range.value = { ...payload };
  reset();
}

function handleReset(payload: { from: string; to: string }) {
  range.value = { ...payload };
  filters.sender = "";
  filters.dev = "";
  filters.dst = "";
  filters.type = "";
  filters.mode = "";
  filters.policy_id = "";
  reset();
}

function openDetail(row: TrafficRow) {
  activeRow.value = row;
  drawerVisible.value = true;
}

onMounted(async () => {
  await loadDevices();
  await fetchPage();
});
</script>

<template>
  <div class="traffic-page">
<QueryForm :loading="loading" @search="handleSearch" @reset="handleReset">
        <el-form-item label="设备">
          <el-select v-model="filters.sender" clearable placeholder="全部 sender" style="width: 200px">
            <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="内网 IP">
          <el-input v-model="filters.dev" clearable placeholder="dev" style="width: 150px" />
        </el-form-item>
        <el-form-item label="目的">
          <el-input v-model="filters.dst" clearable placeholder="目的 IP" style="width: 160px" />
        </el-form-item>
        <el-form-item label="事件类型">
          <el-input v-model="filters.type" clearable placeholder="如 pktdrop" style="width: 150px" />
        </el-form-item>
        <el-form-item label="模式">
          <el-input v-model="filters.mode" clearable placeholder="dryrun / enforce" style="width: 160px" />
        </el-form-item>
        <el-form-item label="策略 ID">
          <el-input v-model="filters.policy_id" clearable placeholder="policy_id" style="width: 120px" />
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
          :sort-config="{ trigger: 'cell' }"
          empty-text="暂无策略事件（策略/阻断日志未产生或未开启）"
        >
          <vxe-column field="ts" title="时间" width="170" sortable>
            <template #default="{ row }">{{ formatTimestamp(row.ts) }}</template>
          </vxe-column>
          <vxe-column field="dev" title="内网 IP" width="140"  sortable />
          <vxe-column field="dst" title="目的" min-width="150"  sortable />
          <vxe-column title="协议/端口" width="150">
            <template #default="{ row }">
              {{ protoLabel(row.proto) }} · {{ row.sport ?? "-" }}→{{ row.dport ?? "-" }}
            </template>
          </vxe-column>
          <vxe-column field="app" title="应用" min-width="160" sortable>
            <template #default="{ row }">{{ appLabel(row) }}</template>
          </vxe-column>
          <vxe-column field="type" title="事件类型" width="120"  sortable />
          <vxe-column field="policy_id" title="策略 ID" width="100"  sortable />
          <vxe-column field="mode" title="模式" width="100"  sortable />
          <vxe-column field="desc" title="说明" min-width="220"  sortable />
          <vxe-column field="sender" title="Sender" width="140"  sortable />
          <vxe-column title="操作" width="80" fixed="right" align="center">
            <template #default="{ row }">
              <el-button link type="primary" @click.stop="openDetail(row)">详情</el-button>
            </template>
          </vxe-column>
        </vxe-table>
      </div>

      <AppPager
        mode="cursor"
        :page="page"
        :page-size="pageSize"
        :count="rows.length"
        :has-more="hasMore"
        :page-sizes="[50, 100, 200]"
        @prev="prev"
        @next="next"
        @size-change="onPageSize"
      />
    </el-card>

    <el-dialog v-model="drawerVisible" title="策略事件详情" width="62vw" draggable append-to-body class="detail-dialog">
      <el-descriptions v-if="activeRow" :column="1" border>
        <el-descriptions-item label="时间">{{ formatTimestamp(activeRow.ts) }}</el-descriptions-item>
        <el-descriptions-item label="原始时间">{{ activeRow.time || "-" }}</el-descriptions-item>
        <el-descriptions-item label="内网 IP">{{ activeRow.dev || "-" }}</el-descriptions-item>
        <el-descriptions-item label="目的">{{ activeRow.dst || "-" }}</el-descriptions-item>
        <el-descriptions-item label="协议/端口">
          {{ protoLabel(activeRow.proto) }} · {{ activeRow.sport ?? "-" }}→{{ activeRow.dport ?? "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="应用">{{ appLabel(activeRow) }}</el-descriptions-item>
        <el-descriptions-item label="事件类型">{{ activeRow.type || "-" }}</el-descriptions-item>
        <el-descriptions-item label="策略 ID">{{ activeRow.policy_id ?? "-" }}</el-descriptions-item>
        <el-descriptions-item label="模式">{{ activeRow.mode || "-" }}</el-descriptions-item>
        <el-descriptions-item label="说明">{{ activeRow.desc || "-" }}</el-descriptions-item>
        <el-descriptions-item label="Sender">{{ activeRow.sender || "-" }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<style scoped>
.traffic-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - var(--app-header-height, 56px));
  overflow: hidden;
  padding: 16px;
  box-sizing: border-box;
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

.table-card {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  border-radius: var(--rp-radius-card);
}

.table-card :deep(.el-card__body) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  padding-bottom: 0;
}

.table-fill {
  flex: 1;
  min-height: 0;
}

.cursor-pager {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
  justify-content: space-between;
  padding: 12px 0;
}

.pager-info {
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.pager-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}
</style>
