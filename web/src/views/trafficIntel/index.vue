<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import QueryForm from "@/components/QueryForm/index.vue";
import PageInsight, { type InsightItem } from "@/components/PageInsight/index.vue";
import {
  getDevices,
  getTrafficIntel,
  getTrafficJoin,
  type DeviceRow,
  type TrafficIntelResult,
  type TrafficJoinResult
} from "@/api/applog";
import { formatBytes, formatNumber, formatTimestamp, presetRange } from "@/utils/time";

defineOptions({ name: "TrafficIntel" });

const loading = ref(false);
const devices = ref<DeviceRow[]>([]);
const data = ref<TrafficIntelResult | null>(null);
const join = ref<TrafficJoinResult | null>(null);
const range = ref(presetRange("24h"));
const filters = reactive({ sender: "" });

const senders = computed(() =>
  devices.value.map(item => ({ label: item.sender || "未知 sender", value: item.sender }))
);

const insights = computed<InsightItem[]>(() => {
  const d = data.value;
  const total = Number(d?.total ?? 0);
  const deny = Number(d?.deny ?? 0);
  const dryrunPct = total ? (Number(d?.dryrun ?? 0) / total) * 100 : 0;
  return [
    {
      label: "策略命中",
      value: formatNumber(total),
      hint: `${formatNumber(d?.devices)} 台设备 · ${formatNumber(d?.policies)} 条策略`,
      color: "var(--rp-c1)"
    },
    {
      label: "策略流量",
      value: formatBytes(d?.total_bytes),
      hint: `平均 ${formatBytes(total ? Number(d?.total_bytes ?? 0) / total : 0)}/事件`,
      color: "var(--rp-c3)"
    },
    {
      label: "命中 → 会话",
      value: join.value ? `${(join.value.coverage * 100).toFixed(1)}%` : "暂无数据",
      hint: join.value
        ? `${formatNumber(join.value.matched)} / ${formatNumber(join.value.with_flow_id)} 带 flow_id`
        : "v2 traffic 有 flow_id 后才可关联",
      color: (join.value?.coverage ?? 0) >= 0.8 ? "var(--rp-foam)" : "var(--rp-gold)"
    },
    {
      label: "Dryrun 占比",
      value: total ? `${(Math.floor(dryrunPct * 10) / 10).toFixed(1)}%` : "0.0%",
      hint: deny ? `${formatNumber(deny)} 条 deny · ${formatNumber(d?.enforce)} 条 enforce` : "无阻断",
      color: "var(--rp-gold)",
    }
  ];
});

