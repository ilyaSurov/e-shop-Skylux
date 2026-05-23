import { computed, ref } from "vue";

export type WorkspaceRole = "admin" | "pro";

const STORAGE_KEY = "skylux-admin-role";

const roleRef = ref<WorkspaceRole | null>(loadRole());

function loadRole(): WorkspaceRole | null {
  const raw = sessionStorage.getItem(STORAGE_KEY);
  if (raw === "admin" || raw === "pro") return raw;
  return null;
}

export function useWorkspace() {
  const role = computed(() => roleRef.value);

  function setRole(next: WorkspaceRole) {
    roleRef.value = next;
    sessionStorage.setItem(STORAGE_KEY, next);
  }

  function clearRole() {
    roleRef.value = null;
    sessionStorage.removeItem(STORAGE_KEY);
  }

  return { role, setRole, clearRole };
}