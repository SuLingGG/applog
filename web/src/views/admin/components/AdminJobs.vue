<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { getAdminJobs, type AdminJobs } from "@/api/admin";
import {
  deleteReport,
  downloadExportJob,
  type ExportJob,
  type ReportSchedule
} from "@/api/applog";
import { formatNumber, formatTimestamp } from "@/utils/time";

const loading = ref(false);
const data = ref<AdminJobs>({ reports: [], exports: [] });
const viewing = ref<ReportSchedule | null>(null);
const dialogVisible = ref(false);

const reportFailed = computed(
  () => data.value.reports.filter(r => r.last_status === "error" || r.last_status === "webhook_error").length
);
const exportPending = computed(
  () => data.value.exports.filter(j => j.status === "pending" || j.status === "running").length
);
const exportFailed = computed(() => data.value.exports.filter(j => j.status === "failed").length);

function reportStatus(row: ReportSchedule) {
  if (!row.last_status) return { label: "未运行", type: "info" as const };
  if (row.last_status === "ok") return { label: "正常", type: "success" as const };
  return { label: row.last_status, type: "danger" as const };
}

function exportStatus(row: ExportJob) {
  const map: Record<string, { label: string; type: "info" | "warning" | "success" | "danger" }> = {
    pending: { label: "等待", type: "info" },
    running: { label: "运行中", type: "warning" },
    done: { label: "完成", type: "success" },
    failed: { label: "失败", type: "danger" }
  };
  return map[row.status] ?? { label: row.status, type: "info" };
}

async function load() {
  loading.value = true;
  try {
    data.value = await getAdminJobs();
  } catch {
    ElMessage.error("加载任务失败");
    data.value = { reports: [], exports: [] };
  } finally {
    loading.value = false;
  }
}

function viewReport(row: ReportSchedule) {
  viewing.value = row;
  dialogVisible.value = true;
}

async function removeReport(row: ReportSchedule) {
  try {
    await ElMessageBox.confirm(`删除报表任务「${row.name}」？`, "确认删除", {
      type: "warning",
      confirmButtonText: "删除",
      cancelButtonText: "取消"
    });
  } catch {
    return;
  }
  try {
    await deleteReport(row.id);
    ElMessage.success("已删除");
    await load();
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : "删除失败");
  }
}

async function download(row: ExportJob) {
  try {
    await downloadExportJob(row);
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : "下载失败");
  }
}

onMounted(load);
</script>

<template>
  <div v-loading="loading" class="jobs">
    <div class="kpi-grid">
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">报表任务</div>
        <div class="kpi-value">{{ formatNumber(data.reports.length) }}</div>
        <div class="kpi-hint">失败 {{ reportFailed }}</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">导出任务</div>
        <div class="kpi-value">{{ formatNumber(data.exports.length) }}</div>
        <div class="kpi-hint">等待 {{ exportPending }} · 失败 {{ exportFailed }}</div>
      </el-card>
    </div>

    <el-card shadow="never" class="panel">
      <template #header>
        <div class="panel-head">
          <span>报表任务</span>
          <el-button link type="primary" @click="load">刷新</el-button>
        </div>
      </template>
      <vxe-table :data="data.reports" size="small" max-height="300" show-overflow empty-text="暂无报表任务">
        <vxe-column field="name" title="名称" min-width="160" />
        <vxe-column field="created_by" title="创建人" width="120" />
        <vxe-column field="interval_hours" title="间隔(h)" width="90" align="right" />
        <vxe-column field="last_run_at" title="最近运行" width="180">
          <template #default="{ row }">{{ formatTimestamp(row.last_run_at) }}</template>
        </vxe-column>
        <vxe-column title="状态" width="110">
          <template #default="{ row }">
            <el-tag :type="reportStatus(row).type" size="small">{{ reportStatus(row).label }}</el-tag>
          </template>
        </vxe-column>
        <vxe-column title="操作" width="150" fixed="right" align="center">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="!row.last_report" @click="viewReport(row)">查看</el-button>
            <el-button link type="danger" @click="removeReport(row)">删除</el-button>
          </template>
        </vxe-column>
      </vxe-table>
    </el-card>

    <el-card shadow="never" class="panel">
      <template #header>导出任务</template>
      <vxe-table :data="data.exports" size="small" max-height="300" show-overflow empty-text="暂无导出任务">
        <vxe-column field="created_at" title="创建时间" width="180">
          <template #default="{ row }">{{ formatTimestamp(row.created_at) }}</template>
        </vxe-column>
        <vxe-column field="created_by" title="创建人" width="120" />
        <vxe-column field="kind" title="类型" width="100" />
        <vxe-column title="状态" width="110">
          <template #default="{ row }">
            <el-tag :type="exportStatus(row).type" size="small">{{ exportStatus(row).label }}</el-tag>
          </template>
        </vxe-column>
        <vxe-column field="filename" title="文件" min-width="220" />
        <vxe-column field="error" title="错误" min-width="180" />
        <vxe-column title="操作" width="100" fixed="right" align="center">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="row.status !== 'done'" @click="download(row)">下载</el-button>
          </template>
        </vxe-column>
      </vxe-table>
    </el-card>

    <el-dialog v-model="dialogVisible" title="最近报表" width="720px">
      <pre class="report-text">{{ viewing?.last_report || "暂无内容" }}</pre>
    </el-dialog>
  </div>
</template>

<style scoped>
.jobs { display: flex; flex-direction: column; gap: 12px; }
.kpi-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
.kpi-card { border-radius: var(--rp-radius-card); }
.kpi-label { color: var(--app-text-secondary); font-size: 12px; }
.kpi-value { margin-top: 6px; font-size: 22px; font-weight: 600; }
.kpi-hint { margin-top: 4px; color: var(--app-muted); font-size: 12px; }
.panel { border-radius: var(--rp-radius-card); }
.panel-head { display: flex; align-items: center; justify-content: space-between; }
.report-text { max-height: 60vh; overflow: auto; white-space: pre-wrap; font-size: 12px; line-height: 1.6; }
</style>