async function load() {
  loading.value = true;
  try {
    const [intel, joined] = await Promise.all([
      getTrafficIntel({
        from: range.value.from,
        to: range.value.to,
        sender: filters.sender,
        limit: 100
      }),
      getTrafficJoin({
        from: range.value.from,
        to: range.value.to,
        sender: filters.sender
      })
    ]);
    data.value = intel;
    join.value = joined;
  } catch {
    data.value = null;
    join.value = null;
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
  <div class="traffic-intel-page">
    <QueryForm :loading="loading" @search="handleSearch" @reset="reset">
      <el-form-item label="设备">
        <el-select v-model="filters.sender" clearable placeholder="全部采集端" style="width: 210px">
          <el-option v-for="item in senders" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
      </el-form-item>
    </QueryForm>

    <PageInsight :items="insights" />

    <div class="grid">
      <el-card shadow="never" class="table-card">
        <template #header>策略命中</template>
        <vxe-table :data="data?.policy_rows ?? []" :loading="loading" height="100%" size="small" show-overflow empty-text="暂无策略命中">
          <vxe-column field="policy_id" title="策略" width="58" />
          <vxe-column field="kind" title="类型" width="82" />
          <vxe-column field="action" title="动作" width="62" />
          <vxe-column field="mode" title="模式" width="64" />
          <vxe-column field="rule_desc" title="规则" min-width="150" />
          <vxe-column field="hits" title="命中" width="58" align="right" />
          <vxe-column field="devices" title="设备" width="52" align="right" />
        </vxe-table>
      </el-card>

      <el-card shadow="never" class="table-card">
        <template #header>设备命中</template>
        <vxe-table :data="data?.device_rows ?? []" :loading="loading" height="100%" size="small" show-overflow empty-text="暂无设备命中">
          <vxe-column field="dev" title="内网 IP" min-width="130" />
          <vxe-column field="hits" title="次数" width="60" align="right" />
          <vxe-column field="bytes" title="流量" width="82" align="right">
            <template #default="{ row }">{{ formatBytes(row.bytes) }}</template>
          </vxe-column>
          <vxe-column field="policies" title="策略" width="56" align="right" />
          <vxe-column field="dsts" title="目的" width="56" align="right" />
          <vxe-column field="last" title="最近" width="130">
            <template #default="{ row }">{{ formatTimestamp(row.last).slice(5, 16) }}</template>
          </vxe-column>
        </vxe-table>
      </el-card>

      <el-card shadow="never" class="table-card">
        <template #header>应用分布</template>
        <vxe-table :data="data?.app_rows ?? []" :loading="loading" height="100%" size="small" show-overflow empty-text="暂无应用命中">
          <vxe-column field="app" title="应用" min-width="130" />
          <vxe-column field="category" title="分类" width="100" />
          <vxe-column field="hits" title="次数" width="70" align="right" />
          <vxe-column field="bytes" title="流量" width="95" align="right">
            <template #default="{ row }">{{ formatBytes(row.bytes) }}</template>
          </vxe-column>
        </vxe-table>
      </el-card>

      <el-card shadow="never" class="table-card">
        <template #header>
          <div class="card-head">
            <span>策略命中 ↔ 会话</span>
            <span class="muted">
              {{ join ? `带 flow_id ${formatNumber(join.with_flow_id)} / 总事件 ${formatNumber(join.total)}，匹配 ${formatNumber(join.matched)}` : "暂无 v2 traffic" }}
            </span>
          </div>
        </template>
        <vxe-table :data="join?.rows ?? []" :loading="loading" height="100%" size="small" show-overflow empty-text="暂无 v2 策略事件或 flow_id">
          <vxe-column field="policy_id" title="策略" width="70" />
          <vxe-column field="action" title="动作" width="70" />
          <vxe-column field="flows" title="事件" width="80" align="right" />
          <vxe-column field="matched" title="匹配 flow" width="90" align="right" />
          <vxe-column title="覆盖率" width="90" align="right">
            <template #default="{ row }">{{ row.flows ? ((row.matched / row.flows) * 100).toFixed(1) : "0.0" }}%</template>
          </vxe-column>
        </vxe-table>
      </el-card>

      <el-card shadow="never" class="table-card">
        <template #header>地区分布</template>
        <vxe-table :data="data?.region_rows ?? []" :loading="loading" height="100%" size="small" show-overflow empty-text="暂无地区命中">
          <vxe-column title="地区" min-width="180">
            <template #default="{ row }">
              {{ [row.country, row.province, row.city, row.district].filter(Boolean).join(" / ") || "未知" }}
            </template>
          </vxe-column>
          <vxe-column field="hits" title="次数" width="80" align="right" />
        </vxe-table>
      </el-card>
    </div>
  </div>
</template>

<style scoped>
.traffic-intel-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - 52px);
  padding: 16px;
  overflow-y: auto;
  box-sizing: border-box;
}
.grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  grid-template-rows: repeat(3, minmax(220px, 1fr));
  gap: 12px;
  flex: 1;
  min-height: 0;
}
.table-card { border-radius: var(--rp-radius-card); min-height: 0; }
.table-card :deep(.el-card__body) { height: calc(100% - 57px); }
</style>
