<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ElMessage } from "element-plus";
import { getAdminAudit, type AdminAudit } from "@/api/admin";
import { formatTimestamp } from "@/utils/time";

const loading = ref(false);
const action = ref("");
const rows = ref<AdminAudit[]>([]);

const actions = [
  { label: "全部", value: "" },
  { label: "登录", value: "login" },
  { label: "创建用户", value: "user_create" },
  { label: "更新用户", value: "user_update" },
  { label: "创建报表", value: "report_create" },
  { label: "删除报表", value: "report_delete" },
  { label: "维护", value: "maintenance" }
];

async function load() {
  loading.value = true;
  try {
    rows.value = (await getAdminAudit({ action: action.value, limit: 200 }))?.rows ?? [];
  } catch {
    ElMessage.error("加载审计日志失败");
    rows.value = [];
  } finally {
    loading.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div class="audit">
    <div class="toolbar">
      <div class="hint">记录登录、用户变更、报表删除与维护操作；不记录密码/token。</div>
      <div class="filters">
        <el-select v-model="action" size="small" style="width: 140px" @change="load">
          <el-option v-for="item in actions" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
        <el-button size="small" @click="load">刷新</el-button>
      </div>
    </div>

    <el-card shadow="never" class="table-card">
      <div class="table-fill">
        <vxe-table :data="rows" :loading="loading" height="100%" size="small" show-overflow empty-text="暂无审计记录">
          <vxe-column field="ts" title="时间" width="180">
            <template #default="{ row }">{{ formatTimestamp(row.ts) }}</template>
          </vxe-column>
          <vxe-column field="username" title="用户" width="120" />
          <vxe-column field="action" title="动作" width="140" />
          <vxe-column field="target" title="对象" min-width="150" />
          <vxe-column field="ip" title="IP" width="140" />
          <vxe-column field="result" title="结果" width="90">
            <template #default="{ row }">
              <el-tag :type="row.result === 'ok' ? 'success' : 'danger'" size="small">{{ row.result }}</el-tag>
            </template>
          </vxe-column>
          <vxe-column field="detail" title="详情" min-width="220" />
        </vxe-table>
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.audit { display: flex; flex-direction: column; gap: 12px; height: calc(100vh - 230px); min-height: 360px; }
.toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.hint { color: var(--app-muted); font-size: 12px; }
.filters { display: flex; align-items: center; gap: 8px; }
</style>
