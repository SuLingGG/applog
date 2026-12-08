import { http } from "@/utils/http";
import type { ExportJob, ReportSchedule } from "@/api/applog";

export interface AdminStatus {
  generated_at: string;
  version: string;
  uptime_seconds: number;
  db_size_bytes: number;
  ingest: {
    batches: number;
    errors: number;
    last_received_at?: string | null;
    lag_seconds: number;
    recent_errors: Array<{
      received_at: string;
      sender?: string;
      type?: string;
      reason: string;
    }>;
  };
  partitions: Record<string, number>;
  senders: { total: number; active: number };
  users: { total: number; admins: number; disabled: number };
  reports: { total: number; failed: number };
  export_jobs: { total: number; pending: number; failed: number };
  retention: { flow_days: number; snapshot_days: number };
}

export interface AdminUser {
  username: string;
  role: "admin" | "viewer" | string;
  disabled: boolean;
  created_at?: string;
  updated_at?: string;
}

export interface AdminJobs {
  reports: ReportSchedule[];
  exports: ExportJob[];
}

export const getAdminStatus = () =>
  http.request<AdminStatus>("get", "/api/v1/admin/status");

export const getAdminJobs = () =>
  http.request<AdminJobs>("get", "/api/v1/admin/jobs");

export const getUsers = () =>
  http.request<{ rows: AdminUser[] }>("get", "/api/v1/users");

export const createUser = (data: {
  username: string;
  password: string;
  role: "admin" | "viewer";
}) => http.request<AdminUser>("post", "/api/v1/users", { data });

export const updateUser = (
  username: string,
  data: { role?: string; disabled?: boolean; password?: string }
) =>
  http.request<AdminUser>("patch", `/api/v1/users/${encodeURIComponent(username)}`, {
    data
  });


export interface AdminStorage {
  db_size_bytes: number;
  partitions: Record<string, number>;
  tables: Array<{
    table: string;
    partitions: number;
    oldest?: string;
    newest?: string;
  }>;
  ingest_errors: number;
  retention: { flow_days: number; snapshot_days: number };
}

export interface AdminAudit {
  id: number;
  ts: string;
  username: string;
  action: string;
  target?: string;
  ip?: string;
  result: string;
  detail?: string;
}

export const getAdminStorage = () =>
  http.request<AdminStorage>("get", "/api/v1/admin/storage");

export const runMaintenance = () =>
  http.request<{ ok: boolean; ran_at: string }>("post", "/api/v1/admin/maintenance");

export const getAdminAudit = (params: { action?: string; limit?: number } = {}) =>
  http.request<{ rows: AdminAudit[] }>("get", "/api/v1/admin/audit", { params });
