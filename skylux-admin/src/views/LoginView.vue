<script setup lang="ts">
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ApiError } from "@/api/client";
import { useAuth, workspaceForRole } from "@/composables/useAuth";

const router = useRouter();
const route = useRoute();
const { login } = useAuth();

const email = ref("admin@nebesa.ru");
const password = ref("");
const loading = ref(false);
const error = ref("");

async function onSubmit() {
  error.value = "";
  loading.value = true;
  try {
    const user = await login(email.value, password.value);
    const ws = workspaceForRole(user.role);
    if (!ws) {
      error.value = "Эта роль не имеет доступа к панели Skylux Admin";
      return;
    }
    const redirect = route.query.redirect as string | undefined;
    if (redirect && redirect.startsWith(`/${ws}`)) {
      await router.replace(redirect);
    } else {
      await router.replace(ws === "admin" ? "/admin" : "/pro");
    }
  } catch (e) {
    if (e instanceof ApiError) {
      error.value = e.message;
    } else if (e instanceof TypeError) {
      error.value =
        "Нет ответа от API (сеть или CORS). Убедитесь, что сервер запущен, порт совпадает с настройкой сборки и для Tauri в CORS разрешён origin https://tauri.localhost.";
    } else {
      error.value = "Не удалось войти. Проверьте API.";
    }
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <div class="page">
    <form class="panel form" @submit.prevent="onSubmit">
      <p class="eyebrow">Skylux — Небеса</p>
      <h1>Вход в панель</h1>
      <p class="hint">
        Администраторы сайта, менеджеры и профессионалы. Демо:
        <code>admin@nebesa.ru</code> / <code>ChangeMeInProduction!</code>
      </p>

      <label class="field">
        <span>Email</span>
        <input v-model="email" type="email" required autocomplete="username" />
      </label>
      <label class="field">
        <span>Пароль</span>
        <input
          v-model="password"
          type="password"
          required
          autocomplete="current-password"
        />
      </label>

      <p v-if="error" class="error">{{ error }}</p>

      <button class="btn primary" type="submit" :disabled="loading">
        {{ loading ? "Вход…" : "Войти" }}
      </button>
    </form>
  </div>
</template>

<style scoped>
.page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 1.5rem;
}

.form {
  width: min(420px, 100%);
}

.eyebrow {
  margin: 0;
  color: var(--muted);
  font-size: 0.85rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
}

h1 {
  margin: 0.35rem 0 0.5rem;
  font-size: 1.5rem;
}

.hint {
  margin: 0 0 1.25rem;
  color: var(--muted);
  font-size: 0.9rem;
  line-height: 1.45;
}

code {
  font-size: 0.82rem;
  color: var(--accent);
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin-bottom: 0.85rem;
  font-size: 0.9rem;
}

.field span {
  color: var(--muted);
}

.field input {
  padding: 0.55rem 0.65rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: rgba(8, 12, 18, 0.6);
  color: var(--text);
}

.error {
  color: var(--danger);
  font-size: 0.9rem;
}

.btn {
  width: 100%;
  margin-top: 0.5rem;
}
</style>
