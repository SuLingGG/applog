<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ElMessage } from "element-plus";
import { getAdminStatus, type AdminStatus } from "@/api/admin";
import { formatBytes, formatNumber, formatTimestamp } from "@/utils/time";

const loading = ref(false);
const data = ref<AdminStatus | null>(null);

function duration(seconds?: number): string {
  const n = Math.max(0, Math.floor(seconds ?? 0));
  const d = Math.floor(n / 86400);
  const h = Math.floor((n % 86400) / 3600);
  const m = Math.floor((n % 3600) / 60);
  if (d > 0) return `${d} 天 ${h} 小时`;
  if (h > 0) return `${h} 小时 ${m} 分`;
  return `${m} 分钟`;
}

async function load() {
  loading.value = true;
  try {
    data.value = await getAdminStatus();
  } catch {
    ElMessage.error("加载系统概览失败");
    data.value = null;
  } finally {
    loading.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div v-loading="loading" class="overview">
    <div class="kpi-grid">
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">发送端</div>
        <div class="kpi-value">{{ formatNumber(data?.senders.total) }}</div>
        <div class="kpi-hint">{{ formatNumber(data?.senders.active) }} 台 24h 内有数据</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">接入错误</div>
        <div class="kpi-value">{{ formatNumber(data?.ingest.errors) }}</div>
        <div class="kpi-hint">最近批次 {{ formatTimestamp(data?.ingest.last_received_at) }}</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">数据库</div>
        <div class="kpi-value">{{ formatBytes(data?.db_size_bytes) }}</div>
        <div class="kpi-hint">流 {{ data?.retention.flow_days ?? "—" }} 天 / 快照 {{ data?.retention.snapshot_days ?? "—" }} 天</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">运行时长</div>
        <div class="kpi-value small">{{ duration(data?.uptime_seconds) }}</div>
        <div class="kpi-hint">版本 {{ data?.version ?? "—" }}</div>
      </el-card>
    </div>

    <el-card shadow="never" class="panel">
      <template #header>
        <div class="panel-head">
          <span>运行状态</span>
          <el-button link type="primary" @click="load">刷新</el-button>
        </div>
      </template>
      <el-descriptions :column="4" border>
        <el-descriptions-item label="接入延迟">{{ data?.ingest.lag_seconds ?? "—" }} s</el-descriptions-item>
        <el-descriptions-item label="Batch">{{ formatNumber(data?.ingest.batches) }}</el-descriptions-item>
        <el-descriptions-item label="用户">{{ data?.users.total ?? "—" }}（管理员 {{ data?.users.admins ?? "—" }}）</el-descriptions-item>
        <el-descriptions-item label="报表">{{ data?.reports.total ?? "—" }}（失败 {{ data?.reports.failed ?? "—" }}）</el-descriptions-item>
        <el-descriptions-item label="导出任务">{{ data?.export_jobs.total ?? "—" }}（等待 {{ data?.export_jobs.pending ?? "—" }}）</el-descriptions-item>
        <el-descriptions-item label="分区">
          <span v-for="(n, name) in data?.partitions ?? {}" :key="name" class="partition">
            {{ name }}: {{ n }}
          </span>
        </el-descriptions-item>
      </el-descriptions>
    </el-card>

    <el-card shadow="never" class="panel">
      <template #header>最近死信</template>
      <vxe-table :data="data?.ingest.recent_errors ?? []" size="small" max-height="220" empty-text="没有死信">
        <vxe-column field="received_at" title="接收时间" width="180">
          <template #default="{ row }">{{ formatTimestamp(row.received_at) }}</template>
        </vxe-column>
        <vxe-column field="sender" title="Sender" width="150" />
        <vxe-column field="type" title="类型" width="100" />
        <vxe-column field="reason" title="原因" min-width="320" />
      </vxe-table>
    </el-card>
  </div>
</template>

<style scoped>
.overview { display: flex; flex-direction: column; gap: 12px; }
.kpi-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
.kpi-card { border-radius: var(--rp-radius-card); }
.kpi-label { color: var(--app-text-secondary); font-size: 12px; }
.kpi-value { margin-top: 6px; font-size: 22px; font-weight: 600; }
.kpi-value.small { font-size: 16px; }
.kpi-hint { margin-top: 4px; color: var(--app-muted); font-size: 12px; }
.panel { border-radius: var(--rp-radius-card); }
.panel-head { display: flex; align-items: center; justify-content: space-between; }
.partition { margin-right: 10px; white-space: nowrap; }
</style>
