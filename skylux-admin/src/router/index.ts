import { createRouter, createWebHistory } from "vue-router";
import type { RouteRecordRaw } from "vue-router";
import { useAuth, type Workspace } from "@/composables/useAuth";

const routes: RouteRecordRaw[] = [
  {
    path: "/",
    name: "home",
    component: () => import("@/views/HomeView.vue"),
    meta: { guestOnly: true },
  },
  {
    path: "/login",
    name: "login",
    component: () => import("@/views/LoginView.vue"),
    meta: { guestOnly: true },
  },
  {
    path: "/admin",
    component: () => import("@/layouts/AdminLayout.vue"),
    meta: { workspace: "admin" as Workspace },
    children: [
      {
        path: "",
        name: "admin-dashboard",
        component: () => import("@/views/admin/AdminDashboard.vue"),
      },
      {
        path: "leads",
        name: "admin-leads",
        component: () => import("@/views/admin/AdminLeads.vue"),
      },
      {
        path: "orders",
        name: "admin-orders",
        component: () => import("@/views/admin/AdminOrders.vue"),
      },
      {
        path: "ceilings",
        name: "admin-ceilings",
        component: () => import("@/views/admin/AdminCeilings.vue"),
      },
      {
        path: "materials",
        name: "admin-materials",
        component: () => import("@/views/admin/AdminMaterials.vue"),
      },
      {
        path: "blog",
        name: "admin-blog",
        component: () => import("@/views/admin/AdminBlog.vue"),
      },
      {
        path: "gallery",
        name: "admin-gallery",
        component: () => import("@/views/admin/AdminGallery.vue"),
      },
      {
        path: "faq",
        name: "admin-faq",
        component: () => import("@/views/admin/AdminFaq.vue"),
      },
      {
        path: "reviews",
        name: "admin-reviews",
        component: () => import("@/views/admin/AdminReviews.vue"),
      },
      {
        path: "users",
        name: "admin-users",
        component: () => import("@/views/admin/AdminUsers.vue"),
        meta: { requiresSuperadmin: true },
      },
    ],
  },
  {
    path: "/pro",
    component: () => import("@/layouts/ProLayout.vue"),
    meta: { workspace: "pro" as Workspace },
    children: [
      {
        path: "",
        name: "pro-dashboard",
        component: () => import("@/views/pro/ProDashboard.vue"),
      },
      {
        path: "tasks",
        name: "pro-tasks",
        component: () => import("@/views/pro/ProTasks.vue"),
      },
      {
        path: "drawings",
        name: "pro-drawings",
        component: () => import("@/views/pro/ProDrawings.vue"),
      },
      {
        path: "documents",
        name: "pro-documents",
        component: () => import("@/views/pro/ProDocuments.vue"),
      },
      {
        path: "schedule",
        name: "pro-schedule",
        component: () => import("@/views/pro/ProSchedule.vue"),
      },
    ],
  },
];

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
});

router.beforeEach(async (to) => {
  const auth = useAuth();
  if (!auth.bootstrapped.value) {
    await auth.bootstrap();
  }

  const ws = auth.workspace.value;
  const requiredWs = to.matched.find((r) => r.meta.workspace)?.meta
    .workspace as Workspace | undefined;

  if (to.meta.guestOnly && auth.isAuthenticated.value && ws) {
    return { path: ws === "admin" ? "/admin" : "/pro" };
  }

  if (requiredWs) {
    if (!auth.isAuthenticated.value) {
      return { name: "login", query: { redirect: to.fullPath } };
    }
    if (ws !== requiredWs) {
      return ws ? { path: ws === "admin" ? "/admin" : "/pro" } : { name: "login" };
    }
    if (to.meta.requiresSuperadmin && !auth.isSuperadmin.value) {
      return { name: "admin-dashboard" };
    }
  }

  return true;
});

export default router;
