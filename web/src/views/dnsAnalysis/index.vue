<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import {
  getDevices,
  getDNSHealth,
  getDNSRepeat,
  type DeviceRow,
  type DNSHealthResult,
  type DNSRepeatResult
} from "@/api/applog";
import { formatNumber, formatTimestamp, presetRange } from "@/utils/time";

defineOptions({ name: "DNSAnalysis" });

const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const range = ref(presetRange("24h"));
const filters = reactive({ sender: "" });
const health = ref<DNSHealthResult | null>(null);
const repeat = ref<DNSRepeatResult | null>(null);

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender || "未知 sender", value: item.sender }))
);

const qtypeLabels: Record<string, string> = {
  "1": "A",
  "2": "NS",
  "5": "CNAME",
  "12": "PTR",
  "15": "MX",
  "16": "TXT",
  "28": "AAAA",
  "65": "HTTPS",
  "255": "ANY"
};

const rcodeLabels: Record<string, string> = {
  "0": "NOERROR",
  "2": "SERVFAIL",
  "3": "NXDOMAIN",
  "4": "NOTIMP",
  "5": "REFUSED"
};

function qtypeLabel(key?: string): string {
  return qtypeLabels[key ?? ""] ?? (key || "-");
}

function rcodeLabel(key?: string): string {
  return rcodeLabels[key ?? ""] ?? (key || "-");
}

function pct(value: number, total: number): string {
  return total ? `${((value / total) * 100).toFixed(1)}%` : "0.0%";
}

function shortName(name?: string): string {
  if (!name) return "暂无数据";
  return name.length > 26 ? `${name.slice(0, 26)}…` : name;
}

function region(row: { country?: string; province?: string; city?: string }): string {
  // 区县在 DNS 样本中仅约 11% 有值，不进入聚合展示。
  return [row.country, row.province, row.city].filter(Boolean).join(" / ") || "未知";
}

const healthInsights = computed<InsightItem[]>(() => {
  const h = health.value;
  if (!h) return [];
  const success = h.total ? (h.noerror / h.total) * 100 : 0;
  const nxRate = h.total ? (h.nxdomain / h.total) * 100 : 0;
  const top = h.upstream_rows[0];
  return [
    {
      label: "查询总量",
      value: formatNumber(h.total),
      hint: `${formatNumber(h.unique_qnames)} 个域名 · ${formatNumber(h.devices)} 台设备`,
      color: "var(--rp-c1)"
    },
    {
      label: "解析成功率",
      value: `${success.toFixed(1)}%`,
      hint: `${formatNumber(h.noerror)} NOERROR · ${formatNumber(h.total - h.noerror)} 异常`,
      color: success >= 99 ? "var(--rp-foam)" : "var(--rp-gold)",
      progress: success
    },
    {
      label: "NXDOMAIN",
      value: formatNumber(h.nxdomain),
      hint: `占查询 ${nxRate.toFixed(1)}% · SERVFAIL ${formatNumber(h.servfail)}`,
      color: "var(--rp-c3)",
      progress: nxRate
    },
    {
      label: "上游 DNS",
      value: formatNumber(h.upstreams),
      hint: top ? `${top.peer} 最多 · ${formatNumber(top.hits)} 次` : "暂无数据",
      color: "var(--rp-c2)"
    }
  ];
});

const repeatInsights = computed<InsightItem[]>(() => {
  const r = repeat.value;
  if (!r) return [];
  const rate = r.repeat_rate * 100;
  const top = r.rows[0];
  return [
    {
      label: "重复查询占比",
      value: `${rate.toFixed(1)}%`,
      hint: `${formatNumber(r.repeat_queries)} / ${formatNumber(r.queries)} 次查询`,
      color: rate >= 10 ? "var(--rp-gold)" : "var(--rp-c2)",
      progress: rate
    },
    {
      label: "重复查询",
      value: formatNumber(r.repeat_queries),
      hint: `${r.window_seconds}s 内同设备同域名同类型再次查询`,
      color: "var(--rp-c4)"
    },
    {
      label: "重复解析对",
      value: formatNumber(r.repeated_pairs),
      hint: `共 ${formatNumber(r.pairs)} 个 (设备 × 域名 × 类型)`,
      color: "var(--rp-c1)"
    },
    {
      label: "Top 重复域名",
      value: shortName(top?.qname),
      hint: top ? `${formatNumber(top.repeats)} 次重复 · ${top.dev}` : "暂无重复",
      color: "var(--rp-c3)"
    }
  ];
});

