<script setup lang="ts">
import { useRoute } from "vue-router";
import { emitter } from "@/utils/mitt";
import { useNav } from "@/layout/hooks/useNav";
import { responsiveStorageNameSpace } from "@/config";
import { storageLocal, isAllEmpty } from "@pureadmin/utils";
import { findRouteByPath, getParentPaths } from "@/router/utils";
import { usePermissionStoreHook } from "@/store/modules/permission";
import { ref, computed, watch, onMounted, onBeforeUnmount } from "vue";
import LaySidebarLogo from "../lay-sidebar/components/SidebarLogo.vue";
import LaySidebarItem from "../lay-sidebar/components/SidebarItem.vue";

const route = useRoute();
const showLogo = ref(
  storageLocal().getItem<StorageConfigs>(
    `${responsiveStorageNameSpace()}configure`
  )?.showLogo ?? true
);

const {
  device,
  pureApp,
  isCollapse,
  tooltipEffect,
  menuSelect,
  toggleSideBar
} = useNav();

const subMenuData = ref([]);

const menuData = computed(() => {
  return pureApp.layout === "mix" && device.value !== "mobile"
    ? subMenuData.value
    : usePermissionStoreHook().wholeMenus;
});

const SIDEBAR_MIN = 200;
const SIDEBAR_MAX = 360;
const SIDEBAR_KEY = "applog-sidebar-width";

function readSidebarWidth() {
  const value = Number(localStorage.getItem(SIDEBAR_KEY));
  return value >= SIDEBAR_MIN && value <= SIDEBAR_MAX ? value : 210;
}

function applySidebarWidth(width: number) {
  const next = Math.min(SIDEBAR_MAX, Math.max(SIDEBAR_MIN, width));
  document.documentElement.style.setProperty("--app-sidebar-width", `${next}px`);
  return next;
}

const sidebarWidth = ref(readSidebarWidth());
applySidebarWidth(sidebarWidth.value);

function startEdge(event: PointerEvent) {
  if (device.value === "mobile" || !pureApp.sidebar.opened) return;
  event.preventDefault();
  const startX = event.clientX;
  const startWidth = sidebarWidth.value;
  const target = event.currentTarget as HTMLElement;
  let moved = false;
  target.classList.add("dragging");
  document.documentElement.classList.add("sidebar-resizing");
  document.body.style.cursor = "col-resize";
  document.body.style.userSelect = "none";

  const onMove = (e: PointerEvent) => {
    if (Math.abs(e.clientX - startX) > 3) moved = true;
    if (moved) {
      sidebarWidth.value = applySidebarWidth(startWidth + e.clientX - startX);
    }
  };
  const onUp = () => {
    target.classList.remove("dragging");
    document.documentElement.classList.remove("sidebar-resizing");
    document.body.style.cursor = "";
    document.body.style.userSelect = "";
    window.removeEventListener("pointermove", onMove);
    window.removeEventListener("pointerup", onUp);
    if (moved) {
      localStorage.setItem(SIDEBAR_KEY, String(sidebarWidth.value));
    } else {
      toggleSideBar();
    }
  };
  window.addEventListener("pointermove", onMove);
  window.addEventListener("pointerup", onUp, { once: true });
}

const loading = computed(() =>
  pureApp.layout === "mix" ? false : menuData.value.length === 0 ? true : false
);

const defaultActive = computed(() =>
  !isAllEmpty(route.meta?.activePath) ? route.meta.activePath : route.path
);

function getSubMenuData() {
  let path = "";
  path = defaultActive.value;
  subMenuData.value = [];
  // path的上级路由组成的数组
  const parentPathArr = getParentPaths(
    path,
    usePermissionStoreHook().wholeMenus
  );
  // 当前路由的父级路由信息
  const parenetRoute = findRouteByPath(
    parentPathArr[0] || path,
    usePermissionStoreHook().wholeMenus
  );
  if (!parenetRoute?.children) return;
  subMenuData.value = parenetRoute?.children;
}

watch(
  () => [route.path, usePermissionStoreHook().wholeMenus],
  () => {
    if (route.path.includes("/redirect")) return;
    getSubMenuData();
    menuSelect(route.path);
  }
);

onMounted(() => {
  getSubMenuData();

  emitter.on("logoChange", key => {
    showLogo.value = key;
  });
});

onBeforeUnmount(() => {
  // 解绑`logoChange`公共事件，防止多次触发
  emitter.off("logoChange");
});
</script>

<template>
  <div
    v-loading="loading"
    :class="['sidebar-container', showLogo ? 'has-logo' : 'no-logo']"
  >
    <LaySidebarLogo v-if="showLogo" :collapse="isCollapse" />
    <el-scrollbar
      wrap-class="scrollbar-wrapper"
      :class="[device === 'mobile' ? 'mobile' : 'pc']"
    >
      <el-menu
        unique-opened
        mode="vertical"
        popper-class="pure-scrollbar"
        class="outer-most select-none"
        :collapse="isCollapse"
        :collapse-transition="false"
        :popper-effect="tooltipEffect"
        :default-active="defaultActive"
      >
        <LaySidebarItem
          v-for="routes in menuData"
          :key="routes.path"
          :item="routes"
          :base-path="routes.path"
          class="outer-most select-none"
        />
      </el-menu>
    </el-scrollbar>
    <div
      v-if="device !== 'mobile'"
      class="sidebar-resizer"
      title="拖动调整宽度，点击折叠侧边栏"
      @pointerdown="startEdge"
    >
      <svg class="edge-arrow" viewBox="0 0 8 12" aria-hidden="true">
        <path
          d="M6.2 1.6 L1.8 6 L6.2 10.4 Z"
          fill="currentColor"
          stroke="currentColor"
          stroke-width="1.4"
          stroke-linejoin="round"
        />
      </svg>
    </div>
  </div>

  <button
    v-if="device !== 'mobile' && !pureApp.sidebar.opened"
    class="sidebar-expand-handle"
    type="button"
    title="展开侧边栏"
    @click="toggleSideBar"
  >
    <svg class="edge-arrow is-right" viewBox="0 0 8 12" aria-hidden="true">
      <path
        d="M6.2 1.6 L1.8 6 L6.2 10.4 Z"
        fill="currentColor"
        stroke="currentColor"
        stroke-width="1.4"
        stroke-linejoin="round"
      />
    </svg>
  </button>
</template>

<style scoped>
:deep(.el-loading-mask) {
  opacity: 0.45;
}

.edge-arrow {
  width: 7px;
  height: 11px;
  color: #8c8c8c;
  opacity: 0;
  transition: opacity 0.15s ease;
}

.sidebar-resizer:hover .edge-arrow,
.sidebar-resizer.dragging .edge-arrow {
  opacity: 1;
}

.sidebar-expand-handle {
  position: fixed;
  top: 50%;
  left: 0;
  z-index: 1004;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 10px;
  height: 40px;
  padding: 0;
  color: #8c8c8c;
  cursor: pointer;
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-left: 0;
  border-radius: 0 8px 8px 0;
  box-shadow: 0 2px 6px rgb(0 0 0 / 6%);
  transform: translateY(-50%);
  transition: width 0.15s ease, background 0.15s ease, color 0.15s ease;
}

.sidebar-expand-handle:hover {
  width: 14px;
  color: var(--app-primary);
  background: var(--app-primary-soft);
}

.sidebar-expand-handle .edge-arrow {
  opacity: 1;
}

.edge-arrow.is-right {
  transform: rotate(180deg);
}
</style>
