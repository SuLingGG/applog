<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import {
  CircleCheckFilled,
  CircleCloseFilled,
  InfoFilled,
  QuestionFilled
} from "@element-plus/icons-vue";
import AppPager from "@/components/AppPager/index.vue";
import { useRouter } from "vue-router";
import QueryForm from "@/components/QueryForm/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import {
  getAssets,
  getDevices,
  getTop,
  type AssetRow,
  type DeviceRow,
  type TopRow,
  type TopSortField
} from "@/api/applog";
import { formatBytes, formatNumber, formatRate, presetRange } from "@/utils/time";

defineOptions({ name: "Devices" });

const router = useRouter();
const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const rows = ref<TopRow[]>([]);
const assets = ref<AssetRow[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(20);
const range = ref(presetRange("24h"));

const filters = reactive({
  sender: "",
  search: ""
});
const sortField = ref<TopSortField | "">("");
const sortOrder = ref<"asc" | "desc">("desc");

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender, value: item.sender }))
);

const assetsByDev = computed(() => {
  const map = new Map<string, AssetRow>();
  assets.value.forEach(asset => {
    const existing = map.get(asset.dev);
    if (!existing || asset.last_ts > existing.last_ts) {
      map.set(asset.dev, asset);
    }
  });
  return map;
});

function assetFor(row: TopRow): AssetRow | undefined {
  return assetsByDev.value.get(row.key);
}

function hasAssetField(field: keyof AssetRow): boolean {
  if (!rows.value.length) return false;
  if (field === "inblacklist") {
    return rows.value.some(row => assetFor(row)?.inblacklist === 1);
  }
  const filled = rows.value.filter(row => {
    const value = assetFor(row)?.[field];
    return value !== null && value !== undefined && value !== "";
  }).length;
  return filled / rows.value.length >= 0.2;
}

// 资产列按字段覆盖动态显示；把覆盖情况纳入 key，避免 VXE 在数据到达后
// 追加列导致列顺序漂移。
const assetColumnKey = computed(() =>
  ["hostname", "mac", "vlan", "live", "inblacklist"]
    .map(field => (hasAssetField(field as keyof AssetRow) ? "1" : "0"))
    .join("")
);

function assetRate(row: TopRow, dir: "in" | "out"): number | undefined {
  const asset = assetFor(row);
  if (!asset) return undefined;
  const rate60 = dir === "in" ? asset.in_bps_60s : asset.out_bps_60s;
  const rate1 = dir === "in" ? asset.in_bps_1s : asset.out_bps_1s;
  const legacy = dir === "in" ? asset.in_bps : asset.out_bps;
  if (asset.rate_60s_valid === 1 && rate60 != null) return rate60;
  if (asset.rate_1s_valid === 1 && rate1 != null) return rate1;
  return legacy;
}

function snapshotAvailable(row: TopRow): boolean {
  return Number(row.samples ?? 0) > 0;
}

type AssetStatusKind = "online" | "offline" | "unknown";

interface AssetStatus {
  kind: AssetStatusKind;
  label: string;
  reason: string;
  tagType: "success" | "info" | "warning";
}

const SNAPSHOT_STALE_MS = 5 * 60 * 1000;
const FLOW_FRESH_MS = 5 * 60 * 1000;

function timestampMs(value?: string): number | null {
  if (!value) return null;
  const ms = new Date(value).getTime();
  return Number.isFinite(ms) ? ms : null;
}

function onlineDuration(ms?: number): string {
  if (ms == null) return "";
  const sec = Math.floor(ms / 1000);
  if (sec < 60) return `${sec} 秒`;
  if (sec < 3600) return `${Math.floor(sec / 60)} 分`;
  if (sec < 86400) return `${Math.floor(sec / 3600)} 时`;
  return `${Math.floor(sec / 86400)} 天`;
}

/**
 * 在线判定不把 live=0 直接等同于离线：
 * - live=1 是采集端迟滞判定的权威在线信号；
 * - appdpi 某些版本/时刻 live 会滞后，活跃连接、有效 60s/1s 速率、
 *   最近一条 flow 都是“设备确实还在产生流量”的独立证据；
 * - last_ts 是资产快照更新时间，不是活动时间；快照过期时显示未知而不是离线；
 * - online_ms 是累计在线时长，不能拿来判断“此刻在线”。
 */
