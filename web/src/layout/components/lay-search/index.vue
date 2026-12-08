<script setup lang="ts">
import { onKeyStroke } from "@vueuse/core";
import { useBoolean } from "../../hooks/useBoolean";
import SearchModal from "./components/SearchModal.vue";

const { bool: show, toggle } = useBoolean();
function handleSearch() {
  toggle();
}

onKeyStroke(["k", "K"], event => {
  if (event.ctrlKey || event.metaKey) {
    event.preventDefault();
    toggle();
  }
});
</script>

<template>
  <div class="command-search-wrap">
    <button
      type="button"
      class="command-search"
      aria-label="全局搜索"
      @click="handleSearch"
    >
      <IconifyIconOffline icon="ri/search-line" class="command-search__icon" />
      <span class="command-search__placeholder">搜索页面、设备、域名…</span>
      <kbd class="command-search__kbd">Ctrl K</kbd>
    </button>
    <SearchModal v-model:value="show" />
  </div>
</template>
<style scoped>
.command-search-wrap {
  width: 100%;
}

.command-search {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  height: 32px;
  padding: 0 10px 0 12px;
  color: var(--rp-subtle);
  cursor: pointer;
  background: var(--rp-overlay);
  border: 1px solid var(--rp-line);
  border-radius: 999px;
  transition:
    border-color 0.15s ease,
    background 0.15s ease;
}

.command-search:hover {
  color: var(--rp-text);
  background: var(--rp-hl-low);
  border-color: var(--rp-hl-high);
}

.command-search__icon {
  flex: 0 0 auto;
  width: 15px;
  height: 15px;
}

.command-search__placeholder {
  flex: 1;
  overflow: hidden;
  font-size: 12px;
  text-align: left;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.command-search__kbd {
  flex: 0 0 auto;
  padding: 2px 6px;
  color: var(--rp-subtle);
  background: var(--rp-surface);
  border: 1px solid var(--rp-line);
  border-radius: 4px;
  font-family: var(--rp-font-mono);
  font-size: 10px;
  line-height: 1.2;
}
</style>
