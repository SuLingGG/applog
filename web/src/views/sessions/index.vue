<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { useRoute } from "vue-router";
import QueryForm from "@/components/QueryForm/index.vue";
import {
  getDevices,
  getSessions,
  type DeviceRow,
  type SessionRow
} from "@/api/applog";
import {
  formatBytes,
  formatDuration,
  formatNumber,
  formatTimestamp,
  presetRange
} from "@/utils/time";

defineOptions({ name: "Sessions" });

const PAGE_SIZE_DEFAULT = 50;
const route = useRoute();

function queryValue(key: string): string {
  const value = route.query[key];
  if (Array.isArray(value)) return value[0] ?? "";
  return value ?? "";
}

const initialFrom = queryValue("from");
const initialTo = queryValue("to");
const initialRange =
  initialFrom && initialTo ? { from: initialFrom, to: initialTo } : undefined;

const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const rows = ref<SessionRow[]>([]);
const range = ref(initialRange ?? presetRange("24h"));
const page = ref(1);
const pageSize = ref(PAGE_SIZE_DEFAULT);
const cursor = ref("");
const cursorStack = ref<string[]>([""]);
const nextCursor = ref("");
const hasMore = ref(false);
const drawerVisible = ref(false);
const activeRow = ref<SessionRow | null>(null);

const filters = reactive({
  sender: queryValue("sender"),
  dev: queryValue("dev"),
  peer: queryValue("peer"),
  domain: queryValue("domain"),
  app_id: queryValue("app_id"),
  proto: queryValue("proto"),
  sport: queryValue("sport"),
  dport: queryValue("dport"),
  min_bytes: queryValue("min_bytes")
});

const senders = computed(() =>
  devices.value.map(item => ({
    label: item.sender || "未知 sender",
    value: item.sender
  }))
);

// 语义来自 appdpi log-records.md §14.4：struct flow.tcp_setup 的数值。
const tcpStates: Record<number, string> = {
  0: "中流",
  1: "SYN",
  2: "握手完成",
  3: "有数据",
  4: "FIN/RST"
};

function protocolLabel(proto?: number): string {
  if (proto === 6) return "TCP";
  if (proto === 17) return "UDP";
  if (proto === 1) return "ICMP";
  return proto === undefined || proto === null ? "-" : String(proto);
}

function formatMicros(value?: number): string {
  const n = Number(value ?? 0);
  if (!Number.isFinite(n) || n <= 0) return "-";
  return n >= 1000 ? `${(n / 1000).toFixed(2)} ms` : `${n.toFixed(0)} µs`;
}

function appLabel(row?: SessionRow | null): string {
  if (!row) return "-";
  return row.app_name_zh || row.app_name || (row.app_id ? String(row.app_id) : "-");
}

function tcpStateLabel(value?: number): string {
  if (value === undefined || value === null) return "-";
  return `${tcpStates[value] ?? "未知"} (#${value})`;
}

function buildParams() {
  return {
    from: range.value.from,
    to: range.value.to,
    sender: filters.sender,
    dev: filters.dev,
    peer: filters.peer,
    domain: filters.domain,
    app_id: filters.app_id,
    proto: filters.proto,
    sport: filters.sport,
    dport: filters.dport,
    min_bytes: filters.min_bytes,
    limit: pageSize.value,
    cursor: cursor.value
  };
}

async function loadDevices() {
  try {
    const res = await getDevices();
    devices.value = res?.rows ?? [];
  } catch {
    devices.value = [];
  }
}

async function fetchPage() {
  loading.value = true;
  try {
    const res = await getSessions(buildParams());
    rows.value = res?.rows ?? [];
    nextCursor.value = res?.next_cursor ?? "";
    hasMore.value = Boolean(res?.has_more);
  } catch {
    rows.value = [];
    nextCursor.value = "";
    hasMore.value = false;
  } finally {
    loading.value = false;
  }
}

/** 重新从第一页开始（清空游标栈） */
function resetAndLoad() {
  page.value = 1;
  cursor.value = "";
  cursorStack.value = [""];
  nextCursor.value = "";
  hasMore.value = false;
  fetchPage();
}

function nextPage() {
  if (!hasMore.value || !nextCursor.value || loading.value) return;
  cursorStack.value.push(nextCursor.value);
  cursor.value = nextCursor.value;
  page.value += 1;
  fetchPage();
}

function prevPage() {
  if (page.value <= 1 || loading.value) return;
  page.value -= 1;
  cursor.value = cursorStack.value[page.value - 1] ?? "";
  fetchPage();
}

