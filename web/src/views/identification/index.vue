<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import {
  getDevices,
  getIdentification,
  type DeviceRow,
  type IdentificationResult
} from "@/api/applog";
import { formatBytes, formatNumber, presetRange } from "@/utils/time";

defineOptions({ name: "IdentificationCoverage" });

const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const range = ref(presetRange("24h"));
const filters = reactive({ sender: "" });
const data = ref<IdentificationResult | null>(null);

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender || "未知 sender", value: item.sender }))
);

const rate = (value?: number) => `${((value ?? 0) * 100).toFixed(1)}%`;

function sourceLabel(source?: string): string {
  const labels: Record<string, string> = {
    legacy: "旧数据",
    none: "未识别",
    sni: "SNI",
    host: "Host",
    dns: "DNS",
    quic: "QUIC",
    url: "URL",
    ipmap: "IP 映射"
  };
  return labels[source ?? ""] ?? (source || "—");
}

const insights = computed<InsightItem[]>(() => {
  const d = data.value;
  if (!d) return [];
  return [
    {
      label: "总会话",
      value: formatNumber(d.flows),
      hint: `${formatBytes(d.bytes_total)} · 样本`,
      color: "var(--rp-c1)"
    },
    {
      label: "应用识别率",
      value: rate(d.app_rate),
      hint: `${formatNumber(d.app_covered)} / ${formatNumber(d.modern_flows)} 条有 source`,
      color: d.app_rate >= 0.8 ? "var(--rp-foam)" : "var(--rp-gold)"
    },
    {
      label: "域名识别率",
      value: rate(d.domain_rate),
      hint: `${formatNumber(d.domain_covered)} / ${formatNumber(d.modern_flows)} 条有 source`,
      color: d.domain_rate >= 0.8 ? "var(--rp-foam)" : "var(--rp-gold)"
    },
    {
      label: "双未知",
      value: rate(d.double_unknown_rate),
      hint: `${formatNumber(d.double_unknown)} 条有效 source · 旧数据 ${formatNumber(d.legacy)} 条`,
      color: "var(--rp-c3)"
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
    data.value = await getIdentification({
      from: range.value.from,
      to: range.value.to,
      sender: filters.sender,
      limit: 20
    });
  } catch {
    data.value = null;
  } finally {
    loading.value = false;
  }
}

function handleSearch(payload: { from: string; to: string }) {
  range.value = { ...payload };
  void load();
}

function reset(payload: { from: string; to: string }) {
  filters.sender = "";
  range.value = { ...payload };
  void load();
}

onMounted(async () => {
  await loadDevices();
  await load();
});
</script>

<template>
  <div class="identification-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="reset">
      <el-form-item label="设备">
        <el-select v-model="filters.sender" clearable placeholder="全部采集端" style="width: 210px">
          <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
    </QueryForm>

    <el-alert
      type="info"
      :closable="false"
      show-icon
      class="caveat"
      title="识别覆盖率口径"
      description="按 flow 事件统计：app_source/domain_source 为 none 表示明确未识别，NULL 表示旧数据没有该字段，两者不能合并。flow 可能按 1/N 采样且受 flow_min_bytes 过滤，绝对数是样本估算；页面目标是看清未知流量去向，不是追求 100% 识别率。"
    />

    <PageInsight :items="insights" />

    <div class="grid">
      <el-card shadow="never" class="panel">
        <template #header>应用识别来源</template>
        <div class="table-fill">
          <vxe-table :data="data?.app_sources ?? []" :loading="loading" height="100%" size="small" show-overflow
            empty-text="暂无来源数据">
            <vxe-column field="source" title="来源" min-width="150">
              <template #default="{ row }">{{ sourceLabel(row.source) }}</template>
            </vxe-column>
            <vxe-column field="flows" title="会话" width="100" align="right">
              <template #default="{ row }">{{ formatNumber(row.flows) }}</template>
            </vxe-column>
            <vxe-column field="bytes_total" title="流量" width="110" align="right">
              <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
            </vxe-column>
            <vxe-column title="占比" width="90" align="right">
              <template #default="{ row }">{{ rate(row.share) }}</template>
            </vxe-column>
          </vxe-table>
        </div>
      </el-card>

      <el-card shadow="never" class="panel">
        <template #header>域名识别来源</template>
        <div class="table-fill">
          <vxe-table :data="data?.domain_sources ?? []" :loading="loading" height="100%" size="small" show-overflow
            empty-text="暂无来源数据">
            <vxe-column field="source" title="来源" min-width="150">
              <template #default="{ row }">{{ sourceLabel(row.source) }}</template>
            </vxe-column>
            <vxe-column field="flows" title="会话" width="100" align="right">
              <template #default="{ row }">{{ formatNumber(row.flows) }}</template>
            </vxe-column>
            <vxe-column field="bytes_total" title="流量" width="110" align="right">
              <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
            </vxe-column>
            <vxe-column title="占比" width="90" align="right">
              <template #default="{ row }">{{ rate(row.share) }}</template>
            </vxe-column>
          </vxe-table>
        </div>
      </el-card>
    </div>

    <div class="grid">
      <el-card shadow="never" class="panel">
        <template #header>未知流量 Top（proto / dport）</template>
        <div class="table-fill">
          <vxe-table :data="data?.unknown_top ?? []" :loading="loading" height="100%" size="small" show-overflow
            empty-text="没有未知流量">
            <vxe-column field="label" title="协议 / 端口" min-width="180" />
            <vxe-column field="flows" title="会话" width="100" align="right">
              <template #default="{ row }">{{ formatNumber(row.flows) }}</template>
            </vxe-column>
            <vxe-column field="bytes_total" title="流量" width="120" align="right">
              <template #default="{ row }">{{ formatBytes(row.bytes_total) }}</template>
            </vxe-column>
          </vxe-table>
        </div>
      </el-card>

      <el-card shadow="never" class="panel">
        <template #header>设备识别覆盖</template>
        <div class="table-fill">
          <vxe-table :data="data?.devices ?? []" :loading="loading" height="100%" size="small" show-overflow
            empty-text="暂无设备数据">
            <vxe-column field="dev" title="内网 IP" min-width="140" />
            <vxe-column field="flows" title="会话" width="80" align="right">
              <template #default="{ row }">{{ formatNumber(row.flows) }}</template>
            </vxe-column>
            <vxe-column title="应用覆盖" width="100" align="right">
              <template #default="{ row }">{{ rate(row.app_rate) }}</template>
            </vxe-column>
            <vxe-column title="域名覆盖" width="100" align="right">
              <template #default="{ row }">{{ rate(row.domain_rate) }}</template>
            </vxe-column>
            <vxe-column field="double_unknown" title="双未知" width="90" align="right" />
          </vxe-table>
        </div>
      </el-card>
    </div>
  </div>
</template>

<style scoped>
.identification-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - var(--app-header-height, 52px));
  padding: 16px;
  overflow-y: auto;
  box-sizing: border-box;
}

.caveat {
  flex: none;
  align-items: flex-start;
  border-radius: var(--rp-radius-card);
  padding: 14px 16px;
}

.caveat :deep(.el-alert__description) {
  margin-top: 4px;
  line-height: 1.6;
  white-space: normal;
}

.grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  flex: none;
}

.panel {
  height: 300px;
  border-radius: var(--rp-radius-card);
}

.panel :deep(.el-card__header) {
  padding: 14px 16px;
  font-size: 13px;
  font-weight: 600;
}

.panel :deep(.el-card__body) {
  height: calc(100% - 42px);
  padding: 0;
}

.table-fill {
  height: 100%;
}

@media (max-width: 980px) {
  .grid {
    grid-template-columns: 1fr;
  }
}
</style>
