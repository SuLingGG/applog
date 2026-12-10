<script setup lang="ts">
import { ref } from "vue";
import { ArrowDown, ArrowUp, Refresh, Search } from "@element-plus/icons-vue";
import TimeRange from "@/components/TimeRange/index.vue";
import { presetRange, resolveTimeRange, type TimePreset } from "@/utils/time";

defineOptions({ name: "QueryForm" });

const props = withDefaults(
  defineProps<{
    loading?: boolean;
    defaultPreset?: TimePreset;
    showTimeRange?: boolean;
    initialRange?: { from: string; to: string };
  }>(),
  {
    loading: false,
    defaultPreset: "24h",
    showTimeRange: true,
    initialRange: undefined
  }
);

const emit = defineEmits<{
  search: [payload: { from: string; to: string }];
  reset: [payload: { from: string; to: string }];
}>();

const collapsed = ref(false);
const preset = ref<TimePreset>(
  props.initialRange ? "custom" : props.defaultPreset
);
const range = ref(
  props.initialRange
    ? { from: props.initialRange.from, to: props.initialRange.to }
    : presetRange(props.defaultPreset)
);

function handleRange(payload: { preset: TimePreset; from: string; to: string }) {
  range.value = { from: payload.from, to: payload.to };
  preset.value = payload.preset;
}

function handleSearch() {
  // 快捷范围每次点击查询都以“现在”为终点重新计算，避免连续查询固定窗口。
  range.value = resolveTimeRange(preset.value, range.value);
  emit("search", { ...range.value });
}

function handleReset() {
  preset.value = "24h";
  range.value = presetRange("24h");
  emit("reset", { ...range.value });
}
</script>

<template>
  <div class="query-form">
    <el-form class="query-form-body" :inline="true" @submit.prevent>
      <el-form-item v-if="showTimeRange" label="时间范围" class="time-item">
        <TimeRange
          v-model="preset"
          :default-preset="defaultPreset"
          :initial-range="initialRange"
          @change="handleRange"
        />
      </el-form-item>
      <template v-if="!collapsed">
        <slot />
      </template>
      <el-form-item class="action-item">
        <el-button type="primary" :loading="loading" @click="handleSearch">
          <el-icon><Search /></el-icon>
          查询
        </el-button>
        <el-button :disabled="loading" @click="handleReset">
          <el-icon><Refresh /></el-icon>
          重置
        </el-button>
        <el-button link type="primary" @click="collapsed = !collapsed">
          <el-icon>
            <ArrowUp v-if="!collapsed" />
            <ArrowDown v-else />
          </el-icon>
          {{ collapsed ? "展开" : "收起" }}
        </el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<style scoped>
.query-form {
  padding: 10px 12px 0;
  margin-bottom: 0;
  background: var(--rp-surface);
  border: 1px solid var(--rp-line);
  border-radius: var(--rp-radius-card);
  box-shadow: none;
}

.query-form-body {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
}

.query-form-body :deep(.el-form-item) {
  margin-right: 8px;
  margin-bottom: 8px;
}

.query-form-body :deep(.el-form-item__label) {
  padding-right: 6px;
  font-size: 12px;
  color: var(--rp-subtle);
}

.query-form-body :deep(.el-button) {
  height: 30px;
  padding: 0 10px;
  font-size: 12px;
}

.time-item {
  flex: 0 0 auto;
}

.action-item {
  margin-left: auto;
}

@media (width <= 768px) {
  .action-item {
    margin-left: 0;
  }
}
</style>
