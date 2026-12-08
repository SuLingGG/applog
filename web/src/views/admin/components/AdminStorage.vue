<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { getAdminStorage, runMaintenance, type AdminStorage } from "@/api/admin";
import { formatBytes, formatNumber } from "@/utils/time";

const loading = ref(false);
const running = ref(false);
const data = ref<AdminStorage | null>(null);

const totalPartitions = computed(() =>
  Object.values(data.value?.partitions ?? {}).reduce((sum, n) => sum + n, 0)
);

async function load() {
  loading.value = true;
  try {
    data.value = await getAdminStorage();
  } catch {
    ElMessage.error("加载存储信息失败");
    data.value = null;
  } finally {
    loading.value = false;
  }
}

async function maintain() {
  try {
    await ElMessageBox.confirm(
      "将补建未来分区、删除超过保留期的分区，并清理 30 天前死信。该操作不可撤销。",
      "立即维护",
      { type: "warning", confirmButtonText: "执行", cancelButtonText: "取消" }
    );
  } catch {
    return;
  }
  running.value = true;
  try {
    await runMaintenance();
    ElMessage.success("维护完成");
    await load();
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : "维护失败");
  } finally {
    running.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div v-loading="loading" class="storage">
    <div class="kpi-grid">
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">数据库</div>
        <div class="kpi-value">{{ formatBytes(data?.db_size_bytes) }}</div>
        <div class="kpi-hint">流 {{ data?.retention.flow_days ?? "—" }} 天 / 快照 {{ data?.retention.snapshot_days ?? "—" }} 天</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">分区总数</div>
        <div class="kpi-value">{{ formatNumber(totalPartitions) }}</div>
        <div class="kpi-hint">四张事实表</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">死信</div>
        <div class="kpi-value">{{ formatNumber(data?.ingest_errors) }}</div>
        <div class="kpi-hint">维护会清理 30 天前记录</div>
      </el-card>
      <el-card shadow="never" class="kpi-card">
        <div class="kpi-label">操作</div>
        <div class="kpi-value small">手动维护</div>
        <div class="kpi-hint">
          <el-button type="primary" size="small" :loading="running" @click="maintain">立即维护</el-button>
        </div>
      </el-card>
    </div>

    <el-card shadow="never" class="panel">
      <template #header>
        <div class="panel-head">
          <span>分区范围</span>
          <el-button link type="primary" @click="load">刷新</el-button>
        </div>
      </template>
      <vxe-table :data="data?.tables ?? []" size="small" max-height="360" empty-text="暂无分区">
        <vxe-column field="table" title="表" min-width="180" />
        <vxe-column field="partitions" title="分区数" width="100" align="right" />
        <vxe-column field="oldest" title="最早分区" width="140" />
        <vxe-column field="newest" title="最新分区" width="140" />
      </vxe-table>
    </el-card>
  </div>
</template>

<style scoped>
.storage { display: flex; flex-direction: column; gap: 12px; }
.kpi-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
.kpi-card { border-radius: var(--rp-radius-card); }
.kpi-label { color: var(--app-text-secondary); font-size: 12px; }
.kpi-value { margin-top: 6px; font-size: 22px; font-weight: 600; }
.kpi-value.small { font-size: 16px; }
.kpi-hint { margin-top: 4px; color: var(--app-muted); font-size: 12px; }
.panel { border-radius: var(--rp-radius-card); }
.panel-head { display: flex; align-items: center; justify-content: space-between; }
</style>
