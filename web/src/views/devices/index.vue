<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import AppPager from "@/components/AppPager/index.vue";
import { useRouter } from "vue-router";
import QueryForm from "@/components/QueryForm/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import {
  getDevices,
  getTop,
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

const pageInsights = computed<InsightItem[]>(() => {
  const list = rows.value;
  const pageTotal = list.reduce((sum, row) => sum + Number(row.bytes_total ?? 0), 0);
  const inbound = list.reduce((sum, row) => sum + Number(row.bytes_in ?? 0), 0);
  const outbound = list.reduce((sum, row) => sum + Number(row.bytes_out ?? 0), 0);
  const first = list[0];
  return [
    {
      label: "当前页设备",
      value: formatNumber(list.length),
      hint: `全部 ${formatNumber(total.value)} 台`,
      color: "var(--rp-c1)",
      progress: total.value ? (list.length / total.value) * 100 : undefined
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
      progress: pageTotal ? (Number(first?.bytes_total ?? 0) / pageTotal) * 100 : undefined
    },
    {
      label: "上下行构成",
      value: inbound >= outbound ? "上行更多" : "下行更多",
      hint: `上行 ${formatBytes(inbound)} · 下行 ${formatBytes(outbound)}`,
      color: "var(--rp-c3)",
      segments: [
        { label: "上行", value: inbound, color: "var(--rp-c4)" },
        { label: "下行", value: outbound, color: "var(--rp-c2)" }
      ]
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
    const res = await getTop({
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
    });
    rows.value = res?.rows ?? [];
    total.value = Number(res?.total ?? 0);
  } catch {
    rows.value = [];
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
          <el-select v-model="filters.sender" clearable placeholder="全部 sender" style="width: 210px">
            <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="搜索">
          <el-input v-model="filters.search" clearable placeholder="IP 模糊匹配" style="width: 200px" />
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
          :sort-config="{ trigger: 'cell', remote: true }"
          empty-text="暂无设备流量（检查 ip 快照日志是否开启）"
          @sort-change="handleSortChange"
          @cell-click="params => openDetail(params.row)"
        >
          <vxe-column field="key" title="内网 IP" min-width="180" />
          <vxe-column field="bytes_total" title="总流量" align="right" width="130" sortable>
            <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
          </vxe-column>
          <vxe-column field="bytes_in" title="上行" align="right" width="130" sortable>
            <template #default="{ row }">{{ formatBytes(row.bytes_in) }}</template>
          </vxe-column>
          <vxe-column field="bytes_out" title="下行" align="right" width="130" sortable>
            <template #default="{ row }">{{ formatBytes(row.bytes_out) }}</template>
          </vxe-column>
          <vxe-column field="pkts" title="包数" align="right" width="100" sortable>
            <template #default="{ row }">{{ formatNumber(row.pkts) }}</template>
          </vxe-column>
          <vxe-column field="rate_in_max" title="峰值上行" align="right" width="120" sortable>
            <template #default="{ row }">{{ formatRate(row.rate_in_max) }}</template>
          </vxe-column>
          <vxe-column field="rate_out_max" title="峰值下行" align="right" width="120" sortable>
            <template #default="{ row }">{{ formatRate(row.rate_out_max) }}</template>
          </vxe-column>
          <vxe-column field="avg_in_bps" title="平均上行" align="right" width="120">
            <template #default="{ row }">{{ formatRate(row.avg_in_bps) }}</template>
          </vxe-column>
          <vxe-column field="avg_out_bps" title="平均下行" align="right" width="120">
            <template #default="{ row }">{{ formatRate(row.avg_out_bps) }}</template>
          </vxe-column>
          <vxe-column field="conns_max" title="连接数" align="right" width="100" sortable>
            <template #default="{ row }">{{ formatNumber(row.conns_max) }}</template>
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
        :page-sizes="[20, 50, 100]"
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
</style>