function computeAssetStatus(asset: AssetRow | undefined): AssetStatus {
  if (!asset) {
    return { kind: "unknown", label: "未知", reason: "没有该设备的资产快照", tagType: "warning" };
  }
  const snapshotMs = timestampMs(asset.last_ts);
  const now = Date.now();
  if (snapshotMs == null) {
    return { kind: "unknown", label: "未知", reason: "资产快照缺少更新时间", tagType: "warning" };
  }
  const snapshotAge = now - snapshotMs;
  if (snapshotAge > SNAPSHOT_STALE_MS) {
    return {
      kind: "unknown",
      label: "未知",
      reason: `资产快照已 ${onlineDuration(snapshotAge)} 未更新，无法判断当前状态`,
      tagType: "warning"
    };
  }

  const duration = onlineDuration(asset.online_ms);
  if (asset.live === 1) {
    return {
      kind: "online",
      label: "在线",
      reason: `采集端 live=1${duration ? `；累计在线 ${duration}` : ""}`,
      tagType: "success"
    };
  }
  if ((asset.conns ?? 0) > 0) {
    return {
      kind: "online",
      label: "在线",
      reason: `活跃连接 ${formatNumber(asset.conns)}，采集端 live 可能滞后${duration ? `；累计在线 ${duration}` : ""}`,
      tagType: "success"
    };
  }
  const rate60 =
    asset.rate_60s_valid === 1 &&
    ((asset.in_bps_60s ?? 0) > 0 || (asset.out_bps_60s ?? 0) > 0);
  const rate1 =
    asset.rate_1s_valid === 1 &&
    ((asset.in_bps_1s ?? 0) > 0 || (asset.out_bps_1s ?? 0) > 0);
  if (rate60 || rate1) {
    return {
      kind: "online",
      label: "在线",
      reason: `${rate60 ? "近 60 秒" : "近 1 秒"}有有效流量${duration ? `；累计在线 ${duration}` : ""}`,
      tagType: "success"
    };
  }
  const flowMs = timestampMs(asset.last_flow_ts);
  if (flowMs != null && now - flowMs <= FLOW_FRESH_MS) {
    return {
      kind: "online",
      label: "在线",
      reason: `近 ${Math.max(1, Math.ceil((now - flowMs) / 60000))} 分钟有 flow${duration ? `；累计在线 ${duration}` : ""}`,
      tagType: "success"
    };
  }

  if (asset.live === 0) {
    return {
      kind: "offline",
      label: "离线",
      reason: "live=0，且当前无活跃连接、有效速率或近 5 分钟 flow",
      tagType: "info"
    };
  }
  return {
    kind: "unknown",
    label: "未知",
    reason: "缺少 live 状态，且没有活跃连接/近期流量证据",
    tagType: "warning"
  };
}

const assetStatuses = computed(() => {
  const map = new Map<string, AssetStatus>();
  assetsByDev.value.forEach(asset => {
    map.set(asset.dev, computeAssetStatus(asset));
  });
  return map;
});

function assetStatus(row: TopRow): AssetStatus {
  return (
    assetStatuses.value.get(row.key) ?? {
      kind: "unknown",
      label: "未知",
      reason: "没有该设备的资产快照",
      tagType: "warning"
    }
  );
}

