function apiBaseUrl(): string {
  const raw = import.meta.env.VITE_API_BASE_URL;
  if (typeof raw === "string" && raw.trim() !== "") {
    return raw.replace(/\/+$/, "");
  }
  /* dev (браузер / tauri dev + Vite): proxy на бэкенд */
  return "/api/v1";
}

const API_BASE = apiBaseUrl();

/** Публичные файлы бэкенда (`/files/...`). В Tauri без этого ссылки ломаются (нет proxy). */
export function backendPublicFileUrl(path: string): string {
  if (!path) return "";
  if (path.startsWith("http://") || path.startsWith("https://")) return path;
  const apiRoot = apiBaseUrl();
  if (!apiRoot.startsWith("http")) return path;
  const origin = new URL(apiRoot.endsWith("/") ? apiRoot : `${apiRoot}/`).origin;
  const rel = path.startsWith("/") ? path : `/${path}`;
  try {
    return new URL(rel, origin).href;
  } catch {
    return path;
  }
}

export class ApiError extends Error {
  code: string;
  fields?: Record<string, string>;

  constructor(code: string, message: string, fields?: Record<string, string>) {
    super(message);
    this.code = code;
    this.fields = fields;
  }
}

type ApiEnvelope<T> = {
  success: boolean;
  data?: T;
  error?: { code: string; message: string; fields?: Record<string, string> };
};

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
): Promise<T> {
  const token = localStorage.getItem("skylux-admin-token");
  const headers = new Headers(options.headers);
  if (
    options.body &&
    !(options.body instanceof FormData) &&
    !headers.has("Content-Type")
  ) {
    headers.set("Content-Type", "application/json");
  }
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });

  if (res.status === 204) {
    return undefined as T;
  }

  let json: ApiEnvelope<T>;
  try {
    json = (await res.json()) as ApiEnvelope<T>;
  } catch {
    throw new ApiError("NETWORK", "Сервер недоступен");
  }

  if (!json.success) {
    const err = json.error;
    throw new ApiError(
      err?.code ?? "ERROR",
      err?.message ?? "Ошибка запроса",
      err?.fields,
    );
  }
  return json.data as T;
}

/** Загрузка файла в каталог на сервере (админка: blog, ceilings, …). */
export async function apiUpload(
  folder: string,
  file: File,
): Promise<{ path: string; url: string }> {
  const fd = new FormData();
  fd.append("folder", folder);
  fd.append("file", file);
  return apiRequest("/admin/media", { method: "POST", body: fd });
}

/** Кабинет профессионала — только endpoint `/pro/media` (папка `pro` на сервере). */
export function apiProUpload(file: File) {
  const fd = new FormData();
  fd.append("folder", "pro");
  fd.append("file", file);
  return apiRequest<{ path: string; url: string }>("/pro/media", {
    method: "POST",
    body: fd,
  });
}
