<script setup lang="ts">
import { ref, watch } from "vue";
import {
  TIME_PRESETS,
  type TimePreset,
  presetRange,
  customRange
} from "@/utils/time";

defineOptions({ name: "TimeRange" });

const props = withDefaults(
  defineProps<{
    modelValue?: TimePreset;
    defaultPreset?: TimePreset;
    initialRange?: { from: string; to: string };
  }>(),
  {
    modelValue: "24h",
    defaultPreset: "24h",
    initialRange: undefined
  }
);

const emit = defineEmits<{
  "update:modelValue": [value: TimePreset];
  change: [payload: { preset: TimePreset; from: string; to: string }];
}>();

const preset = ref<TimePreset>(
  props.initialRange ? "custom" : props.modelValue || props.defaultPreset
);
const customValue = ref<[Date, Date] | null>(
  props.initialRange
    ? [new Date(props.initialRange.from), new Date(props.initialRange.to)]
    : [new Date(Date.now() - 24 * 60 * 60 * 1000), new Date()]
);

function emitRange(value: TimePreset, showCustom = false) {
  if (value === "custom") {
    if (!customValue.value) return;
    const [from, to] = customValue.value;
    emit("update:modelValue", value);
    emit("change", { preset: value, ...customRange(from, to) });
    return;
  }
  emit("update:modelValue", value);
  emit("change", { preset: value, ...presetRange(value) });
  if (showCustom) customValue.value = customValue.value ?? null;
}

function handlePreset(value: TimePreset) {
  preset.value = value;
  emitRange(value);
}

function handleCustom(value: [Date, Date] | null) {
  if (!value || value.length !== 2) return;
  customValue.value = value;
  emitRange("custom");
}

watch(
  () => props.modelValue,
  value => {
    if (value && value !== preset.value) preset.value = value;
  }
);
</script>

<template>
  <div class="time-range">
    <el-radio-group
      :model-value="preset"
      size="default"
      @change="handlePreset($event as TimePreset)"
    >
      <el-radio-button
        v-for="item in TIME_PRESETS"
        :key="item.value"
        :value="item.value"
      >
        {{ item.label }}
      </el-radio-button>
    </el-radio-group>
    <el-date-picker
      v-if="preset === 'custom'"
      v-model="customValue"
      class="time-range-picker"
      type="datetimerange"
      range-separator="至"
      start-placeholder="开始时间"
      end-placeholder="结束时间"
      :clearable="false"
      unlink-panels
      @change="handleCustom($event as [Date, Date] | null)"
    />
  </div>
</template>

<style scoped>
.time-range {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
}

.time-range-picker {
  width: 360px;
  max-width: 100%;
}
</style>
