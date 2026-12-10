<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useRoute, useRouter } from "vue-router";
import TimeRange from "@/components/TimeRange/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import AppPager from "@/components/AppPager/index.vue";
import {
  createExportJob,
  createSavedView,
  exportCSV,
  getDevices,
  getPeerStructure,
  getTop,
  type DeviceRow,
  type PeerStructureResult,
  type PeerStructureRow,
  type TopDim,
  type TopMetric,
  type TopRow,
  type TopSortField
} from "@/api/applog";
import {
  formatBytes,
  formatNumber,
  formatRate,
  presetRange,
  resolveTimeRange,
  type TimePreset
} from "@/utils/time";

defineOptions({ name: "TopRank" });

const router = useRouter();
const route = useRoute();
const queryText = (key: string): string => {
  const value = route.query[key];
  return typeof value === "string" ? value : "";
};
const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const rows = ref<TopRow[]>([]);
const peerSummary = ref<PeerStructureResult | null>(null);
const pageInsights = computed<InsightItem[]>(() => {
  const list = rows.value;
  const pageTotal = list.reduce((sum, row) => sum + Number(row.bytes_total ?? 0), 0);
  const first = list[0];
  const firstShare = pageTotal ? (Number(first?.bytes_total ?? 0) / pageTotal) * 100 : 0;
  if (filters.dim === "peer" && peerSummary.value) {
    const p = peerSummary.value;
    return [
      {
        label: "对端数",
        value: formatNumber(p.peers),
        hint: `${formatNumber(p.total_flows)} 条流 · 窗口聚合`,
        color: "var(--rp-c1)"
      },
      {
        label: "Top1 集中度",
        value: `${p.top1_share.toFixed(1)}%`,
        hint: `Top5 ${p.top5_share.toFixed(1)}% · Top10 ${p.top10_share.toFixed(1)}%`,
        color: "var(--rp-c4)"
      },
      {
        label: "总流量",
        value: formatBytes(p.total_bytes),
        hint: "窗口内对端聚合",
        color: "var(--rp-c2)"
      },
      {
        label: "下行占比",
        value: `${p.in_pct.toFixed(1)}%`,
        hint: `上行 ${(100 - p.in_pct).toFixed(1)}%`,
        color: "var(--rp-foam)"
      }
    ];
  }
  return [
    {
      label: "当前页总流量",
      value: formatBytes(pageTotal),
      hint: "当前页聚合",
      color: "var(--rp-c1)"
    },
    {
      label: "首位集中度",
      value: `${firstShare.toFixed(1)}%`,
      hint: first ? first.label || first.key : "暂无数据",
      color: "var(--rp-c4)",
    },
    {
      label: "当前页条目",
      value: formatNumber(list.length),
      hint: `共 ${formatNumber(total.value)} 条`,
      color: "var(--rp-c2)",
    },
    {
      label: "平均每条",
      value: formatBytes(list.length ? pageTotal / list.length : 0),
      hint: `当前页 ${formatNumber(list.length)} 条`,
      color: "var(--rp-c3)"
    }
  ];
});
const total = ref(0);
const page = ref(1);
const pageSize = ref(20);
const preset = ref<TimePreset>("24h");
const range = ref(
  queryText("from") && queryText("to")
    ? { from: queryText("from"), to: queryText("to") }
    : presetRange("24h")
);

const filters = reactive({
  dim: (queryText("dim") || "app") as TopDim,
  metric: (queryText("metric") || "bytes") as TopMetric,
  sender: queryText("sender"),
  search: queryText("search")
});
const sortField = ref<TopSortField | "">("");
const sortOrder = ref<"asc" | "desc">("desc");
const exporting = ref(false);
const bgExporting = ref(false);

const dimOptions: Array<{ label: string; value: TopDim }> = [
  { label: "应用", value: "app" },
  { label: "域名", value: "domain" },
  { label: "对端", value: "peer" },
  { label: "设备", value: "dev" },
  { label: "端口", value: "port" },
  { label: "接口", value: "ifname" },
  { label: "VLAN", value: "vlan" }
];

const metricOptions: Array<{ label: string; value: TopMetric }> = [
  { label: "总流量", value: "bytes" },
  { label: "下行流量", value: "bytes_in" },
  { label: "上行流量", value: "bytes_out" },
  { label: "包数", value: "pkts" },
  { label: "流数", value: "flows" }
];

const senders = computed(() =>
  devices.value.map(item => ({
    label: item.sender || "未知 sender",
    value: item.sender
  }))
);

