import { apiRequest } from "./client";
import type { AuthUser, UserRole } from "./auth";

export interface DashboardStats {
  leadsNew: number;
  ordersNew: number;
  reviewsPending: number;
  productsVisible: number;
}

export interface LeadSummary {
  id: string;
  status: string;
  leadType: string;
  name?: string;
  phone: string;
  createdAt: string;
}

export interface LeadDetail extends LeadSummary {
  email?: string;
  city?: string;
  address?: string;
  comment?: string;
  preferredTime?: string;
  urgent?: boolean;
  ceilingSlug?: string;
  calculatorResultId?: string;
  assignedProfessionalId?: string;
  assignedProfessionalName?: string;
  visitScheduledAt?: string;
  comments?: LeadComment[];
}

export interface LeadComment {
  id: string;
  body: string;
  createdAt: string;
  authorName: string;
  authorEmail?: string;
}

export interface OrderRow {
  id: string;
  orderNumber: string;
  status: string;
  customerName: string;
  phone: string;
  email?: string;
  total: number;
  createdAt: string;
}

export interface OrderItem {
  id: string;
  slug: string;
  title: string;
  sku: string;
  price: number;
  quantity: number;
}

export interface OrderDetail extends OrderRow {
  delivery: string;
  address?: string;
  payment: string;
  comment?: string;
  consent: boolean;
  items: OrderItem[];
}

export interface ProfessionalRow {
  id: string;
  email: string;
  role: "professional";
  name: string;
  createdAt: string;
}

export interface ProductRow {
  id: string;
  slug: string;
  title: string;
  visible: boolean;
  [key: string]: unknown;
}

export interface BlogPost {
  id: string;
  slug: string;
  title: string;
  excerpt: string;
  content: string;
  imagePath?: string;
  metaTitle?: string;
  metaDescription?: string;
  publishedAt?: string;
  visible?: boolean;
}

export interface ReviewRow {
  id: string;
  authorName: string;
  authorEmail?: string;
  city?: string;
  text: string;
  rating: number;
  status: string;
  targetType?: string;
  targetSlug?: string;
  createdAt: string;
}

export function getStats() {
  return apiRequest<DashboardStats>("/admin/stats");
}

export function listLeads(limit = 100, offset = 0) {
  return apiRequest<LeadSummary[]>(
    `/leads?limit=${limit}&offset=${offset}`,
  );
}

export function getLead(id: string) {
  return apiRequest<LeadDetail>(`/leads/${id}`);
}

export function patchLeadStatus(id: string, status: string) {
  return apiRequest<{ ok: boolean }>(`/leads/${id}`, {
    method: "PATCH",
    body: JSON.stringify({ status }),
  });
}

export function patchLead(
  id: string,
  body: { status: string; assignedProfessionalId?: string | null },
) {
  return apiRequest<{ ok: boolean }>(`/leads/${id}`, {
    method: "PATCH",
    body: JSON.stringify(body),
  });
}

export function addLeadComment(id: string, body: string) {
  return apiRequest<{ ok: boolean }>(`/leads/${id}/comments`, {
    method: "POST",
    body: JSON.stringify({ body }),
  });
}

export function listOrders(limit = 100) {
  return apiRequest<OrderRow[]>(`/admin/orders?limit=${limit}`);
}

export function getOrder(id: string) {
  return apiRequest<OrderDetail>(`/admin/orders/${id}`);
}

export function patchOrderStatus(id: string, status: string) {
  return apiRequest<{ ok: boolean }>(`/admin/orders/${id}`, {
    method: "PATCH",
    body: JSON.stringify({ status }),
  });
}

export function listProfessionals() {
  return apiRequest<ProfessionalRow[]>("/admin/professionals");
}

export function listProducts(kind: "ceiling" | "material") {
  return apiRequest<ProductRow[]>(`/admin/products?kind=${kind}`);
}

export function upsertProduct(body: Record<string, unknown>) {
  return apiRequest<{ id: string }>("/admin/products", {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export function deleteProduct(id: string) {
  return apiRequest<void>(`/admin/products/${id}`, { method: "DELETE" });
}

export function listBlogPosts() {
  return apiRequest<BlogPost[]>("/admin/blog/posts");
}

export function upsertBlogPost(body: Record<string, unknown>) {
  return apiRequest<{ ok: boolean }>("/admin/blog/posts", {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export function listReviews(status?: string) {
  const q = status ? `?status=${encodeURIComponent(status)}` : "";
  return apiRequest<ReviewRow[]>(`/admin/reviews${q}`);
}

export function moderateReview(id: string, status: string) {
  return apiRequest<{ ok: boolean }>(`/admin/reviews/${id}`, {
    method: "PATCH",
    body: JSON.stringify({ status }),
  });
}

export function listUsers() {
  return apiRequest<AuthUser[]>("/admin/users");
}

export function createUser(body: {
  email: string;
  password: string;
  role: UserRole;
  name?: string;
}) {
  return apiRequest<{ id: string }>("/admin/users", {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export function patchUser(
  id: string,
  body: { role?: UserRole; name?: string; password?: string },
) {
  return apiRequest<{ ok: boolean }>(`/admin/users/${id}`, {
    method: "PATCH",
    body: JSON.stringify(body),
  });
}

export function deleteUser(id: string) {
  return apiRequest<void>(`/admin/users/${id}`, { method: "DELETE" });
}

export interface GalleryItemRow {
  id: string;
  title: string;
  roomType: string;
  ceilingType: string;
  imagePath: string;
  sortOrder: number;
  visible: boolean;
}

export function listGalleryItems() {
  return apiRequest<GalleryItemRow[]>("/admin/gallery/items");
}

export function upsertGalleryItem(body: Record<string, unknown>) {
  return apiRequest<{ ok: boolean; id: string }>("/admin/gallery/items", {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export function deleteGalleryItem(id: string) {
  return apiRequest<void>(`/admin/gallery/items/${id}`, { method: "DELETE" });
}

export interface FaqItemRow {
  id: string;
  question: string;
  answer: string;
  sortOrder: number;
  visible: boolean;
}

export function listFaqItems() {
  return apiRequest<FaqItemRow[]>("/admin/faq/items");
}

export function upsertFaqItem(body: Record<string, unknown>) {
  return apiRequest<{ ok: boolean; id: string }>("/admin/faq/items", {
    method: "POST",
    body: JSON.stringify(body),
  });
}

export function deleteFaqItem(id: string) {
  return apiRequest<void>(`/admin/faq/items/${id}`, { method: "DELETE" });
}
