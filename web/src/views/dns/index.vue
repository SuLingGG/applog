<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import QueryForm from "@/components/QueryForm/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import AppPager from "@/components/AppPager/index.vue";
import {
  createExportJob,
  exportCSV,
  getDNS,
  getDevices,
  type DeviceRow,
  type DnsRow
} from "@/api/applog";
import { formatNumber, formatTimestamp, presetRange } from "@/utils/time";
import { useCursorPage } from "@/utils/useCursorPage";

defineOptions({ name: "DNS" });

const PAGE_SIZE_DEFAULT = 50;
const devices = ref<DeviceRow[]>([]);
const range = ref(presetRange("24h"));
const pageSize = ref(PAGE_SIZE_DEFAULT);
const exporting = ref(false);
const bgExporting = ref(false);
const drawerVisible = ref(false);
const activeRow = ref<DnsRow | null>(null);

const filters = reactive({
  sender: "",
  dev: "",
  qname: "",
  qtype: "",
  rcode: "",
  direction: "",
  status: "",
  app_id: ""
});

const qtypes = [
  { label: "A (1)", value: "1" },
  { label: "NS (2)", value: "2" },
  { label: "CNAME (5)", value: "5" },
  { label: "PTR (12)", value: "12" },
  { label: "MX (15)", value: "15" },
  { label: "TXT (16)", value: "16" },
  { label: "AAAA (28)", value: "28" },
  { label: "HTTPS (65)", value: "65" }
];

const rcodes = [
  { label: "NOERROR (0)", value: "0" },
  { label: "SERVFAIL (2)", value: "2" },
  { label: "NXDOMAIN (3)", value: "3" },
  { label: "REFUSED (5)", value: "5" }
];

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender, value: item.sender }))
);

function qtypeLabel(value?: number): string {
  return qtypes.find(item => item.value === String(value))?.label ?? String(value ?? "-");
}

function rcodeLabel(value?: number): string {
  return rcodes.find(item => item.value === String(value))?.label ?? String(value ?? "-");
}

function onPageSize(size: number) {
  pageSize.value = size;
  handlePageSize();
}

function appLabel(row?: DnsRow | null): string {
  if (!row) return "-";
  return row.app_name || (row.app_id ? String(row.app_id) : "-");
}

const { rows, loading: listLoading, page, hasMore, fetchPage, reset, next, prev, handlePageSize } =
  useCursorPage<DnsRow>(
    cursor =>
      getDNS({
        from: range.value.from,
        to: range.value.to,
        sender: filters.sender,
        dev: filters.dev,
        qname: filters.qname,
        qtype: filters.qtype,
        rcode: filters.rcode,
        direction: filters.direction,
        status: filters.status,
        app_id: filters.app_id,
        limit: pageSize.value,
        cursor
      }),
    pageSize
  );

const pageInsights = computed<InsightItem[]>(() => {
  const list = rows.value;
  const uniqueDomains = new Set(list.map(row => row.qname).filter(Boolean)).size;
  const qtypeCounts = [
    { label: "A", value: list.filter(row => row.qtype === 1).length, color: "var(--rp-c1)" },
    { label: "AAAA", value: list.filter(row => row.qtype === 28).length, color: "var(--rp-c2)" },
    { label: "CNAME", value: list.filter(row => row.qtype === 5).length, color: "var(--rp-c4)" },
    {
      label: "其他",
      value: list.filter(row => ![1, 5, 28].includes(Number(row.qtype))).length,
      color: "var(--rp-c3)"
    }
  ].filter(item => item.value > 0);
  const responses = list.filter(row => row.direction !== "query");
  const noerror = responses.filter(row => row.status === "ok" || (!row.status && Number(row.rcode ?? 0) === 0)).length;
  const failures = responses.length - noerror;
  const queries = list.filter(row => row.direction === "query").length;
  const appCounts = new Map<string, number>();
  list.forEach(row => {
    const key = appLabel(row);
    appCounts.set(key, (appCounts.get(key) ?? 0) + 1);
  });
  const topApp = [...appCounts.entries()].sort((a, b) => b[1] - a[1])[0];
  return [
    {
      label: "当前页记录",
      value: formatNumber(list.length),
      hint: `${formatNumber(queries)} query · ${formatNumber(responses.length)} response · ${formatNumber(uniqueDomains)} 个域名`,
      color: "var(--rp-c1)",
    },
    {
      label: "解析类型",
      value: qtypeCounts[0] ? `${qtypeCounts[0].label} 为主` : "暂无数据",
      hint: qtypeCounts.map(item => `${item.label} ${item.value}`).join(" · "),
      color: "var(--rp-c2)",
    },
    {
      label: "解析成功率",
      value: `${responses.length ? ((noerror / responses.length) * 100).toFixed(1) : "0.0"}%`,
      hint: failures ? `${formatNumber(failures)} 条异常响应` : "全部 NOERROR",
      color: failures ? "var(--rp-gold)" : "var(--rp-foam)",
    },
    {
      label: "Top 应用",
      value: topApp ? (topApp[0] === "-" ? "未知应用" : topApp[0]) : "暂无数据",
      hint: topApp ? `${formatNumber(topApp[1])} 次查询 · 占 ${((topApp[1] / Math.max(1, list.length)) * 100).toFixed(0)}%` : "当前页",
      color: "var(--rp-c3)",
    }
  ];
});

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