const pageInsights = computed<InsightItem[]>(() => {
  const list = rows.value;
  const pageTotal = list.reduce((sum, row) => sum + Number(row.bytes_total ?? 0), 0);
  const downBytes = list.reduce((sum, row) => sum + Number(row.bytes_in ?? 0), 0);
  const upBytes = list.reduce((sum, row) => sum + Number(row.bytes_out ?? 0), 0);
  const first = list[0];
  return [
    {
      label: "当前页设备",
      value: formatNumber(list.length),
      hint: `全部 ${formatNumber(total.value)} 台`,
      color: "var(--rp-c1)",
    },
    {
      label: "当前页流量",
      value: formatBytes(pageTotal),
      hint: `平均 ${formatBytes(list.length ? pageTotal / list.length : 0)}/台`,
      color: "var(--rp-c2)"
    },
    {
      label: "流量首位",
      value: first ? formatBytes(first.bytes_total) : "暂无",
      hint: first ? first.label || first.key : "暂无数据",
      color: "var(--rp-c4)",
    },
    {
      label: "上下行构成",
      value: downBytes >= upBytes ? "下行更多" : "上行更多",
      hint: `下行 ${formatBytes(downBytes)} · 上行 ${formatBytes(upBytes)}`,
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

async function load() {
  loading.value = true;
  try {
    const [res, assetRes] = await Promise.all([
      getTop({
        dim: "dev",
        metric: "bytes",
        from: range.value.from,
        to: range.value.to,
        sender: filters.sender,
        search: filters.search,
        page: page.value,
        limit: pageSize.value,
        sort: sortField.value || undefined,
        order: sortField.value ? sortOrder.value : undefined
      }),
      getAssets({ sender: filters.sender, limit: 500 }).catch(() => ({ rows: [] }))
    ]);
    rows.value = res?.rows ?? [];
    assets.value = assetRes?.rows ?? [];
    total.value = Number(res?.total ?? 0);
  } catch {
    rows.value = [];
    assets.value = [];
    total.value = 0;
  } finally {
    loading.value = false;
  }
}

function search() {
  page.value = 1;
  void load();
}

function handleSearch(payload: { from: string; to: string }) {
  range.value = { ...payload };
  search();
}

function handleReset(payload: { from: string; to: string }) {
  range.value = { ...payload };
  filters.sender = "";
  filters.search = "";
  search();
}

function handleSortChange(payload: { field?: string; order?: string | null }) {
  if (!payload?.order || !payload.field) {
    sortField.value = "";
  } else {
    sortField.value = payload.field as TopSortField;
    sortOrder.value = payload.order === "asc" ? "asc" : "desc";
  }
  page.value = 1;
  void load();
}

function handlePageChange(payload: { currentPage: number; pageSize: number }) {
  page.value = payload.currentPage;
  pageSize.value = payload.pageSize;
  void load();
}

function openDetail(row: TopRow) {
  router.push(`/devices/${encodeURIComponent(row.key)}`);
}

onMounted(async () => {
  await loadDevices();
  await load();
});
</script>

<template>
  <div class="devices-page">
<QueryForm :loading="loading" @search="handleSearch" @reset="handleReset">
        <el-form-item label="设备">
          <el-select v-model="filters.sender" clearable placeholder="全部采集端" style="width: 210px">
            <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="搜索">
          <el-input v-model="filters.search" clearable placeholder="IP 模糊匹配" style="width: 200px" />
        </el-form-item>
      </QueryForm>

    <PageInsight :items="pageInsights" />

    <div class="asset-status-note">
      <el-icon><InfoFilled /></el-icon>
      <span>
        在线判定：live=1、活跃连接 &gt; 0、近 60 秒有效流量、近 5 分钟有 flow，任一成立即在线；
        live=0 不直接等于离线。资产快照超过 5 分钟未更新显示“未知”而不是“离线”；
        online_ms 是累计在线时长，不作为当前在线依据。
      </span>
    </div>

    <el-card shadow="never" class="table-card">
      
      <div class="table-fill">
        <vxe-table
          :key="assetColumnKey"
          :data="rows"
          :loading="loading"
          show-overflow
          height="100%"
          size="medium"
          :row-config="{ isHover: true, isCurrent: true }"
          :sort-config="{ trigger: 'cell', remote: true }"
          empty-text="暂无设备流量（检查 ip 快照日志是否开启）"
          @sort-change="handleSortChange"
          @cell-click="params => openDetail(params.row)"
        >
          <vxe-column field="key" title="内网 IP" min-width="180" />
          <vxe-column v-if="hasAssetField('hostname')" title="主机名" min-width="150">
            <template #default="{ row }">{{ assetFor(row)?.hostname || "—" }}</template>
          </vxe-column>
          <vxe-column v-if="hasAssetField('mac')" title="MAC" width="150">
            <template #default="{ row }">{{ assetFor(row)?.mac || "—" }}</template>
          </vxe-column>
          <vxe-column v-if="hasAssetField('vlan')" title="VLAN" width="80" align="right">
            <template #default="{ row }">{{ assetFor(row)?.vlan ?? "—" }}</template>
          </vxe-column>
          <vxe-column v-if="hasAssetField('live')" title="资产状态" width="150">
            <template #default="{ row }">
              <el-tooltip :content="assetStatus(row).reason" placement="top">
                <el-tag :type="assetStatus(row).tagType" size="small" effect="light">
                  <el-icon v-if="assetStatus(row).kind === 'online'"><CircleCheckFilled /></el-icon>
                  <el-icon v-else-if="assetStatus(row).kind === 'offline'"><CircleCloseFilled /></el-icon>
                  <el-icon v-else><QuestionFilled /></el-icon>
                  {{ assetStatus(row).label }}
                </el-tag>
              </el-tooltip>
            </template>
          </vxe-column>
          <vxe-column v-if="hasAssetField('inblacklist')" title="黑名单" width="80" align="center">
            <template #default="{ row }">
              <el-tag v-if="assetFor(row)?.inblacklist === 1" type="danger" size="small">是</el-tag>
              <span v-else>—</span>
            </template>
          </vxe-column>
          <vxe-column field="bytes_total" title="总流量" align="right" width="130" sortable>
            <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
          </vxe-column>
          <vxe-column field="bytes_in" title="下行" align="right" width="130" sortable>
            <template #default="{ row }">{{ formatBytes(row.bytes_in) }}</template>
          </vxe-column>
          <vxe-column field="bytes_out" title="上行" align="right" width="130" sortable>
            <template #default="{ row }">{{ formatBytes(row.bytes_out) }}</template>
          </vxe-column>
          <vxe-column title="当前下行" align="right" width="110">
            <template #default="{ row }">
              {{ assetRate(row, "in") != null ? formatRate(assetRate(row, "in")) : "—" }}
            </template>
          </vxe-column>
          <vxe-column title="当前上行" align="right" width="110">
            <template #default="{ row }">
              {{ assetRate(row, "out") != null ? formatRate(assetRate(row, "out")) : "—" }}
            </template>
          </vxe-column>
          <vxe-column field="pkts" title="包数" align="right" width="100" sortable>
            <template #default="{ row }">{{ formatNumber(row.pkts) }}</template>
          </vxe-column>
          <vxe-column field="rate_in_max" title="峰值下行" align="right" width="120" sortable>
            <template #default="{ row }">{{ snapshotAvailable(row) ? formatRate(row.rate_in_max) : "—" }}</template>
          </vxe-column>
          <vxe-column field="rate_out_max" title="峰值上行" align="right" width="120" sortable>
            <template #default="{ row }">{{ snapshotAvailable(row) ? formatRate(row.rate_out_max) : "—" }}</template>
          </vxe-column>
          <vxe-column field="avg_in_bps" title="平均下行" align="right" width="120">
            <template #default="{ row }">{{ formatRate(row.avg_in_bps) }}</template>
          </vxe-column>
          <vxe-column field="avg_out_bps" title="平均上行" align="right" width="120">
            <template #default="{ row }">{{ formatRate(row.avg_out_bps) }}</template>
          </vxe-column>
          <vxe-column field="conns_max" title="连接数" align="right" width="100" sortable>
            <template #default="{ row }">{{ snapshotAvailable(row) ? formatNumber(row.conns_max) : "—" }}</template>
          </vxe-column>
          <vxe-column title="操作" width="90" fixed="right" align="center">
            <template #default="{ row }">
              <el-button link type="primary" @click.stop="openDetail(row)">详情</el-button>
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
.devices-page {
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

.pager-wrap {
  padding: 10px 0;
  border-top: 1px solid var(--el-border-color-lighter);
}

.asset-status-note {
  display: flex;
  flex: none;
  gap: 6px;
  align-items: flex-start;
  padding: 8px 12px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--app-text-secondary);
  background: var(--rp-overlay);
  border: 1px solid var(--rp-line);
  border-radius: 8px;
}

.asset-status-note .el-icon {
  flex: none;
  margin-top: 2px;
  color: var(--el-color-warning);
}

.asset-status-note span {
  min-width: 0;
}
</style>
