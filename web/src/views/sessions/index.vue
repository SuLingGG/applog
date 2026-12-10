<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import { useRoute } from "vue-router";
import QueryForm from "@/components/QueryForm/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import AppPager from "@/components/AppPager/index.vue";
import {
  createExportJob,
  exportCSV,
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
const exporting = ref(false);
const bgExporting = ref(false);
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
  ifname: queryValue("ifname"),
  app_id: queryValue("app_id"),
  proto: queryValue("proto"),
  sport: queryValue("sport"),
  dport: queryValue("dport"),
  flow_id: queryValue("flow_id"),
  close_reason: queryValue("close_reason"),
  app_source: queryValue("app_source"),
  domain_source: queryValue("domain_source"),
  vlan: queryValue("vlan"),
  min_bytes: queryValue("min_bytes")
});

const senders = computed(() =>
  devices.value.map(item => ({
    label: item.sender || "未知 sender",
    value: item.sender
  }))
);

const pageInsights = computed<InsightItem[]>(() => {
  const list = rows.value;
  const bytes = list.reduce((sum, row) => sum + Number(row.bytes_total ?? 0), 0);
  const durations = list
    .map(row => Number(row.dur_ms ?? 0))
    .filter(value => value > 0)
    .sort((a, b) => b - a);
  const avgDuration = durations.length
    ? durations.reduce((sum, value) => sum + value, 0) / durations.length
    : 0;
  const protocols = [
    { label: "TCP", value: list.filter(row => row.proto === 6).length, color: "var(--rp-c1)" },
    { label: "UDP", value: list.filter(row => row.proto === 17).length, color: "var(--rp-c2)" },
    { label: "ICMP", value: list.filter(row => row.proto === 1).length, color: "var(--rp-c4)" },
    {
      label: "其他",
      value: list.filter(row => ![1, 6, 17].includes(Number(row.proto))).length,
      color: "var(--rp-c3)"
    }
  ].filter(item => item.value > 0);
  const appTotals = new Map<string, number>();
  list.forEach(row => {
    const key = appLabel(row);
    appTotals.set(key, (appTotals.get(key) ?? 0) + Number(row.bytes_total ?? 0));
  });
  const topApp = [...appTotals.entries()].sort((a, b) => b[1] - a[1])[0];
  return [
    {
      label: "当前页流量",
      value: formatBytes(bytes),
      hint: `${formatNumber(list.length)} 条会话`,
      color: "var(--rp-c1)"
    },
    {
      label: "平均会话时长",
      value: formatDuration(avgDuration),
      hint: durations.length ? `最长 ${formatDuration(durations[0])}` : "暂无有效时长",
      color: "var(--rp-c4)",
    },
    {
      label: "协议构成",
      value: protocols[0] ? `${protocols[0].label} 为主` : "暂无协议",
      hint: protocols.map(item => `${item.label} ${item.value}`).join(" · "),
      color: "var(--rp-c2)",
    },
    {
      label: "Top 应用",
      value: topApp ? topApp[0] : "暂无数据",
      hint: topApp ? `${formatBytes(topApp[1])} · 占当前页 ${bytes ? ((topApp[1] / bytes) * 100).toFixed(0) : 0}%` : "当前页",
      color: "var(--rp-c3)",
    }
  ];
});

function closeReasonLabel(value?: string): string {
  return value === "fin" ? "FIN" : value === "rst" ? "RST" : value === "idle" ? "idle" : "—";
}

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
    ifname: filters.ifname,
    app_id: filters.app_id,
    proto: filters.proto,
    sport: filters.sport,
    dport: filters.dport,
    flow_id: filters.flow_id,
    close_reason: filters.close_reason,
    app_source: filters.app_source,
    domain_source: filters.domain_source,
    vlan: filters.vlan,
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

async function exportRows() {
  exporting.value = true;
  try {
    const { limit: _limit, cursor: _cursor, ...params } = buildParams();
    await exportCSV("/api/v1/export/sessions", params);
  } finally {
    exporting.value = false;
  }
}

async function exportBackground() {
  bgExporting.value = true;
  try {
    const { limit: _limit, cursor: _cursor, ...params } = buildParams();
    await createExportJob("sessions", params);
    ElMessage.success("后台导出任务已创建，可在「导出任务」查看");
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : "创建任务失败");
  } finally {
    bgExporting.value = false;
  }
}

function handleReset(payload: { from: string; to: string }) {
  range.value = { ...payload };
  filters.sender = "";
  filters.dev = "";
  filters.peer = "";
  filters.domain = "";
  filters.ifname = "";
  filters.app_id = "";
  filters.proto = "";
  filters.sport = "";
  filters.dport = "";
  filters.flow_id = "";
  filters.close_reason = "";
  filters.app_source = "";
  filters.domain_source = "";
  filters.vlan = "";
  filters.min_bytes = "";
  resetAndLoad();
}

