import type { App } from "vue";
import * as echarts from "echarts/core";
import {
  LineChart,
  BarChart,
  PieChart,
  GraphChart,
  TreemapChart,
  HeatmapChart,
  ScatterChart
} from "echarts/charts";
import {
  GridComponent,
  TooltipComponent,
  LegendComponent,
  DataZoomComponent,
  ToolboxComponent,
  TitleComponent,
  VisualMapComponent
} from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";

const { use } = echarts;

/**
 * ECharts 按需注册，禁止 `import * as echarts from "echarts"` 全量引入。
 * @see https://echarts.apache.org/handbook/zh/basics/import/#按需引入-echarts
 */
use([
  LineChart,
  BarChart,
  PieChart,
  GraphChart,
  TreemapChart,
  HeatmapChart,
  ScatterChart,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  DataZoomComponent,
  ToolboxComponent,
  TitleComponent,
  VisualMapComponent,
  CanvasRenderer
]);

export function useEcharts(app: App) {
  app.config.globalProperties.$echarts = echarts;
}

export default echarts;
