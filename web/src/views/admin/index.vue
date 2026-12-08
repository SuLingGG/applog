<script setup lang="ts">
import { ref } from "vue";
import AdminOverview from "./components/AdminOverview.vue";
import AdminUsers from "./components/AdminUsers.vue";
import AdminSources from "./components/AdminSources.vue";
import AdminJobs from "./components/AdminJobs.vue";
import AdminStorage from "./components/AdminStorage.vue";
import AdminAudit from "./components/AdminAudit.vue";

defineOptions({ name: "Admin" });

const tab = ref("overview");
</script>

<template>
  <div class="admin-page">
    <div class="admin-head">
      <div>
        <h2 class="admin-title">系统管理</h2>
        <p class="admin-subtitle">用户、数据源、任务与运行状态。仅管理员可见。</p>
      </div>
    </div>

    <el-tabs v-model="tab" class="admin-tabs">
      <el-tab-pane lazy label="概览" name="overview">
        <AdminOverview />
      </el-tab-pane>
      <el-tab-pane lazy label="用户与权限" name="users">
        <AdminUsers />
      </el-tab-pane>
      <el-tab-pane lazy label="接入与数据源" name="sources">
        <AdminSources />
      </el-tab-pane>
      <el-tab-pane lazy label="任务中心" name="jobs">
        <AdminJobs />
      </el-tab-pane>
      <el-tab-pane lazy label="存储与保留" name="storage">
        <AdminStorage />
      </el-tab-pane>
      <el-tab-pane lazy label="审计日志" name="audit">
        <AdminAudit />
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<style scoped>
.admin-page {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: calc(100vh - 56px);
  padding: 16px;
  overflow: auto;
}

.admin-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
}

.admin-title {
  margin: 0;
  font-size: 22px;
  font-weight: 650;
  color: var(--app-text);
}

.admin-subtitle {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--app-muted);
}

.admin-tabs {
  min-height: 0;
}

.admin-tabs :deep(.el-tabs__header) {
  margin-bottom: 12px;
}

.admin-tabs :deep(.el-tabs__content) {
  overflow: visible;
}
</style>
