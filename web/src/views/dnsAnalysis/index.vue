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

const statusLabels: Record<string, string> = {
  pending: "等待应答",
  ok: "成功",
  nxdomain: "NXDOMAIN",
  servfail: "SERVFAIL",
  refused: "REFUSED",
  notimp: "NOTIMP",
  timeout: "超时",
  other: "其他"
};

function qtypeLabel(key?: string): string {
  return qtypeLabels[key ?? ""] ?? (key || "-");
}

function rcodeLabel(key?: string): string {
  return rcodeLabels[key ?? ""] ?? (key || "-");
}

function statusLabel(key?: string): string {
  return statusLabels[key ?? ""] ?? (key || "-");
}

function ms(value?: number): string {
  if (value === undefined || value === null) return "—";
  if (value >= 1000) return `${(value / 1000).toFixed(2)} s`;
  return `${Math.round(value)} ms`;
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
  const queries = h.queries ?? h.total;
  const responses = h.responses ?? h.total;
  const timeouts = h.timeouts ?? 0;
  const noerrorRate = h.noerror_rate !== undefined ? h.noerror_rate * 100 : 0;
  const answerRate = h.answer_rate !== undefined ? h.answer_rate * 100 : 0;
  const pairing = h.pairing_rate !== undefined ? h.pairing_rate * 100 : 0;
  return [
    {
      label: "查询数",
      value: formatNumber(queries),
      hint: `${formatNumber(responses)} 应答 · ${formatNumber(h.unique_qnames)} 域名`,
      color: "var(--rp-c1)"
    },
    {
      label: "应答率",
      value: `${pairing.toFixed(1)}%`,
      hint: `${formatNumber(h.paired ?? responses)} 已配对 · ${formatNumber(timeouts)} 超时`,
      color: pairing >= 99 ? "var(--rp-foam)" : "var(--rp-gold)"
    },
    {
      label: "NOERROR / 有答案",
      value: `${noerrorRate.toFixed(1)}% / ${answerRate.toFixed(1)}%`,
      hint: `空应答 ${formatNumber(h.empty_answer ?? 0)} 条`,
      color: noerrorRate >= 95 ? "var(--rp-foam)" : "var(--rp-gold)"
    },
    {
      label: "P95 解析延迟",
      value: ms(h.p95_ms),
      hint: `P50 ${ms(h.p50_ms)} · 慢解析 ${formatNumber(h.slow_count ?? 0)} 条`,
      color: (h.p95_ms ?? 0) > 1000 ? "var(--rp-gold)" : "var(--rp-c2)"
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
      title="DNS 口径"
      description="新契约 query / response 各一条：查询数只统计 direction=query，应答/失败率只统计 direction=response；timeout 的 elapsed_ms=3000 是合成值，不进入延迟分位数。direction 为空的历史行按旧 response 兼容展示，不能参与 query 口径。重复解析仍是 60 秒内同设备、同域名、同类型的再次 query，是缓存未命中/重试候选，不是 cache_hit。"
    />

    <el-alert
      v-if="health?.legacy_rows"
      type="warning"
      :closable="false"
      show-icon
      class="caveat"
      title="存在旧 DNS 数据"
      :description="`窗口内有 ${formatNumber(health.legacy_rows)} 条缺少 direction 的历史记录，未混入 query/response 比率；如需完整历史对比，请从字段上线时间开始看。`"
    />

    <section class="analysis-section">
      <div class="section-head">
        <h3>解析健康</h3>
        <span>按当前时间窗口聚合新 direction 数据；旧数据在下方标记，不混入比率</span>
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
                <template #default="{ row }">{{ pct(row.hits, health?.responses ?? health?.total ?? 0) }}</template>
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
                <template #default="{ row }">{{ pct(row.hits, health?.queries ?? health?.total ?? 0) }}</template>
              </vxe-column>
            </vxe-table>
          </div>
        </el-card>

        <el-card shadow="never" class="panel">
          <template #header>状态分布</template>
          <div class="table-fill">
            <vxe-table
              :data="health?.status_rows ?? []"
              :loading="loading"
              height="100%"
              size="small"
              show-overflow
              empty-text="暂无状态数据"
            >
              <vxe-column field="key" title="状态" min-width="150">
                <template #default="{ row }">{{ statusLabel(row.key) }}</template>
              </vxe-column>
              <vxe-column field="hits" title="次数" width="100" align="right">
                <template #default="{ row }">{{ formatNumber(row.hits) }}</template>
              </vxe-column>
              <vxe-column title="占比" width="100" align="right">
                <template #default="{ row }">{{ pct(row.hits, health?.responses ?? 0) }}</template>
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
              <vxe-column field="responses" title="应答" width="70" align="right">
                <template #default="{ row }">{{ formatNumber(row.responses) }}</template>
              </vxe-column>
              <vxe-column field="timeouts" title="超时" width="70" align="right">
                <template #default="{ row }">{{ formatNumber(row.timeouts) }}</template>
              </vxe-column>
              <vxe-column field="p95_ms" title="P95" width="90" align="right">
                <template #default="{ row }">{{ ms(row.p95_ms) }}</template>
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
  padding: 14px 16px;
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

.repeat-panel {
  height: 280px;
}

@media (max-width: 980px) {
  .analysis-grid {
    grid-template-columns: 1fr;
  }
}
</style>
