const Layout = () => import("@/layout/index.vue");

export default {
  path: "/",
  name: "Home",
  component: Layout,
  redirect: "/dashboard",
  meta: {
    icon: "ep/data-analysis",
    title: "流量分析",
    rank: 0
  },
  children: [
    {
      path: "/dashboard",
      name: "Dashboard",
      component: () => import("@/views/dashboard/index.vue"),
      meta: {
        title: "总览",
        icon: "ep/odometer",
        fixedTag: true
      }
    },
    {
      path: "/top",
      name: "TopRank",
      component: () => import("@/views/top/index.vue"),
      meta: {
        title: "Top 排名",
        icon: "ep/trophy"
      }
    },
    {
      path: "/sessions",
      name: "Sessions",
      component: () => import("@/views/sessions/index.vue"),
      meta: {
        title: "会话查询",
        icon: "ep/connection"
      }
    },
    {
      path: "/session-structure",
      name: "SessionStructure",
      component: () => import("@/views/sessionStructure/index.vue"),
      meta: {
        title: "会话结构",
        icon: "ep/pie-chart"
      }
    },
    {
      path: "/peer-structure",
      name: "PeerStructure",
      component: () => import("@/views/peerStructure/index.vue"),
      meta: {
        title: "对端流量结构",
        icon: "ep/share"
      }
    },
    {
      path: "/domain-intel",
      name: "DomainIntel",
      component: () => import("@/views/domainIntel/index.vue"),
      meta: {
        title: "域名情报",
        icon: "ep/aim"
      }
    },
    {
      path: "/dns",
      name: "DNS",
      component: () => import("@/views/dns/index.vue"),
      meta: {
        title: "DNS 查询",
        icon: "ep/search"
      }
    },
    {
      path: "/dns-analysis",
      name: "DNSAnalysis",
      component: () => import("@/views/dnsAnalysis/index.vue"),
      meta: {
        title: "DNS 解析分析",
        icon: "ep/data-analysis"
      }
    },
    {
      path: "/identification",
      name: "Identification",
      component: () => import("@/views/identification/index.vue"),
      meta: {
        title: "识别覆盖",
        icon: "ep/compass"
      }
    },
    {
      path: "/experience",
      name: "Experience",
      component: () => import("@/views/experience/index.vue"),
      meta: {
        title: "网络体验",
        icon: "ep/trend-charts"
      }
    },
    {
      path: "/traffic-intel",
      name: "TrafficIntel",
      component: () => import("@/views/trafficIntel/index.vue"),
      meta: {
        title: "策略分析",
        icon: "ep/operation"
      }
    },
    {
      path: "/traffic",
      name: "Traffic",
      component: () => import("@/views/traffic/index.vue"),
      meta: {
        title: "策略事件",
        icon: "ep/bell"
      }
    },
    {
      path: "/behavior",
      name: "Behavior",
      component: () => import("@/views/behavior/index.vue"),
      meta: {
        title: "设备行为",
        icon: "ep/cpu"
      }
    },
    {
      path: "/devices",
      name: "Devices",
      component: () => import("@/views/devices/index.vue"),
      meta: {
        title: "内网设备",
        icon: "ep/monitor"
      }
    },
    {
      path: "/device-concurrency",
      name: "DeviceConcurrency",
      component: () => import("@/views/deviceConcurrency/index.vue"),
      meta: {
        title: "设备并发基线",
        icon: "ep/timer"
      }
    },
    {
      path: "/assets",
      name: "Assets",
      component: () => import("@/views/assets/index.vue"),
      meta: {
        title: "设备资产",
        icon: "ep/box"
      }
    },
    {
      path: "/devices/:dev",
      name: "DeviceDetail",
      component: () => import("@/views/devices/detail.vue"),
      meta: {
        title: "设备详情",
        showLink: false,
        activePath: "/devices"
      }
    },
    {
      path: "/export-jobs",
      name: "ExportJobs",
      component: () => import("@/views/exportJobs/index.vue"),
      meta: {
        title: "导出任务",
        icon: "ep/download"
      }
    },
    {
      path: "/anomalies",
      name: "Anomalies",
      component: () => import("@/views/anomalies/index.vue"),
      meta: {
        title: "异常中心",
        icon: "ep/warning"
      }
    },
    {
      path: "/saved-views",
      name: "SavedViews",
      component: () => import("@/views/savedViews/index.vue"),
      meta: {
        title: "保存视图",
        icon: "ep/collection"
      }
    },
    {
      path: "/reports",
      name: "Reports",
      component: () => import("@/views/reports/index.vue"),
      meta: {
        title: "定时报表",
        icon: "ep/document"
      }
    },
    {
      path: "/quality",
      name: "Quality",
      component: () => import("@/views/quality/index.vue"),
      meta: {
        title: "数据质量",
        icon: "ep/circle-check"
      }
    },
    {
      path: "/admin",
      name: "Admin",
      component: () => import("@/views/admin/index.vue"),
      meta: {
        title: "系统管理",
        icon: "ep/setting",
        roles: ["admin"],
        showLink: false
      }
    }
  ]
} satisfies RouteConfigsTable;
