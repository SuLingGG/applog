<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import QueryForm from "@/components/QueryForm/index.vue";
import AppPager from "@/components/AppPager/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import {
  getDevices,
  getTraffic,
  type DeviceRow,
  type TrafficRow
} from "@/api/applog";
import {
  formatBytes,
  formatDuration,
  formatNumber,
  formatTimestamp,
  presetRange
} from "@/utils/time";
import { useCursorPage } from "@/utils/useCursorPage";

defineOptions({ name: "Traffic" });

const router = useRouter();
const devices = ref<DeviceRow[]>([]);
const range = ref(presetRange("24h"));
const pageSize = ref(50);
const drawerVisible = ref(false);
const activeRow = ref<TrafficRow | null>(null);

const filters = reactive({
  sender: "",
  dev: "",
  dst: "",
  flow_id: "",
  type: "",
  action: "",
  phase: "",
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

function actionLabel(row: TrafficRow): string {
  return row.action || (row.type === "permit" ? "allow" : row.type === "ratelimit" ? "shape" : "deny");
}

function actionTone(action: string): "success" | "danger" | "warning" | "info" {
  if (action === "allow") return "success";
  if (action === "deny") return "danger";
  if (action === "shape") return "warning";
  return "info";
}

const pageInsights = computed<InsightItem[]>(() => {
  const list = rows.value;
  const bytes = list.reduce(
    (sum, row) => sum + Number(row.bytes_c2s ?? 0) + Number(row.bytes_s2c ?? 0),
    0
  );
  const devices = new Set(list.map(row => row.dev).filter(Boolean)).size;
  const policies = new Set(list.map(row => row.policy_id).filter(Boolean)).size;
  const counts = new Map<string, number>();
  list.forEach(row => {
    const action = actionLabel(row);
    counts.set(action, (counts.get(action) ?? 0) + 1);
  });
  const actionColors: Record<string, string> = {
    allow: "var(--rp-c2)",
    deny: "var(--rp-c5)",
    shape: "var(--rp-c4)",
    其他: "var(--rp-c1)"
  };
  const segments = [...counts.entries()]
    .sort((a, b) => b[1] - a[1])
    .map(([label, value]) => ({
      label,
      value,
      color: actionColors[label] ?? "var(--rp-c3)"
    }));
  const deny = counts.get("deny") ?? 0;
  return [
    {
      label: "当前页策略事件",
      value: formatNumber(list.length),
      hint: `${formatNumber(devices)} 台设备 · ${formatNumber(policies)} 条策略`,
      color: "var(--rp-c1)",
    },
    {
      label: "当前页策略流量",
      value: formatBytes(bytes),
      hint: `平均 ${formatBytes(list.length ? bytes / list.length : 0)}/事件`,
      color: "var(--rp-c3)"
    },
    {
      label: "动作构成",
      value: segments[0] ? `${segments[0].label} 为主` : "暂无事件",
      hint: segments.map(item => `${item.label} ${item.value}`).join(" · ") || "当前窗口无策略事件",
      color: "var(--rp-c2)",
      segments
    },
    {
      label: "阻断占比",
      value: list.length ? `${((deny / list.length) * 100).toFixed(1)}%` : "0.0%",
      hint: deny ? `${formatNumber(deny)} 条 deny` : "当前页无阻断",
      color: deny ? "var(--rp-love)" : "var(--rp-foam)",
    }
  ];
});

const { rows, loading, page, hasMore, fetchPage, reset, next, prev, handlePageSize } =
  useCursorPage<TrafficRow>(
    cursor =>
      getTraffic({
        from: range.value.from,
        to: range.value.to,
        sender: filters.sender,
        dev: filters.dev,
        dst: filters.dst,
        flow_id: filters.flow_id,
        type: filters.type,
        action: filters.action,
        phase: filters.phase,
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
  filters.flow_id = "";
  filters.type = "";
  filters.action = "";
  filters.phase = "";
  filters.mode = "";
  filters.policy_id = "";
  reset();
}

function viewFlow(row: TrafficRow) {
  if (!row.flow_id) return;
  void router.push({ path: "/sessions", query: { flow_id: row.flow_id } });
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
          <el-select v-model="filters.sender" clearable placeholder="全部采集端" style="width: 200px">
            <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="内网 IP">
          <el-input v-model="filters.dev" clearable placeholder="如 192.168.1.10" style="width: 150px" />
        </el-form-item>
        <el-form-item label="目的">
          <el-input v-model="filters.dst" clearable placeholder="目的 IP" style="width: 160px" />
        </el-form-item>
        <el-form-item label="Flow ID">
          <el-input v-model="filters.flow_id" clearable placeholder="16 位 hex" style="width: 130px" />
        </el-form-item>
        <el-form-item label="事件类型">
          <el-input v-model="filters.type" clearable placeholder="如 pktdrop" style="width: 120px" />
        </el-form-item>
        <el-form-item label="动作">
          <el-select v-model="filters.action" clearable placeholder="动作" style="width: 100px">
            <el-option label="allow" value="allow" />
            <el-option label="deny" value="deny" />
            <el-option label="shape" value="shape" />
          </el-select>
        </el-form-item>
        <el-form-item label="阶段">
          <el-select v-model="filters.phase" clearable placeholder="阶段" style="width: 80px">
            <el-option label="hit" value="hit" />
            <el-option label="end" value="end" />
          </el-select>
        </el-form-item>
        <el-form-item label="模式">
          <el-input v-model="filters.mode" clearable placeholder="模式" style="width: 120px" />
        </el-form-item>
        <el-form-item label="策略 ID">
          <el-input v-model="filters.policy_id" clearable placeholder="如 1001" style="width: 100px" />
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
          empty-text="暂无策略事件（策略/阻断日志未产生或未开启）"
        >
          <vxe-column field="ts" title="时间" width="150" sortable>
            <template #default="{ row }">{{ formatTimestamp(row.ts) }}</template>
          </vxe-column>
          <vxe-column title="动作" width="100" sortable>
            <template #default="{ row }">
              <el-tag size="small" :type="actionTone(actionLabel(row))" effect="plain">
                {{ actionLabel(row) }}
              </el-tag>
              <span class="muted-cell">{{ row.phase || "-" }}</span>
            </template>
          </vxe-column>
          <vxe-column field="dev" title="内网 IP" width="150" :show-overflow="false" />
          <vxe-column field="dst" title="目的" width="135" />
          <vxe-column title="应用 / 域名" min-width="200">
            <template #default="{ row }">
              <div class="cell-main">{{ appLabel(row) }}</div>
              <div class="cell-sub">{{ row.domain || "-" }}</div>
            </template>
          </vxe-column>
          <vxe-column title="策略 / 规则" min-width="220">
            <template #default="{ row }">
              <div class="cell-main">{{ row.policy_id ?? "-" }} · {{ row.rule_desc || row.desc || "-" }}</div>
              <div class="cell-sub">{{ row.sched || row.mode || "-" }} · {{ row.type || "-" }}</div>
            </template>
          </vxe-column>
          <vxe-column title="流量" width="90" align="right">
            <template #default="{ row }">
              {{ formatBytes(Number(row.bytes_c2s ?? 0) + Number(row.bytes_s2c ?? 0)) }}
            </template>
          </vxe-column>
          <vxe-column title="地区" min-width="160">
            <template #default="{ row }">
              {{ [row.country, row.province, row.city, row.district].filter(Boolean).join(" / ") || "-" }}
            </template>
          </vxe-column>
          <vxe-column title="操作" width="110" fixed="right" align="center">
            <template #default="{ row }">
              <el-button link type="primary" @click.stop="openDetail(row)">详情</el-button>
              <el-button v-if="row.flow_id" link type="primary" @click.stop="viewFlow(row)">会话</el-button>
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

    <el-dialog v-model="drawerVisible" title="策略事件详情" width="62vw" top="10vh" draggable append-to-body class="detail-dialog traffic-detail-dialog">
      <el-descriptions v-if="activeRow" :column="2" border size="small">
        <el-descriptions-item label="时间">{{ formatTimestamp(activeRow.ts) }}</el-descriptions-item>
        <el-descriptions-item label="原始时间">{{ activeRow.time || "-" }}</el-descriptions-item>
        <el-descriptions-item label="阶段 / 动作">
          {{ activeRow.phase || "-" }} / {{ actionLabel(activeRow) }}
        </el-descriptions-item>
        <el-descriptions-item label="事件类型">{{ activeRow.type || "-" }}</el-descriptions-item>
        <el-descriptions-item label="命中时间">{{ activeRow.hit_ts ? formatTimestamp(activeRow.hit_ts) : "-" }}</el-descriptions-item>
        <el-descriptions-item label="Flow ID">{{ activeRow.flow_id || "-" }}</el-descriptions-item>
        <el-descriptions-item label="内网 IP">{{ activeRow.dev || "-" }}</el-descriptions-item>
        <el-descriptions-item label="目的 / 地址族">{{ activeRow.dst || "-" }} / IPv{{ activeRow.ipver || "-" }}</el-descriptions-item>
        <el-descriptions-item label="协议 / 端口">
          {{ protoLabel(activeRow.proto) }} · {{ activeRow.sport ?? "-" }}→{{ activeRow.dport ?? "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="接口">{{ activeRow.ifname || "-" }}</el-descriptions-item>
        <el-descriptions-item label="策略 / 模式">
          {{ activeRow.policy_id ?? "-" }} / {{ activeRow.mode || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="规则 / 时段">{{ activeRow.rule_desc || "-" }} / {{ activeRow.sched || "-" }}</el-descriptions-item>
        <el-descriptions-item label="说明">{{ activeRow.desc || "-" }}</el-descriptions-item>
        <el-descriptions-item label="应用 / 分类">{{ appLabel(activeRow) }} / {{ activeRow.app_category || "-" }}</el-descriptions-item>
        <el-descriptions-item label="应用 ID / Flags">{{ activeRow.app_id ?? "-" }} / {{ activeRow.app_flags ?? "-" }}</el-descriptions-item>
        <el-descriptions-item label="应用来源">{{ activeRow.app_source || "-" }}</el-descriptions-item>
        <el-descriptions-item label="域名 / 来源">{{ activeRow.domain || "-" }} / {{ activeRow.domain_source || "-" }}</el-descriptions-item>
        <el-descriptions-item label="源 MAC / 主机">{{ activeRow.src_mac || "-" }} / {{ activeRow.src_host || "-" }}</el-descriptions-item>
        <el-descriptions-item label="上下行流量">
          {{ formatBytes(activeRow.bytes_c2s) }} / {{ formatBytes(activeRow.bytes_s2c) }}
        </el-descriptions-item>
        <el-descriptions-item label="上下行包数">
          {{ formatNumber(activeRow.pkts_c2s) }} / {{ formatNumber(activeRow.pkts_s2c) }}
        </el-descriptions-item>
        <el-descriptions-item label="持续 / 首末 (ms)">{{ formatDuration(activeRow.duration_ms ?? 0) }} / {{ activeRow.first_seen_ms ?? "-" }} → {{ activeRow.last_seen_ms ?? "-" }}</el-descriptions-item>
        <el-descriptions-item label="RTT / 客户端 / MSS (μs)">{{ activeRow.rtt_us ?? "-" }} / {{ activeRow.clnt_us ?? "-" }} / {{ activeRow.mss ?? "-" }}</el-descriptions-item>
        <el-descriptions-item label="重传 上行 / 下行">{{ activeRow.retrans_c2s ?? "-" }} / {{ activeRow.retrans_s2c ?? "-" }}</el-descriptions-item>
        <el-descriptions-item label="TCP 状态 / JA3">{{ activeRow.tcp_state ?? "-" }} / {{ activeRow.ja3_known ?? "-" }}</el-descriptions-item>
        <el-descriptions-item label="国家 / 省 / 市 / 区县">
          {{ [activeRow.country, activeRow.province, activeRow.city, activeRow.district].filter(Boolean).join(" / ") || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="运营商 / ASN">{{ activeRow.isp || "-" }} / {{ activeRow.asn ?? "-" }}</el-descriptions-item>
        <el-descriptions-item label="地理库 / ISO">{{ activeRow.geo_source || "-" }} / {{ activeRow.geo_iso || "-" }}</el-descriptions-item>
        <el-descriptions-item label="通道 / TTL">{{ activeRow.pipe_name || activeRow.pipe || "-" }} / {{ activeRow.ttl_s ?? "-" }}</el-descriptions-item>
        <el-descriptions-item label="优先级 / TOS">{{ activeRow.pri ?? "-" }} / {{ activeRow.tos ?? "-" }}</el-descriptions-item>
        <el-descriptions-item label="Schema / 规则库">{{ activeRow.schema ?? "-" }} / {{ activeRow.rulepack || "-" }}</el-descriptions-item>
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

.traffic-detail-dialog {
  height: 72vh;
}

.traffic-detail-dialog :deep(.el-dialog__body) {
  max-height: calc(72vh - 74px);
  overflow: auto;
}

.cell-main {
  overflow: hidden;
  font-size: 12px;
  color: var(--rp-text);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cell-sub,
.muted-cell {
  overflow: hidden;
  margin-left: 6px;
  font-size: 10px;
  color: var(--rp-subtle);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cell-sub {
  margin-top: 2px;
  margin-left: 0;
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
