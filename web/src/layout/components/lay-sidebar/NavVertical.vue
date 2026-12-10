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
const appVersion = __APP_INFO__.pkg.version;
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

/** Doona 式业务分组；仅按路径编组，权限过滤仍由 wholeMenus 决定。 */
const NAV_GROUPS = [
  {
    key: "overview",
    title: "活动与总览",
    icon: "ep/odometer",
    paths: ["/dashboard", "/experience"]
  },
  {
    key: "traffic",
    title: "流量观测",
    icon: "ep/trend-charts",
    paths: ["/top", "/sessions", "/session-structure", "/peer-structure", "/traffic-intel", "/traffic"]
  },
  {
    key: "domain-device",
    title: "域名与设备",
    icon: "ep/monitor",
    paths: ["/domain-intel", "/dns", "/dns-analysis", "/identification", "/devices", "/device-concurrency", "/behavior", "/assets"]
  },
  {
    key: "governance",
    title: "治理与系统",
    icon: "ep/setting",
    paths: ["/anomalies", "/reports", "/export-jobs", "/saved-views", "/quality"]
  }
];

const GROUP_STATE_KEY = "applog-nav-groups";

function readGroupState(): Record<string, boolean> {
  try {
    return JSON.parse(localStorage.getItem(GROUP_STATE_KEY) || "{}");
  } catch {
    return {};
  }
}

const groupState = ref<Record<string, boolean>>(readGroupState());

function flatMenus(list: any[] = []): any[] {
  const out: any[] = [];
  list.forEach(item => {
    out.push(item);
    if (item.children?.length) out.push(...flatMenus(item.children));
  });
  return out;
}

const groupedMenus = computed(() => {
  if (pureApp.layout === "mix" && device.value !== "mobile") return [];
  const byPath = new Map(
    flatMenus(usePermissionStoreHook().wholeMenus).map(item => [
      item.path,
      item
    ])
  );
  return NAV_GROUPS.map(group => ({
    ...group,
    items: group.paths.map(path => byPath.get(path)).filter(Boolean)
  })).filter(group => group.items.length > 0);
});

function isGroupOpen(key: string): boolean {
  return isCollapse.value || groupState.value[key] !== false;
}

function toggleGroup(key: string) {
  groupState.value = {
    ...groupState.value,
    [key]: !isGroupOpen(key)
  };
  localStorage.setItem(GROUP_STATE_KEY, JSON.stringify(groupState.value));
}



const SIDEBAR_MIN = 210;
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

const activeGroupKey = computed(
  () =>
    groupedMenus.value.find(group =>
      group.items.some(
        item => item.path === route.path || item.path === defaultActive.value
      )
    )?.key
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
    if (device.value === "mobile" && pureApp.sidebar.opened) {
      pureApp.toggleSideBar(false, "resize");
    }
    const key = activeGroupKey.value;
    if (key && groupState.value[key] === false) {
      groupState.value = { ...groupState.value, [key]: true };
    }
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
    <button
      v-if="device === 'mobile' && pureApp.sidebar.opened"
      type="button"
      class="mobile-sidebar-close"
      aria-label="收起侧边栏"
      @click="toggleSideBar"
    >
      <svg viewBox="0 0 16 16" aria-hidden="true">
        <path d="M3.5 3.5 12.5 12.5M12.5 3.5 3.5 12.5" />
      </svg>
    </button>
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
        <template v-if="groupedMenus.length">
          <div
            v-for="group in groupedMenus"
            :key="group.key"
            class="nav-group"
          >
            <button
              v-if="!isCollapse"
              type="button"
              class="nav-group__title"
              :aria-expanded="isGroupOpen(group.key)"
              @click="toggleGroup(group.key)"
            >
              <span class="nav-group__label">
                <IconifyIconOffline :icon="group.icon" class="nav-group__icon" />
                <span>{{ group.title }}</span>
              </span>
              <svg
                class="nav-group__arrow"
                :class="{ 'is-open': isGroupOpen(group.key) }"
                viewBox="0 0 12 12"
                aria-hidden="true"
              >
                <path
                  d="M3 4.5 6 7.5 9 4.5"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="1.4"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                />
              </svg>
            </button>
            <div v-show="isGroupOpen(group.key)" class="nav-group__items">
              <LaySidebarItem
                v-for="routes in group.items"
                :key="routes.path"
                :item="routes"
                :base-path="routes.path"
                class="outer-most select-none"
              />
            </div>
          </div>
        </template>
        <template v-else>
          <LaySidebarItem
            v-for="routes in menuData"
            :key="routes.path"
            :item="routes"
            :base-path="routes.path"
            class="outer-most select-none"
          />
        </template>
      </el-menu>
    </el-scrollbar>
    <div v-if="!isCollapse" class="sidebar-foot">
      <span class="sidebar-foot__dot" />
      <div class="sidebar-foot__copy">
        <span class="sidebar-foot__title">applog 在线</span>
        <span class="sidebar-foot__meta">v{{ appVersion }}</span>
      </div>
    </div>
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
.nav-group {
  padding: 0 8px;
}

.nav-group + .nav-group {
  margin-top: 2px;
}

.nav-group__title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  height: 28px;
  padding: 0 10px;
  margin: 8px 0 2px;
  color: var(--rp-subtle);
  text-align: left;
  cursor: pointer;
  background: transparent;
  border: 0;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;
}

.nav-group__title:hover {
  color: var(--rp-text);
}

.nav-group__label {
  display: flex;
  gap: 8px;
  align-items: center;
  min-width: 0;
}

.nav-group__icon {
  flex: 0 0 auto;
  width: 13px;
  height: 13px;
  color: currentColor;
}

.mobile-sidebar-close {
  position: absolute;
  top: 12px;
  right: 12px;
  z-index: 2003;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  padding: 0;
  color: var(--rp-subtle);
  cursor: pointer;
  background: var(--rp-overlay);
  border: 0;
  border-radius: 50%;
}

.mobile-sidebar-close:hover {
  color: var(--rp-text);
  background: var(--rp-hl-low);
}

.mobile-sidebar-close svg {
  width: 13px;
  height: 13px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
}

.nav-group__arrow {
  width: 12px;
  height: 12px;
  transition: transform 0.18s ease;
}

.nav-group__arrow.is-open {
  transform: rotate(180deg);
}

.nav-group__items :deep(.el-menu-item),
.nav-group__items :deep(.el-sub-menu__title) {
  height: 34px !important;
  margin: 1px 0;
  border-radius: 6px;
}

.sidebar-foot {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 8px;
  height: 46px;
  padding: 0 16px;
  margin: 4px 8px 8px;
  border-top: 1px solid var(--rp-line);
}

.sidebar-foot__dot {
  width: 6px;
  height: 6px;
  background: var(--rp-foam);
  border-radius: 999px;
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--rp-foam) 16%, transparent);
}

.sidebar-foot__copy {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.sidebar-foot__title {
  font-size: 11px;
  color: var(--rp-text);
}

.sidebar-foot__meta {
  font-size: 10px;
  color: var(--rp-subtle);
}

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