const dimTitle = computed(
  () => dimOptions.find(item => item.value === filters.dim)?.label ?? "维度"
);

// flow 全量榜单没有 snapshot 的 conns/rate 指标，指标菜单只保留可验证的流量/包/流。
const availableMetrics = computed(() => metricOptions);

const metricTitle = computed(
  () => metricOptions.find(item => item.value === filters.metric)?.label ?? "指标"
);

const totalLabel = computed(() => `共 ${formatNumber(total.value)} 条`);

async function loadDevices() {
  try {
    const res = await getDevices();
    devices.value = res?.rows ?? [];
  } catch {
    devices.value = [];
  }
}

async function loadTop() {
  range.value = resolveTimeRange(preset.value, range.value);
  loading.value = true;
  try {
    const peerRequest =
      filters.dim === "peer"
        ? getPeerStructure({
            from: range.value.from,
            to: range.value.to,
            sender: filters.sender,
            limit: 500
          })
        : Promise.resolve(null);
    const [res, peer] = await Promise.all([
      getTop({
        dim: filters.dim,
        metric: filters.metric,
        from: range.value.from,
        to: range.value.to,
        sender: filters.sender,
        search: filters.search,
        page: page.value,
        limit: pageSize.value,
        sort: sortField.value || undefined,
        order: sortField.value ? sortOrder.value : undefined
      }),
      peerRequest
    ]);
    peerSummary.value = peer;
    const peerMap = new Map<string, PeerStructureRow>(
      (peer?.rows ?? []).map((row): [string, PeerStructureRow] => [row.peer, row])
    );
    rows.value = (res?.rows ?? []).map(row => {
      const meta = filters.dim === "peer" ? peerMap.get(row.key) : undefined;
      if (!meta) return row;
      return {
        ...row,
        country: meta.country,
        province: meta.province,
        city: meta.city,
        isp: meta.isp,
        geo_iso: meta.geo_iso,
        devices: meta.devices,
        share: meta.share,
        in_pct: meta.in_pct
      };
    });
    total.value = Number(res?.total ?? 0);
  } catch {
    rows.value = [];
    peerSummary.value = null;
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

function snapshotAvailable(row: TopRow): boolean {
  return Number(row.samples ?? 0) > 0;
}

function peerGeoLabel(row: TopRow): string {
  const region = [row.country, row.province, row.city].filter(Boolean).join(" / ");
  const isp = row.isp ? ` · ${row.isp}` : "";
  return `${region || row.geo_iso || "—"}${isp}`;
}

function search() {
  page.value = 1;
  loadTop();
}

function handleTimeChange(payload: {
  preset: TimePreset;
  from: string;
  to: string;
}) {
  preset.value = payload.preset;
  range.value = { from: payload.from, to: payload.to };
  search();
}

function handleDimChange() {
  if (!availableMetrics.value.some(item => item.value === filters.metric)) {
    filters.metric = "bytes";
  }
  search();
}

function handleMetricChange() {
  search();
}

function handleSortChange(payload: { field?: string; order?: string | null }) {
  if (!payload?.order || !payload.field) {
    sortField.value = "";
  } else {
    sortField.value = payload.field as TopSortField;
    sortOrder.value = payload.order === "asc" ? "asc" : "desc";
  }
  search();
}

async function exportTopRows() {
  exporting.value = true;
  try {
    await exportCSV("/api/v1/export/top", {
      dim: filters.dim,
      metric: filters.metric,
      from: range.value.from,
      to: range.value.to,
      sender: filters.sender,
      search: filters.search,
      sort: sortField.value,
      order: sortField.value ? sortOrder.value : undefined
    });
  } finally {
    exporting.value = false;
  }
}

async function saveView() {
  try {
    const { value } = await ElMessageBox.prompt("视图名称", "保存当前视图", {
      inputPlaceholder: "如：财务部 Top 应用",
      confirmButtonText: "保存",
      cancelButtonText: "取消"
    });
    await createSavedView(value, "/top", {
      dim: filters.dim,
      metric: filters.metric,
      from: range.value.from,
      to: range.value.to,
      sender: filters.sender,
      search: filters.search
    });
    ElMessage.success("已保存，可在「保存视图」打开");
  } catch {
    /* 取消或失败不打扰 */
  }
}

async function exportBackground() {
  bgExporting.value = true;
  try {
    await createExportJob("top", {
      dim: filters.dim,
      metric: filters.metric,
      from: range.value.from,
      to: range.value.to,
      sender: filters.sender,
      search: filters.search,
      sort: sortField.value,
      order: sortField.value ? sortOrder.value : undefined
    });
    ElMessage.success("后台导出任务已创建，可在「导出任务」查看");
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : "创建任务失败");
  } finally {
    bgExporting.value = false;
  }
}

function handlePageChange(payload: { currentPage: number; pageSize: number }) {
  page.value = payload.currentPage;
  pageSize.value = payload.pageSize;
  loadTop();
}

function goSessions(row: TopRow) {
  const query: Record<string, string> = {
    from: range.value.from,
    to: range.value.to
  };
  if (filters.sender) query.sender = filters.sender;
  switch (filters.dim) {
    case "app":
      query.app_id = String(row.app_id ?? row.key);
      break;
    case "domain":
      query.domain = row.label || row.key;
      break;
    case "peer":
      query.peer = row.label || row.key;
      break;
    case "dev":
      query.dev = row.label || row.key;
      break;
    case "port":
      query.dport = row.label || row.key;
      break;
    case "ifname":
      query.ifname = row.label || row.key;
      break;
    case "vlan":
      query.vlan = row.label || row.key;
      break;
  }
  router.push({ path: "/sessions", query });
}

function handleCellClick(params: { row: TopRow; column: { field?: string } }) {
  if (!params?.row) return;
  goSessions(params.row);
}

onMounted(async () => {
  await loadDevices();
  await loadTop();
});
</script>

<template>
  <div class="top-page">
<div class="filter-bar">
        <TimeRange v-model="preset" @change="handleTimeChange" />
        <el-select
          v-model="filters.dim"
          class="dim-select"
          placeholder="维度"
          @change="handleDimChange"
        >
          <el-option
            v-for="item in dimOptions"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </el-select>
        <el-select
          v-model="filters.metric"
          class="dim-select"
          placeholder="指标"
          @change="handleMetricChange"
        >
          <el-option
            v-for="item in availableMetrics"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </el-select>
        <el-select
          v-model="filters.sender"
          class="sender-select"
          clearable
          filterable
          placeholder="全部设备"
          @change="search"
        >
          <el-option
            v-for="item in senders"
            :key="item.value"
            :label="item.label"
            :value="item.value"
          />
        </el-select>
        <el-input
          v-model="filters.search"
          class="search-input"
          clearable
          placeholder="搜索名称 / IP"
          @keyup.enter="search"
          @clear="search"
        />
        <el-button type="primary" :loading="loading" @click="search">查询</el-button>
        <el-button :loading="exporting" @click="exportTopRows">导出 CSV</el-button>
        <el-button :loading="bgExporting" @click="exportBackground">后台导出</el-button>
        <el-button @click="saveView">保存视图</el-button>
      </div>
    <p class="ranking-hint">
      榜单按所选时间范围内的 flow 事件聚合全部记录：应用要求 app_id≠0，域名/对端/设备去除空值；端口/接口包含未知项。峰值/连接数/采样数来自快照，无快照时显示“—”。
    </p>

    <PageInsight :items="pageInsights" />

    <el-card shadow="never" class="table-card">

      <div class="table-fill">
      <vxe-table
        :key="filters.dim"
        :data="rows"
        :loading="loading"
        show-overflow
        height="100%"
        size="medium"
        :row-config="{ isHover: true, isCurrent: true }"
        :sort-config="{ trigger: 'cell', remote: true }"
        empty-text="暂无数据"
        @sort-change="handleSortChange"
        @cell-click="handleCellClick"
      >
        <vxe-column type="seq" width="60" title="#" />
        <vxe-column field="label" :title="dimTitle" min-width="180">
          <template #default="{ row }">
            <span class="row-label">{{ row.label || row.key || "-" }}</span>
          </template>
        </vxe-column>
        <vxe-column
          v-if="filters.dim === 'app'"
          field="app_id"
          title="App ID"
          width="100"
          align="right"
        />
        <vxe-column
          v-if="filters.dim === 'app'"
          field="app_category"
          title="分类"
          width="130"
        />
        <vxe-column
          v-if="filters.dim === 'peer'"
          title="归属 / 运营商"
          min-width="190"
        >
          <template #default="{ row }">{{ peerGeoLabel(row) }}</template>
        </vxe-column>
        <vxe-column
          v-if="filters.dim === 'peer'"
          field="devices"
          title="设备数"
          width="90"
          align="right"
        />
        <vxe-column field="bytes_in" title="下行" width="120" align="right" sortable>
          <template #default="{ row }">{{ formatBytes(row.bytes_in) }}</template>
        </vxe-column>
        <vxe-column field="bytes_out" title="上行" width="120" align="right" sortable>
          <template #default="{ row }">{{ formatBytes(row.bytes_out) }}</template>
        </vxe-column>
        <vxe-column field="bytes_total" title="总流量" width="130" align="right" sortable>
          <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
        </vxe-column>
        <vxe-column
          v-if="filters.dim === 'peer'"
          field="share"
          title="窗口占比"
          width="105"
          align="right"
        >
          <template #default="{ row }">{{ row.share != null ? `${row.share.toFixed(2)}%` : "—" }}</template>
        </vxe-column>
        <vxe-column
          v-if="filters.dim === 'peer'"
          field="in_pct"
          title="下行占比"
          width="105"
          align="right"
        >
          <template #default="{ row }">{{ row.in_pct != null ? `${row.in_pct.toFixed(1)}%` : "—" }}</template>
        </vxe-column>
        <vxe-column field="pkts" title="包数" width="100" align="right" sortable>
          <template #default="{ row }">{{ formatNumber(row.pkts) }}</template>
        </vxe-column>
        <vxe-column field="flows" title="流数" width="100" align="right" sortable>
          <template #default="{ row }">{{ formatNumber(row.flows) }}</template>
        </vxe-column>
        <vxe-column field="conns_max" title="连接数" width="100" align="right" :sortable="filters.dim !== 'ifname'">
          <template #default="{ row }">{{ snapshotAvailable(row) ? formatNumber(row.conns_max) : "—" }}</template>
        </vxe-column>
        <vxe-column field="rate_in_max" title="峰值下行速率" width="140" align="right" :sortable="filters.dim !== 'ifname'">
          <template #default="{ row }">{{ snapshotAvailable(row) ? formatRate(row.rate_in_max) : "—" }}</template>
        </vxe-column>
        <vxe-column field="rate_out_max" title="峰值上行速率" width="140" align="right" :sortable="filters.dim !== 'ifname'">
          <template #default="{ row }">{{ snapshotAvailable(row) ? formatRate(row.rate_out_max) : "—" }}</template>
        </vxe-column>
        <vxe-column field="avg_in_bps" title="平均下行速率" width="140" align="right">
          <template #default="{ row }">{{ formatRate(row.avg_in_bps) }}</template>
        </vxe-column>
        <vxe-column field="avg_out_bps" title="平均上行速率" width="140" align="right">
          <template #default="{ row }">{{ formatRate(row.avg_out_bps) }}</template>
        </vxe-column>
        <vxe-column field="samples" title="采样数" width="100" align="right">
          <template #default="{ row }">{{ snapshotAvailable(row) ? formatNumber(row.samples) : "—" }}</template>
        </vxe-column>
        <vxe-column title="操作" width="120" fixed="right" align="center">
          <template #default="{ row }">
            <el-button link type="primary" @click.stop="goSessions(row)">
              查看会话
            </el-button>
          </template>
        </vxe-column>
      </vxe-table>
      </div>

      <AppPager
        :page="page"
        :page-size="pageSize"
        :total="total"
        :page-sizes="[20, 50, 100, 200]"
        @prev="handlePageChange({ currentPage: page - 1, pageSize })"
        @next="handlePageChange({ currentPage: page + 1, pageSize })"
        @page-change="p => handlePageChange({ currentPage: p, pageSize })"
        @size-change="size => handlePageChange({ currentPage: 1, pageSize: size })"
      />
    </el-card>
  </div>
</template>

<style scoped>
.top-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - var(--app-header-height, 52px));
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

.page-head > div:first-child {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: baseline;
}

.page-subtitle {
  margin: 0;
  font-size: 13px;
  color: var(--app-muted);
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
  padding: 14px 16px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--rp-radius-card);
}

.dim-select {
  width: 140px;
}

.sender-select {
  width: 220px;
}

.search-input {
  width: 220px;
}

.ranking-hint {
  margin: -2px 2px 0;
  font-size: 11px;
  line-height: 1.5;
  color: var(--rp-subtle);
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

.row-label {
  color: var(--rp-text);
  cursor: pointer;
  transition: color 0.15s ease;
}

.row-label:hover {
  color: var(--rp-pine);
  text-decoration: underline;
  text-underline-offset: 3px;
}

@media (width <= 768px) {
  .dim-select,
  .sender-select,
  .search-input {
    width: 100%;
  }
}
</style>
