<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ElMessage } from "element-plus";
import {
  downloadExportJob,
  getExportJobs,
  type ExportJob
} from "@/api/applog";
import { formatTimestamp } from "@/utils/time";

defineOptions({ name: "ExportJobs" });

const loading = ref(false);
const rows = ref<ExportJob[]>([]);
const downloading = ref<number | null>(null);

const statusMap: Record<string, { label: string; type: "info" | "warning" | "success" | "danger" }> = {
  pending: { label: "排队", type: "info" },
  running: { label: "生成中", type: "warning" },
  done: { label: "完成", type: "success" },
  failed: { label: "失败", type: "danger" }
};

async function load() {
  loading.value = true;
  try {
    const res = await getExportJobs(100);
    rows.value = res?.rows ?? [];
  } catch {
    rows.value = [];
  } finally {
    loading.value = false;
  }
}

async function download(row: ExportJob) {
  downloading.value = row.id;
  try {
    await downloadExportJob(row);
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : "下载失败");
  } finally {
    downloading.value = null;
  }
}

onMounted(load);
</script>

<template>
  <div class="export-page">
    <div class="filter-bar">
      <span class="hint">后台导出任务保留在服务端，生成完成后可重复下载。</span>
      <el-button type="primary" @click="load">刷新</el-button>
    </div>
    <el-card shadow="never" class="table-card">
      <vxe-table
        :data="rows"
        :loading="loading"
        height="100%"
        size="medium"
        show-overflow
        empty-text="暂无后台导出任务"
      >
        <vxe-column field="id" title="#" width="80" />
        <vxe-column field="kind" title="类型" width="120">
          <template #default="{ row }">
            {{ row.kind === "top" ? "Top 排名" : row.kind === "sessions" ? "会话" : "DNS" }}
          </template>
        </vxe-column>
        <vxe-column field="status" title="状态" width="110">
          <template #default="{ row }">
            <el-tag :type="statusMap[row.status]?.type ?? 'info'" size="small">
              {{ statusMap[row.status]?.label ?? row.status }}
            </el-tag>
          </template>
        </vxe-column>
        <vxe-column field="created_by" title="创建人" width="130" />
        <vxe-column field="created_at" title="创建时间" width="190">
          <template #default="{ row }">{{ formatTimestamp(row.created_at) }}</template>
        </vxe-column>
        <vxe-column field="filename" title="文件" min-width="220" />
        <vxe-column field="error" title="错误" min-width="200" />
        <vxe-column title="操作" width="120" fixed="right" align="center">
          <template #default="{ row }">
            <el-button
              link
              type="primary"
              :disabled="row.status !== 'done'"
              :loading="downloading === row.id"
              @click="download(row)"
            >
              下载
            </el-button>
          </template>
        </vxe-column>
      </vxe-table>
    </el-card>
  </div>
</template>

<style scoped>
.export-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - var(--app-header-height, 52px));
  overflow: hidden;
  padding: 16px;
}
.filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  background: var(--rp-surface);
  border-radius: var(--rp-radius-card);
}
.hint {
  color: var(--app-text-secondary);
  font-size: 13px;
}
.table-card {
  flex: 1;
  min-height: 0;
}
</style>