async function exportRows() {
  exporting.value = true;
  try {
    await exportCSV("/api/v1/export/dns", {
      from: range.value.from,
      to: range.value.to,
      sender: filters.sender,
      dev: filters.dev,
      qname: filters.qname,
      qtype: filters.qtype,
      rcode: filters.rcode,
      app_id: filters.app_id
    });
  } finally {
    exporting.value = false;
  }
}

async function exportBackground() {
  bgExporting.value = true;
  try {
    await createExportJob("dns", {
      from: range.value.from,
      to: range.value.to,
      sender: filters.sender,
      dev: filters.dev,
      qname: filters.qname,
      qtype: filters.qtype,
      rcode: filters.rcode,
      app_id: filters.app_id
    });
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
  filters.qname = "";
  filters.qtype = "";
  filters.rcode = "";
  filters.direction = "";
  filters.status = "";
  filters.app_id = "";
  reset();
}

function openDetail(row: DnsRow) {
  activeRow.value = row;
  drawerVisible.value = true;
}

onMounted(async () => {
  await loadDevices();
  await fetchPage();
});
</script>

<template>
  <div class="dns-page">
<QueryForm :loading="listLoading" @search="handleSearch" @reset="handleReset">
        <el-form-item label="设备">
          <el-select v-model="filters.sender" clearable placeholder="全部采集端" style="width: 210px">
            <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="内网 IP">
          <el-input v-model="filters.dev" clearable placeholder="如 192.168.1.10" style="width: 150px" />
        </el-form-item>
        <el-form-item label="域名">
          <el-input v-model="filters.qname" clearable placeholder="包含匹配" style="width: 220px" />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="filters.qtype" clearable placeholder="全部" style="width: 130px">
            <el-option v-for="item in qtypes" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="RCODE">
          <el-select v-model="filters.rcode" clearable placeholder="全部" style="width: 150px">
            <el-option v-for="item in rcodes" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="方向">
          <el-select v-model="filters.direction" clearable placeholder="全部" style="width: 110px">
            <el-option label="query" value="query" />
            <el-option label="response" value="response" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filters.status" clearable placeholder="全部" style="width: 120px">
            <el-option label="ok" value="ok" />
            <el-option label="timeout" value="timeout" />
            <el-option label="nxdomain" value="nxdomain" />
            <el-option label="servfail" value="servfail" />
            <el-option label="refused" value="refused" />
          </el-select>
        </el-form-item>
        <el-form-item label="App ID">
          <el-input v-model="filters.app_id" clearable placeholder="如 342" style="width: 110px" />
        </el-form-item>
        <el-form-item>
          <el-button :loading="exporting" @click="exportRows">导出 CSV</el-button>
          <el-button :loading="bgExporting" @click="exportBackground">后台导出</el-button>
        </el-form-item>
      </QueryForm>

    <PageInsight :items="pageInsights" />

    <el-card shadow="never" class="table-card">
      
      <div class="table-fill">
        <vxe-table
          :data="rows"
          :loading="listLoading"
          show-overflow
          height="100%"
          size="medium"
          :row-config="{ isHover: true, isCurrent: true }"
          :sort-config="{ trigger: 'cell' }"
          empty-text="暂无 DNS 记录（检查 dns 日志是否开启）"
        >
          <vxe-column field="ts" title="时间" width="170" sortable>
            <template #default="{ row }">{{ formatTimestamp(row.ts) }}</template>
          </vxe-column>
          <vxe-column field="dev" title="内网 IP" width="140"  sortable />
          <vxe-column field="peer" title="DNS 服务器" width="150"  sortable />
          <vxe-column field="qname" title="域名" min-width="240"  sortable />
          <vxe-column field="qtype" title="类型" width="90" sortable>
            <template #default="{ row }">{{ qtypeLabel(row.qtype) }}</template>
          </vxe-column>
          <vxe-column field="direction" title="方向" width="80">
            <template #default="{ row }">{{ row.direction || "legacy" }}</template>
          </vxe-column>
          <vxe-column field="status" title="状态" width="100">
            <template #default="{ row }">{{ row.status || "-" }}</template>
          </vxe-column>
          <vxe-column field="rcode" title="RCODE" width="120" sortable>
            <template #default="{ row }">{{ rcodeLabel(row.rcode) }}</template>
          </vxe-column>
          <vxe-column field="elapsed_ms" title="延迟" width="90" align="right">
            <template #default="{ row }">{{ row.elapsed_ms != null ? `${row.elapsed_ms} ms` : "—" }}</template>
          </vxe-column>
          <vxe-column field="answers_count" title="答案数" width="80" align="right" />
          <vxe-column field="min_ttl" title="TTL" width="80" align="right">
            <template #default="{ row }">{{ row.min_ttl != null ? `${row.min_ttl}s` : "—" }}</template>
          </vxe-column>
          <vxe-column field="a" title="解析结果" min-width="160"  sortable />
          <vxe-column field="app_category" title="分类" width="110" />
          <vxe-column field="app_name" title="应用" min-width="150" sortable>
            <template #default="{ row }">{{ appLabel(row) }}</template>
          </vxe-column>
          <vxe-column field="mac" title="MAC" width="150" sortable>
            <template #default="{ row }">{{ row.mac || "-" }}</template>
          </vxe-column>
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

    <el-dialog v-model="drawerVisible" title="DNS 详情" width="62vw" top="10vh" draggable append-to-body class="detail-dialog">
      <el-descriptions v-if="activeRow" :column="1" border>
        <el-descriptions-item label="时间">{{ formatTimestamp(activeRow.ts) }}</el-descriptions-item>
        <el-descriptions-item label="内网 IP">{{ activeRow.dev || "-" }}</el-descriptions-item>
        <el-descriptions-item label="DNS 服务器">{{ activeRow.peer || "-" }}</el-descriptions-item>
        <el-descriptions-item label="域名">{{ activeRow.qname }}</el-descriptions-item>
        <el-descriptions-item label="类型">{{ qtypeLabel(activeRow.qtype) }}</el-descriptions-item>
        <el-descriptions-item label="方向 / 状态">{{ activeRow.direction || "legacy" }} / {{ activeRow.status || "-" }}</el-descriptions-item>
        <el-descriptions-item label="RCODE">{{ rcodeLabel(activeRow.rcode) }}</el-descriptions-item>
        <el-descriptions-item label="延迟">{{ activeRow.elapsed_ms != null ? `${activeRow.elapsed_ms} ms` : "—" }}</el-descriptions-item>
        <el-descriptions-item label="答案数 / 最小 TTL">{{ activeRow.answers_count ?? "—" }} / {{ activeRow.min_ttl != null ? `${activeRow.min_ttl}s` : "—" }}</el-descriptions-item>
        <el-descriptions-item label="AAAA / CNAME">{{ activeRow.aaaa || "—" }} / {{ activeRow.cname || "—" }}</el-descriptions-item>
        <el-descriptions-item label="解析结果">{{ activeRow.a || "-" }}</el-descriptions-item>
        <el-descriptions-item label="应用">{{ appLabel(activeRow) }}</el-descriptions-item>
        <el-descriptions-item label="应用分类">{{ activeRow.app_category || "-" }}</el-descriptions-item>
        <el-descriptions-item label="MAC">{{ activeRow.mac || "-" }}</el-descriptions-item>
        <el-descriptions-item label="DNS 服务器地区">
          {{ [activeRow.country, activeRow.province, activeRow.city, activeRow.district].filter(Boolean).join(" / ") || "-" }}
          / {{ activeRow.isp || "-" }}
        </el-descriptions-item>
        <el-descriptions-item label="ASN">{{ activeRow.asn || "-" }}</el-descriptions-item>
        <el-descriptions-item label="Sender">{{ activeRow.sender || "-" }}</el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<style scoped>
.dns-page {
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
