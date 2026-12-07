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
    }
  ]
} satisfies RouteConfigsTable;