async function load() {
  loading.value = true;
  try {
    const [h, r] = await Promise.all([
      getDNSHealth({ from: range.value.from, to: range.value.to, sender: filters.sender, limit: 10 }),
      getDNSRepeat({ from: range.value.from, to: range.value.to, sender: filters.sender, limit: 20 })
    ]);
    health.value = h;
    repeat.value = r;
  } catch {
    health.value = null;
    repeat.value = null;
  } finally {
    loading.value = false;
  }
}

function handleSearch(payload: { from: string; to: string }) {
  range.value = { ...payload };
  load();
}

function reset(payload: { from: string; to: string }) {
  filters.sender = "";
  range.value = { ...payload };
  load();
}

async function loadDevices() {
  try {
    const res = await getDevices();
    devices.value = res?.rows ?? [];
  } catch {
    devices.value = [];
  }
}

onMounted(async () => {
  await loadDevices();
  await load();
});
</script>

<template>
  <div class="analysis-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="reset">
      <el-form-item label="设备">
        <el-select v-model="filters.sender" clearable placeholder="全部 sender" style="width: 210px">
          <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
    </QueryForm>

    <el-alert
      type="info"
      :closable="false"
      show-icon
      class="caveat"
      title="当前 DNS 日志可分析范围"
      description="日志有应答码、查询类型、上游服务器和应答地址，没有查询开始时间、应答 TTL 或 cache_hit 字段，因此本页不展示“DNS 延迟”和“缓存命中率”。重复解析按同设备 + 域名 + 类型在 60s 内再次查询估算，是缓存未命中/重试的候选信号。"
    />

    <section class="analysis-section">
      <div class="section-head">
        <h3>解析健康</h3>
        <span>按当前时间窗口聚合全部 DNS 应答，而不是只看当前页</span>
      </div>
      <PageInsight :items="healthInsights" />
      <div class="analysis-grid">
        <el-card shadow="never" class="panel">
          <template #header>应答码分布</template>
          <div class="table-fill">
            <vxe-table
              :data="health?.rcode_rows ?? []"
              :loading="loading"
              height="100%"
              size="small"
              show-overflow
              empty-text="暂无 DNS 数据"
            >
              <vxe-column field="key" title="RCODE" min-width="150">
                <template #default="{ row }">{{ rcodeLabel(row.key) }}</template>
              </vxe-column>
              <vxe-column field="hits" title="次数" width="100" align="right">
                <template #default="{ row }">{{ formatNumber(row.hits) }}</template>
              </vxe-column>
              <vxe-column title="占比" width="100" align="right">
                <template #default="{ row }">{{ pct(row.hits, health?.total ?? 0) }}</template>
              </vxe-column>
            </vxe-table>
          </div>
        </el-card>

        <el-card shadow="never" class="panel">
          <template #header>查询类型分布</template>
          <div class="table-fill">
            <vxe-table
              :data="health?.qtype_rows ?? []"
              :loading="loading"
              height="100%"
              size="small"
              show-overflow
              empty-text="暂无 DNS 数据"
            >
              <vxe-column field="key" title="QTYPE" min-width="150">
                <template #default="{ row }">{{ qtypeLabel(row.key) }}</template>
              </vxe-column>
              <vxe-column field="hits" title="次数" width="100" align="right">
                <template #default="{ row }">{{ formatNumber(row.hits) }}</template>
              </vxe-column>
              <vxe-column title="占比" width="100" align="right">
                <template #default="{ row }">{{ pct(row.hits, health?.total ?? 0) }}</template>
              </vxe-column>
            </vxe-table>
          </div>
        </el-card>

        <el-card shadow="never" class="panel">
          <template #header>上游 DNS 服务器</template>
          <div class="table-fill">
            <vxe-table
              :data="health?.upstream_rows ?? []"
              :loading="loading"
              height="100%"
              size="small"
              show-overflow
              empty-text="暂无 DNS 数据"
            >
              <vxe-column field="peer" title="DNS 服务器" width="180" />
              <vxe-column field="hits" title="查询" width="70" align="right">
                <template #default="{ row }">{{ formatNumber(row.hits) }}</template>
              </vxe-column>
              <vxe-column field="nxdomain" title="NX" width="60" align="right" />
              <vxe-column field="other" title="异常" width="60" align="right" />
              <vxe-column title="地区" min-width="140">
                <template #default="{ row }">{{ region(row) }}</template>
              </vxe-column>
            </vxe-table>
          </div>
        </el-card>

        <el-card shadow="never" class="panel">
          <template #header>失败域名 Top</template>
          <div class="table-fill">
            <vxe-table
              :data="health?.failure_rows ?? []"
              :loading="loading"
              height="100%"
              size="small"
              show-overflow
              empty-text="当前窗口没有解析失败"
            >
              <vxe-column field="qname" title="域名" min-width="220" />
              <vxe-column field="hits" title="查询" width="70" align="right">
                <template #default="{ row }">{{ formatNumber(row.hits) }}</template>
              </vxe-column>
              <vxe-column field="fails" title="失败" width="70" align="right" />
              <vxe-column field="nxdomain" title="NX" width="60" align="right" />
              <vxe-column field="devices" title="设备" width="70" align="right" />
            </vxe-table>
          </div>
        </el-card>
      </div>
    </section>

    <section class="analysis-section">
      <div class="section-head">
        <h3>重复解析</h3>
        <span>缓存未命中候选：同设备、同域名、同类型在 60 秒内再次出现</span>
      </div>
      <PageInsight :items="repeatInsights" />
      <el-card shadow="never" class="panel repeat-panel">
        <template #header>重复解析 Top</template>
        <div class="table-fill">
          <vxe-table
            :data="repeat?.rows ?? []"
            :loading="loading"
            height="100%"
            size="small"
            show-overflow
            empty-text="当前窗口没有重复解析"
          >
            <vxe-column field="dev" title="内网 IP" width="140" />
            <vxe-column field="qname" title="域名" min-width="260" />
            <vxe-column field="qtype" title="类型" width="90">
              <template #default="{ row }">{{ qtypeLabel(String(row.qtype)) }}</template>
            </vxe-column>
            <vxe-column field="hits" title="查询" width="80" align="right" />
            <vxe-column field="repeats" title="重复" width="80" align="right" />
            <vxe-column field="first" title="首次" width="160">
              <template #default="{ row }">{{ formatTimestamp(row.first) }}</template>
            </vxe-column>
            <vxe-column field="last" title="最近" width="160">
              <template #default="{ row }">{{ formatTimestamp(row.last) }}</template>
            </vxe-column>
          </vxe-table>
        </div>
      </el-card>
    </section>
  </div>
</template>

<style scoped>
.analysis-page {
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
  height: auto;
  align-items: flex-start;
  border-radius: var(--rp-radius-card);
  padding: 10px 14px;
}

.caveat :deep(.el-alert__content) {
  min-width: 0;
}

.caveat :deep(.el-alert__description) {
  margin-top: 4px;
  line-height: 1.6;
  white-space: normal;
}

.analysis-section {
  display: flex;
  flex: none;
  flex-direction: column;
  gap: 12px;
}

.section-head {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 10px;
  align-items: baseline;
}

.section-head h3 {
  margin: 0;
  font-size: 15px;
  font-weight: 650;
}

.section-head span {
  font-size: 12px;
  color: var(--app-text-secondary);
}

.analysis-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.panel {
  height: 250px;
  border-radius: var(--rp-radius-card);
}

.panel :deep(.el-card__header) {
  padding: 10px 14px;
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

.repeat-panel {
  height: 280px;
}

@media (max-width: 980px) {
  .analysis-grid {
    grid-template-columns: 1fr;
  }
}
</style>
