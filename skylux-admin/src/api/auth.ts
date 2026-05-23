import { apiRequest } from "./client";

export type UserRole =
  | "superadmin"
  | "admin"
  | "manager"
  | "professional"
  | "customer";

export interface AuthUser {
  id: string;
  email: string;
  role: UserRole;
  name?: string;
}

export interface LoginResult {
  accessToken: string;
  admin: AuthUser;
}

export function login(email: string, password: string) {
  return apiRequest<LoginResult>("/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export function fetchMe() {
  return apiRequest<AuthUser>("/auth/me");
}
