<script setup lang="ts">
defineOptions({ name: "PageInsight" });

export interface InsightItem {
  label: string;
  value: string;
  hint?: string;
  color?: string;
}

withDefaults(
  defineProps<{
    items?: InsightItem[];
  }>(),
  { items: () => [] }
);
</script>

<template>
  <div v-if="items.length" class="insight-grid">
    <div v-for="item in items" :key="item.label" class="insight-card">
      <div class="insight-label">
        <span
          v-if="item.color"
          class="insight-dot"
          :style="{ background: item.color }"
        />
        {{ item.label }}
      </div>
      <div class="insight-value">{{ item.value }}</div>
      <div v-if="item.hint" class="insight-hint">{{ item.hint }}</div>
    </div>
  </div>
</template>

<style scoped>
.insight-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.insight-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 92px;
  padding: 10px 12px;
  background: var(--rp-surface);
  border: 1px solid var(--rp-line);
  border-radius: var(--rp-radius-card);
}

.insight-label {
  display: flex;
  gap: 6px;
  align-items: center;
  overflow: hidden;
  font-size: 10.5px;
  color: var(--rp-subtle);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.insight-dot {
  flex: 0 0 auto;
  width: 5px;
  height: 5px;
  border-radius: 999px;
}

.insight-value {
  margin-top: 5px;
  overflow: hidden;
  font-size: 19px;
  font-weight: 650;
  line-height: 1.2;
  color: var(--rp-text);
  text-overflow: ellipsis;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}

.insight-hint {
  margin-top: 3px;
  overflow: hidden;
  font-size: 10px;
  color: var(--rp-subtle);
  text-overflow: ellipsis;
  white-space: nowrap;
}


@media (width <= 1100px) {
  .insight-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (width <= 640px) {
  .insight-grid {
    grid-template-columns: 1fr;
  }
}
</style>
