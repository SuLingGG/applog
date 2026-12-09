<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import { createReport, deleteReport, getReports, type ReportSchedule } from "@/api/applog";
import { formatTimestamp } from "@/utils/time";

defineOptions({ name: "Reports" });

const loading = ref(false);
const saving = ref(false);
const rows = ref<ReportSchedule[]>([]);
const form = reactive({ name: "", interval_hours: 24, webhook: "" });
const viewing = ref<ReportSchedule | null>(null);
const dialogVisible = ref(false);

async function load() {
  loading.value = true;
  try {
    const res = await getReports();
    rows.value = res?.rows ?? [];
  } catch {
    rows.value = [];
  } finally {
    loading.value = false;
  }
}

async function add() {
  if (!form.name.trim()) {
    ElMessage.warning("请填写报表名称");
    return;
  }
  saving.value = true;
  try {
    await createReport(form.name.trim(), Number(form.interval_hours) || 24, form.webhook.trim());
    ElMessage.success("已创建定时报表");
    form.name = "";
    form.webhook = "";
    form.interval_hours = 24;
    load();
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : "创建失败");
  } finally {
    saving.value = false;
  }
}

async function remove(row: ReportSchedule) {
  try {
    await deleteReport(row.id);
    load();
  } catch {
    ElMessage.error("删除失败");
  }
}

onMounted(load);
</script>

<template>
  <div class="reports-page">
    <el-card shadow="never" class="create-card">
      <div class="create-row">
        <el-input v-model="form.name" placeholder="报表名称，如：每日流量摘要" style="width: 240px" />
        <el-input-number v-model="form.interval_hours" :min="1" :max="720" controls-position="right" />
        <span class="unit">小时</span>
        <el-input v-model="form.webhook" placeholder="Webhook URL（可选）" style="width: 320px" />
        <el-button type="primary" :loading="saving" @click="add">创建</el-button>
        <el-button @click="load">刷新</el-button>
      </div>
      <div class="hint">调度器每分钟检查到期任务，生成最近 24 小时摘要；配置 webhook 时 POST JSON。</div>
    </el-card>

    <el-card shadow="never" class="table-card">
      <vxe-table :data="rows" :loading="loading" height="100%" size="medium" show-overflow empty-text="暂无定时报表">
        <vxe-column field="name" title="名称" min-width="180" />
        <vxe-column field="interval_hours" title="间隔(小时)" width="110" align="right" />
        <vxe-column field="webhook" title="Webhook" min-width="240" />
        <vxe-column field="last_run_at" title="最近运行" width="180">
          <template #default="{ row }">{{ formatTimestamp(row.last_run_at) }}</template>
        </vxe-column>
        <vxe-column field="last_status" title="状态" width="120">
          <template #default="{ row }">
            <el-tag v-if="row.last_status" :type="row.last_status === 'ok' ? 'success' : 'warning'" size="small">{{ row.last_status }}</el-tag>
            <span v-else>—</span>
          </template>
        </vxe-column>
        <vxe-column title="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" :disabled="!row.last_report" @click="viewing = row; dialogVisible = true">查看</el-button>
            <el-button link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </vxe-column>
      </vxe-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="viewing?.name || '报表'" width="720px">
      <pre class="report-text">{{ viewing?.last_report }}</pre>
    </el-dialog>
  </div>
</template>

<style scoped>
.reports-page { display: flex; flex-direction: column; gap: 12px; height: calc(100vh - var(--app-header-height, 52px)); overflow: hidden; padding: 16px; }
.create-card { border-radius: var(--rp-radius-card); }
.create-row { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.unit { color: var(--app-text-secondary); font-size: 13px; }
.hint { margin-top: 8px; color: var(--app-text-secondary); font-size: 12px; }
.table-card { flex: 1; min-height: 0; }
.report-text { white-space: pre-wrap; font-size: 12px; line-height: 1.6; }
</style>
