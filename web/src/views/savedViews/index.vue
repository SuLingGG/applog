<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import { deleteSavedView, getSavedViews, type SavedView } from "@/api/applog";
import { formatTimestamp } from "@/utils/time";

defineOptions({ name: "SavedViews" });

const router = useRouter();
const loading = ref(false);
const rows = ref<SavedView[]>([]);

async function load() {
  loading.value = true;
  try {
    const res = await getSavedViews();
    rows.value = res?.rows ?? [];
  } catch {
    rows.value = [];
  } finally {
    loading.value = false;
  }
}

function open(row: SavedView) {
  let query: Record<string, string> = {};
  try {
    const params = JSON.parse(row.params || "{}") as Record<string, unknown>;
    Object.entries(params).forEach(([key, value]) => {
      if (value !== undefined && value !== null && value !== "") query[key] = String(value);
    });
  } catch {
    query = {};
  }
  router.push({ path: row.path, query });
}

async function remove(row: SavedView) {
  try {
    await deleteSavedView(row.id);
    ElMessage.success("已删除");
    load();
  } catch {
    ElMessage.error("删除失败");
  }
}

onMounted(load);
</script>

<template>
  <div class="views-page">
    <div class="filter-bar">
      <span class="hint">保存的查询视图按当前登录用户隔离。</span>
      <el-button @click="load">刷新</el-button>
    </div>
    <el-card shadow="never" class="table-card">
      <vxe-table :data="rows" :loading="loading" height="100%" size="medium" show-overflow empty-text="暂无保存视图">
        <vxe-column field="name" title="名称" min-width="180" />
        <vxe-column field="path" title="页面" width="160" />
        <vxe-column field="params" title="参数" min-width="300" />
        <vxe-column field="created_at" title="保存时间" width="180">
          <template #default="{ row }">{{ formatTimestamp(row.created_at) }}</template>
        </vxe-column>
        <vxe-column title="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="open(row)">打开</el-button>
            <el-button link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </vxe-column>
      </vxe-table>
    </el-card>
  </div>
</template>

<style scoped>
.views-page { display: flex; flex-direction: column; gap: 12px; height: calc(100vh - var(--app-header-height, 52px)); overflow: hidden; padding: 16px; }
.filter-bar { display: flex; justify-content: space-between; align-items: center; padding: 12px 16px; background: var(--rp-surface); border-radius: var(--rp-radius-card); }
.hint { color: var(--app-text-secondary); font-size: 13px; }
.table-card { flex: 1; min-height: 0; }
</style>