function handleSearch(payload: { from: string; to: string }) {
  range.value = { ...payload };
  resetAndLoad();
}

function handleReset(payload: { from: string; to: string }) {
  range.value = { ...payload };
  filters.sender = "";
  filters.dev = "";
  filters.peer = "";
  filters.domain = "";
  filters.app_id = "";
  filters.proto = "";
  filters.sport = "";
  filters.dport = "";
  filters.min_bytes = "";
  resetAndLoad();
}

function handlePageSizeChange() {
  resetAndLoad();
}

function openDetail(row: SessionRow) {
  activeRow.value = row;
  drawerVisible.value = true;
}

onMounted(async () => {
  await loadDevices();
  await fetchPage();
});
</script>

<template>
  <div class="sessions-page">
    <div class="page-head">
      <h2 class="page-title">会话查询</h2>
      <span class="page-subtitle">游标分页，不会一次拉取全量数据</span>
    </div>

    <QueryForm
      :loading="loading"
      :initial-range="initialRange"
      @search="handleSearch"
      @reset="handleReset"
    >
      <el-form-item label="设备">
        <el-select
          v-model="filters.sender"
          class="field-md"
          clearable
          filterable
          placeholder="全部 sender"
        >
          <el-option
            v-for="item in senders"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="内网 IP">
        <el-input v-model="filters.dev" class="field-md" clearable placeholder="dev" />
      </el-form-item>
      <el-form-item label="对端 IP">
        <el-input
          v-model="filters.peer"
          class="field-md"
          clearable
          placeholder="peer"
        />
      </el-form-item>
      <el-form-item label="域名">
        <el-input
          v-model="filters.domain"
          class="field-md"
          clearable
          placeholder="domain"
        />
      </el-form-item>
      <el-form-item label="App ID">
        <el-input
          v-model="filters.app_id"
          class="field-sm"
          clearable
          placeholder="app_id"
        />
      </el-form-item>
      <el-form-item label="协议">
        <el-select
          v-model="filters.proto"
          class="field-sm"
          clearable
          placeholder="proto"
        >
          <el-option label="TCP" value="6" />
          <el-option label="UDP" value="17" />
          <el-option label="ICMP" value="1" />
        </el-select>
      </el-form-item>
      <el-form-item label="源端口">
        <el-input
          v-model="filters.sport"
          class="field-sm"
          clearable
          placeholder="sport"
        />
      </el-form-item>
      <el-form-item label="目的端口">
        <el-input
          v-model="filters.dport"
          class="field-sm"
          clearable
          placeholder="dport"
        />
      </el-form-item>
      <el-form-item label="最小字节">
        <el-input
          v-model="filters.min_bytes"
          class="field-md"
          clearable
          placeholder="min_bytes"
        />
      </el-form-item>
    </QueryForm>

    <el-card shadow="never" class="table-card">
      <div class="table-fill">
      <vxe-table
        :data="rows"
        :loading="loading"
        border
        show-overflow
        height="100%"
        size="medium"
        :row-config="{ isHover: true, isCurrent: true }"
        empty-text="暂无会话数据"
      >
        <vxe-column field="ts" title="开始时间" width="170">
          <template #default="{ row }">{{ formatTimestamp(row.ts) }}</template>
        </vxe-column>
        <vxe-column field="dev" title="内网 IP" width="140" />
        <vxe-column field="peer" title="对端 IP" width="140" />
        <vxe-column field="app_name_zh" title="应用" min-width="160">
          <template #default="{ row }">
            <span>{{ appLabel(row) }}</span>
            <span v-if="row.app_id" class="muted">（{{ row.app_id }}）</span>
          </template>
        </vxe-column>
        <vxe-column field="domain" title="域名" min-width="170" />
        <vxe-column field="proto" title="协议/端口" width="150">
          <template #default="{ row }">
            {{ protocolLabel(row.proto) }} · {{ row.sport ?? "-" }}→{{ row.dport ?? "-" }}
          </template>
        </vxe-column>
        <vxe-column field="bytes_total" title="总字节" width="120" align="right">
          <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
        </vxe-column>
        <vxe-column field="dur_ms" title="用时" width="110" align="right">
          <template #default="{ row }">{{ formatDuration(row.dur_ms) }}</template>
        </vxe-column>
        <vxe-column field="tcp_state" title="TCP 状态" width="130">
          <template #default="{ row }">
            {{ row.proto === 6 ? tcpStateLabel(row.tcp_state) : "-" }}
          </template>
        </vxe-column>
        <vxe-column field="sender" title="Sender" min-width="150" />
        <vxe-column title="操作" width="90" fixed="right" align="center">
          <template #default="{ row }">
            <el-button link type="primary" @click.stop="openDetail(row)">
              详情
            </el-button>
          </template>
        </vxe-column>
      </vxe-table>
      </div>

      <div class="cursor-pager">
        <span class="pager-info">
          第 {{ page }} 页 · 本页 {{ rows.length }} 条
          <span v-if="hasMore"> · 还有更多</span>
          <span v-else> · 已到末尾</span>
        </span>
        <div class="pager-actions">
          <el-select
            v-model="pageSize"
            class="page-size"
            @change="handlePageSizeChange"
          >
            <el-option :value="50" label="50 条/页" />
            <el-option :value="100" label="100 条/页" />
            <el-option :value="200" label="200 条/页" />
          </el-select>
          <el-button :disabled="page <= 1 || loading" @click="prevPage">
            上一页
          </el-button>
          <el-button :disabled="!hasMore || loading" @click="nextPage">
            下一页
          </el-button>
        </div>
      </div>
    </el-card>

    <el-drawer
      v-model="drawerVisible"
      title="会话详情"
      size="520px"
      destroy-on-close
    >
      <el-descriptions v-if="activeRow" :column="1" border size="small">
        <el-descriptions-item label="会话 ID">
          {{ activeRow.id }}
        </el-descriptions-item>
        <el-descriptions-item label="开始 / 结束时间">
          {{ formatTimestamp(activeRow.ts) }} ~
          {{ formatTimestamp(activeRow.end_ts) }}
        </el-descriptions-item>
        <el-descriptions-item label="用时">
          {{ formatDuration(activeRow.dur_ms) }}（首见
          {{ formatNumber(activeRow.first_seen_ms) }} ms / 末见
          {{ formatNumber(activeRow.last_seen_ms) }} ms）
        </el-descriptions-item>
        <el-descriptions-item label="设备 / 对端">
          {{ activeRow.dev || "-" }} → {{ activeRow.peer || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="应用 / 域名">
          {{ appLabel(activeRow) }} / {{ activeRow.domain || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="协议 / 端口">
          {{ protocolLabel(activeRow.proto) }} · {{ activeRow.sport ?? "-" }}→{{
            activeRow.dport ?? "-"
          }}
          <span class="muted">（IP v{{ activeRow.ipver ?? "-" }}）</span>
        </el-descriptions-item>
        <el-descriptions-item label="方向字节">
          上行 {{ formatBytes(activeRow.bytes_c2s) }}（{{
            formatNumber(activeRow.pkts_c2s)
          }}
          包） / 下行 {{ formatBytes(activeRow.bytes_s2c) }}（{{
            formatNumber(activeRow.pkts_s2c)
          }}
          包）
        </el-descriptions-item>
        <el-descriptions-item label="总字节">
          {{ formatBytes(activeRow.bytes_total) }}
        </el-descriptions-item>
        <el-descriptions-item label="TCP 状态">
          {{ activeRow.proto === 6 ? tcpStateLabel(activeRow.tcp_state) : "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="RTT / 客户端时延 / MSS">
          {{ formatMicros(activeRow.rtt_us) }} / {{ formatMicros(activeRow.clnt_us) }} /
          {{ activeRow.mss ? `${activeRow.mss} B` : "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="重传（上行 / 下行）">
          {{ formatNumber(activeRow.retrans_c2s) }} / {{ formatNumber(activeRow.retrans_s2c) }}
        </el-descriptions-item>
        <el-descriptions-item label="接口 / MAC">
          {{ activeRow.ifname || "-" }} / {{ activeRow.mac || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="Sender">
          {{ activeRow.sender || "-" }}
        </el-descriptions-item>
      </el-descriptions>
    </el-drawer>
  </div>
</template>

<style scoped>
.sessions-page {
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - var(--app-header-height, 81px));
  padding: 8px 16px 0;
  box-sizing: border-box;
}

.page-head {
  margin-bottom: 14px;
}

.page-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}

.page-subtitle {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.field-md {
  width: 190px;
}

.field-sm {
  width: 120px;
}

.table-card {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  border-radius: 8px 8px 0 0;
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
  padding-top: 12px;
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

.page-size {
  width: 130px;
}

.muted {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

@media (width <= 768px) {
  .field-md,
  .field-sm {
    width: 100%;
  }
}
</style>