function handlePageSizeChange(size: number) {
  pageSize.value = size;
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
          placeholder="全部采集端"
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
        <el-input v-model="filters.dev" class="field-md" clearable placeholder="如 192.168.1.10" />
      </el-form-item>
      <el-form-item label="对端 IP">
        <el-input
          v-model="filters.peer"
          class="field-md"
          clearable
          placeholder="如 1.1.1.1"
        />
      </el-form-item>
      <el-form-item label="域名">
        <el-input
          v-model="filters.domain"
          class="field-md"
          clearable
          placeholder="包含匹配"
        />
      </el-form-item>
      <el-form-item label="接口">
        <el-input
          v-model="filters.ifname"
          class="field-sm"
          clearable
          placeholder="如 eth0"
        />
      </el-form-item>
      <el-form-item label="App ID">
        <el-input
          v-model="filters.app_id"
          class="field-sm"
          clearable
          placeholder="如 342"
        />
      </el-form-item>
      <el-form-item label="协议">
        <el-select
          v-model="filters.proto"
          class="field-sm"
          clearable
          placeholder="全部协议"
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
          placeholder="如 50000"
        />
      </el-form-item>
      <el-form-item label="目的端口">
        <el-input
          v-model="filters.dport"
          class="field-sm"
          clearable
          placeholder="如 443"
        />
      </el-form-item>
      <el-form-item label="Flow ID">
        <el-input v-model="filters.flow_id" class="field-md" clearable placeholder="来自策略事件" />
      </el-form-item>
      <el-form-item label="结束原因">
        <el-select v-model="filters.close_reason" class="field-sm" clearable placeholder="全部">
          <el-option label="FIN" value="fin" />
          <el-option label="RST" value="rst" />
          <el-option label="idle" value="idle" />
        </el-select>
      </el-form-item>
      <el-form-item label="VLAN">
        <el-input v-model="filters.vlan" class="field-sm" clearable placeholder="如 100" />
      </el-form-item>
      <el-form-item label="最小字节">
        <el-input
          v-model="filters.min_bytes"
          class="field-md"
          clearable
          placeholder="0"
        />
      </el-form-item>
      <el-form-item>
        <el-button :loading="exporting" @click="exportRows">导出 CSV</el-button>
      </el-form-item>
    </QueryForm>

    <PageInsight :items="pageInsights" />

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
        empty-text="暂无会话数据"
      >
        <vxe-column field="ts" title="开始时间" width="170" sortable>
          <template #default="{ row }">{{ formatTimestamp(row.ts) }}</template>
        </vxe-column>
        <vxe-column field="dev" title="内网 IP" width="140"  sortable />
        <vxe-column field="peer" title="对端 IP" width="140"  sortable />
        <vxe-column field="app_name_zh" title="应用" min-width="160" sortable>
          <template #default="{ row }">
            <span>{{ appLabel(row) }}</span>
            <span v-if="row.app_id" class="muted">（{{ row.app_id }}）</span>
          </template>
        </vxe-column>
        <vxe-column field="proto" title="协议/端口" width="150" sortable>
          <template #default="{ row }">
            {{ protocolLabel(row.proto) }} · {{ row.sport ?? "-" }}→{{ row.dport ?? "-" }}
          </template>
        </vxe-column>
        <vxe-column field="bytes_total" title="总字节" width="120" align="right" sortable>
          <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
        </vxe-column>
        <vxe-column field="dur_ms" title="用时" width="110" align="right" sortable>
          <template #default="{ row }">{{ formatDuration(row.dur_ms) }}</template>
        </vxe-column>
        <vxe-column field="tcp_state" title="TCP 状态" width="130" sortable>
          <template #default="{ row }">
            {{ row.proto === 6 ? tcpStateLabel(row.tcp_state) : "-" }}
          </template>
        </vxe-column>
        <vxe-column field="close_reason" title="结束原因" width="90">
          <template #default="{ row }">{{ closeReasonLabel(row.close_reason) }}</template>
        </vxe-column>
        <vxe-column field="sender" title="Sender" min-width="150"  sortable />
        <vxe-column title="操作" width="90" fixed="right" align="center">
          <template #default="{ row }">
            <el-button link type="primary" @click.stop="openDetail(row)">
              详情
            </el-button>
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
        @prev="prevPage"
        @next="nextPage"
        @size-change="handlePageSizeChange"
      />
    </el-card>

    <el-dialog
      v-model="drawerVisible"
      title="会话详情"
      width="62vw"
      top="10vh"
      draggable
      append-to-body
      destroy-on-close
      class="detail-dialog"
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
        <el-descriptions-item label="结束原因">{{ closeReasonLabel(activeRow.close_reason) }}</el-descriptions-item>
        <el-descriptions-item label="Flow ID">{{ activeRow.flow_id || "-" }}</el-descriptions-item>
        <el-descriptions-item label="识别来源">
          {{ activeRow.app_source || "—" }} / {{ activeRow.domain_source || "—" }}
        </el-descriptions-item>
        <el-descriptions-item label="SNI / Host">
          {{ activeRow.sni || "—" }} / {{ activeRow.host || "—" }}
        </el-descriptions-item>
        <el-descriptions-item label="TLS / VLAN">
          {{ activeRow.tls_version ?? "—" }} / {{ activeRow.vlan ?? "—" }}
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
        <el-descriptions-item label="地区 / 运营商">
          {{ [activeRow.country, activeRow.province, activeRow.city, activeRow.district].filter(Boolean).join(" / ") || "-" }}
          / {{ activeRow.isp || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="ASN">
          {{ activeRow.asn || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="Sender">
          {{ activeRow.sender || "-" }}
        </el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<style scoped>
.sessions-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - var(--app-header-height, 52px));
  overflow: hidden;
  padding: 16px;
  box-sizing: border-box;
}

.page-head {
  margin-bottom: 14px;
}

.page-title {
  margin: 0;
  font-size: 24px;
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
