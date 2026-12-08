<script setup lang="ts">
defineOptions({ name: "PageInsight" });

export interface InsightSegment {
  label: string;
  value: number;
  color: string;
}

export interface InsightItem {
  label: string;
  value: string;
  hint?: string;
  color?: string;
  progress?: number;
  segments?: InsightSegment[];
}

withDefaults(
  defineProps<{
    items?: InsightItem[];
  }>(),
  { items: () => [] }
);

function pct(value: number, total: number): string {
  return `${total ? ((value / total) * 100).toFixed(0) : 0}%`;
}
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

      <div class="insight-visual">
        <div v-if="item.segments?.length || item.progress !== undefined" class="insight-meter">
        <template v-if="item.segments?.length">
          <span
            v-for="segment in item.segments"
            :key="segment.label"
            :style="{
              width: pct(
                segment.value,
                item.segments.reduce((sum, s) => sum + s.value, 0)
              ),
              background: segment.color
            }"
            :title="`${segment.label} ${pct(segment.value, item.segments.reduce((sum, s) => sum + s.value, 0))}`"
          />
        </template>
        <span
          v-else-if="item.progress !== undefined"
          :style="{
            width: `${Math.max(0, Math.min(100, item.progress))}%`,
            background: item.color || 'var(--rp-c1)'
          }"
        />
        </div>
      </div>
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

.insight-visual {
  height: 4px;
  margin-top: auto;
  overflow: hidden;
  background: var(--rp-hl-low);
  border-radius: 999px;
}

.insight-meter {
  display: flex;
  gap: 2px;
  height: 4px;
  overflow: hidden;
  border-radius: 999px;
}

.insight-meter span {
  display: block;
  min-width: 3px;
  height: 4px;
  border-radius: 999px;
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
