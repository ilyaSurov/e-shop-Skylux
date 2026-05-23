import { apiRequest } from "./client";
import type { LeadDetail } from "./admin";

export interface ProLeadListItem {
  id: string;
  status: string;
  leadType: string;
  name?: string;
  phone: string;
  address?: string;
  urgent: boolean;
  preferredTime?: string;
  visitScheduledAt?: string;
  createdAt: string;
}

export interface ProDashboardStats {
  assignedTotal: number;
  byStatus: Record<string, number>;
  upcomingVisits: number;
}

export interface ProDashboardData {
  stats: ProDashboardStats;
  recentLeads: ProLeadListItem[];
}

export interface ProAsset {
  id: string;
  leadId: string;
  kind: string;
  title: string;
  filePath: string;
  createdAt: string;
  leadName?: string;
  leadPhone?: string;
  leadAddress?: string;
}

/** Деталь заявки для профессионала (как LeadDetail + визит и файлы). */
export type ProLeadDetail = LeadDetail & {
  visitScheduledAt?: string;
  proAssets?: ProAsset[];
};

export function proDashboard() {
  return apiRequest<ProDashboardData>("/pro/dashboard");
}

export function proListLeads() {
  return apiRequest<ProLeadListItem[]>("/pro/leads");
}

export function proGetLead(id: string) {
  return apiRequest<ProLeadDetail>(`/pro/leads/${id}`);
}

export function proPatchLead(
  id: string,
  body: {
    status?: string;
    visitScheduledAt?: string;
    clearVisitScheduled?: boolean;
  },
) {
  return apiRequest<{ ok: boolean }>(`/pro/leads/${id}`, {
    method: "PATCH",
    body: JSON.stringify(body),
  });
}

export function proLeadComment(id: string, body: string) {
  return apiRequest<{ ok: boolean }>(`/pro/leads/${id}/comments`, {
    method: "POST",
    body: JSON.stringify({ body }),
  });
}

export function proListAssets(kind?: string) {
  const q = kind ? `?kind=${encodeURIComponent(kind)}` : "";
  return apiRequest<ProAsset[]>(`/pro/assets${q}`);
}

export function proAddLeadAsset(
  leadId: string,
  body: { kind: string; title: string; filePath: string },
) {
  return apiRequest<{ id: string }>(`/pro/leads/${leadId}/assets`, {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export function proDeleteLeadAsset(leadId: string, assetId: string) {
  return apiRequest<void>(`/pro/leads/${leadId}/assets/${assetId}`, {
    method: "DELETE",
  });
}

export interface CalcResultPayload {
  input: unknown;
  result: unknown;
}

export function getCalcResult(id: string) {
  return apiRequest<CalcResultPayload>(`/calculator/${id}`);
}
