<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, shallowRef, watch } from "vue";
import echarts from "@/plugins/echarts";
import type { EChartsCoreOption } from "echarts/core";

defineOptions({ name: "ReChart" });

const props = withDefaults(
  defineProps<{
    option: EChartsCoreOption;
    height?: string;
    loading?: boolean;
  }>(),
  {
    height: "320px",
    loading: false
  }
);

const chartRef = ref<HTMLDivElement>();
const chart = shallowRef<ReturnType<typeof echarts.init> | null>(null);
let observer: ResizeObserver | null = null;

function render() {
  if (!chart.value) return;
  chart.value.setOption(props.option ?? {}, true);
}

function syncLoading() {
  if (!chart.value) return;
  if (props.loading) chart.value.showLoading("default", { text: "加载中..." });
  else chart.value.hideLoading();
}

onMounted(() => {
  if (!chartRef.value) return;
  chart.value = echarts.init(chartRef.value);
  render();
  syncLoading();
  observer = new ResizeObserver(() => chart.value?.resize());
  observer.observe(chartRef.value);
});

watch(
  () => props.option,
  () => render(),
  { deep: true }
);

watch(
  () => props.loading,
  () => syncLoading()
);

onBeforeUnmount(() => {
  observer?.disconnect();
  observer = null;
  chart.value?.dispose();
  chart.value = null;
});
</script>

<template>
  <div ref="chartRef" class="re-chart" :style="{ height }"></div>
</template>

<style scoped>
.re-chart {
  width: 100%;
}
</style>
