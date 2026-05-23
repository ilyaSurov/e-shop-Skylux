import { computed, ref } from "vue";
import {
  fetchMe,
  login as apiLogin,
  type AuthUser,
  type UserRole,
} from "@/api/auth";

const TOKEN_KEY = "skylux-admin-token";
const USER_KEY = "skylux-admin-user";

const siteStaff: UserRole[] = ["superadmin", "admin", "manager"];

function loadUser(): AuthUser | null {
  try {
    const raw = localStorage.getItem(USER_KEY);
    return raw ? (JSON.parse(raw) as AuthUser) : null;
  } catch {
    return null;
  }
}

const tokenRef = ref<string | null>(localStorage.getItem(TOKEN_KEY));
const userRef = ref<AuthUser | null>(loadUser());
const bootstrapped = ref(false);

export type Workspace = "admin" | "pro";

export function workspaceForRole(role: UserRole): Workspace | null {
  if (siteStaff.includes(role)) return "admin";
  if (role === "professional") return "pro";
  return null;
}

export function roleLabel(role: UserRole): string {
  const map: Record<UserRole, string> = {
    superadmin: "Суперадмин",
    admin: "Администратор сайта",
    manager: "Менеджер",
    professional: "Профессионал",
    customer: "Покупатель",
  };
  return map[role] ?? role;
}

export function useAuth() {
  const user = computed(() => userRef.value);
  const token = computed(() => tokenRef.value);
  const isAuthenticated = computed(
    () => !!tokenRef.value && !!userRef.value,
  );
  const workspace = computed(() =>
    userRef.value ? workspaceForRole(userRef.value.role) : null,
  );
  const isSuperadmin = computed(
    () => userRef.value?.role === "superadmin",
  );
  const isSiteStaff = computed(() =>
    userRef.value ? siteStaff.includes(userRef.value.role) : false,
  );

  function persist(nextToken: string, nextUser: AuthUser) {
    tokenRef.value = nextToken;
    userRef.value = nextUser;
    localStorage.setItem(TOKEN_KEY, nextToken);
    localStorage.setItem(USER_KEY, JSON.stringify(nextUser));
  }

  function clear() {
    tokenRef.value = null;
    userRef.value = null;
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
  }

  async function login(email: string, password: string) {
    const res = await apiLogin(email.trim(), password);
    persist(res.accessToken, res.admin);
    return res.admin;
  }

  async function bootstrap() {
    if (!tokenRef.value) {
      bootstrapped.value = true;
      return;
    }
    try {
      const me = await fetchMe();
      userRef.value = { ...me, name: userRef.value?.name };
      localStorage.setItem(USER_KEY, JSON.stringify(userRef.value));
    } catch {
      clear();
    } finally {
      bootstrapped.value = true;
    }
  }

  function logout() {
    clear();
  }

  return {
    user,
    token,
    isAuthenticated,
    workspace,
    isSuperadmin,
    isSiteStaff,
    bootstrapped,
    login,
    logout,
    bootstrap,
    clear,
  };
}
