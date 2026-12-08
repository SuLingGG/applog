import { computed, ref } from "vue";

/** 全局主题版本：html.dark 变化时触发所有图表重新取色。 */
const isDark = ref(false);
let observer: MutationObserver | null = null;

function sync() {
  if (typeof document !== "undefined") {
    isDark.value = document.documentElement.classList.contains("dark");
  }
}

if (typeof document !== "undefined" && !observer) {
  sync();
  observer = new MutationObserver(sync);
  observer.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ["class"]
  });
}

function cssVar(name: string, fallback: string): string {
  if (typeof document === "undefined") return fallback;
  const value = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  return value || fallback;
}

export function useChartTheme() {
  const palette = computed(() => {
    // 依赖 isDark 使切换主题时重新读取 CSS 变量
    void isDark.value;
    return Array.from({ length: 8 }, (_, i) =>
      cssVar(`--rp-c${i + 1}`, "#4080ff")
    );
  });

  const text = computed(() => {
    void isDark.value;
    return cssVar("--rp-subtle", "#86909c");
  });

  const axisLine = computed(() => {
    void isDark.value;
    return cssVar("--rp-line", "#e5e6eb");
  });

  const splitLine = computed(() => {
    void isDark.value;
    return cssVar("--rp-line", "#e5e6eb");
  });

  const surface = computed(() => {
    void isDark.value;
    return cssVar("--rp-surface", "#ffffff");
  });

  const onColor = computed(() => {
    void isDark.value;
    return cssVar("--rp-on-color", "#ffffff");
  });

  const tooltip = computed(() => ({
    backgroundColor: cssVar("--rp-surface", "#ffffff"),
    borderColor: cssVar("--rp-line", "#e5e6eb"),
    borderWidth: 1,
    textStyle: { color: cssVar("--rp-text", "#1d2129"), fontSize: 12 },
    extraCssText: "box-shadow: 0 6px 16px rgba(0,0,0,.12); border-radius: 8px;"
  }));

  const legend = computed(() => ({
    icon: "circle",
    itemWidth: 8,
    itemHeight: 8,
    itemGap: 16,
    textStyle: { fontSize: 12, color: cssVar("--rp-subtle", "#86909c") }
  }));

  return {
    isDark,
    palette,
    text,
    axisLine,
    splitLine,
    surface,
    onColor,
    tooltip,
    legend
  };
}
