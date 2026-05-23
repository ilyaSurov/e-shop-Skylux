<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ApiError } from "@/api/client";
import { createUser, deleteUser, listUsers, patchUser } from "@/api/admin";
import type { UserRole } from "@/api/auth";
import { roleLabel } from "@/composables/useAuth";
import { useAuth } from "@/composables/useAuth";

const { user: currentUser } = useAuth();
const users = ref<
  { id: string; email: string; role: UserRole; name?: string; createdAt?: string }[]
>([]);
const loading = ref(true);
const error = ref("");
const form = ref({
  email: "",
  password: "",
  role: "manager" as UserRole,
  name: "",
});

const roles: UserRole[] = [
  "superadmin",
  "admin",
  "manager",
  "professional",
  "customer",
];

async function load() {
  loading.value = true;
  try {
    users.value = await listUsers();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка";
  } finally {
    loading.value = false;
  }
}

async function addUser() {
  error.value = "";
  try {
    await createUser({
      email: form.value.email,
      password: form.value.password,
      role: form.value.role,
      name: form.value.name,
    });
    form.value = { email: "", password: "", role: "manager", name: "" };
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Не удалось создать";
  }
}

async function changeRole(id: string, role: UserRole) {
  try {
    await patchUser(id, { role });
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка";
  }
}

async function remove(id: string) {
  if (!confirm("Удалить пользователя?")) return;
  try {
    await deleteUser(id);
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка удаления";
  }
}

onMounted(load);
</script>

<template>
  <div>
    <header class="page-head">
      <h1>Пользователи системы</h1>
      <p class="sub">Только суперадмин: создание учёток и назначение ролей.</p>
    </header>

    <p v-if="error" class="error">{{ error }}</p>

    <section class="panel form-block">
      <h2>Новый пользователь</h2>
      <div class="form-grid">
        <label class="field"><span>Email</span><input v-model="form.email" type="email" /></label>
        <label class="field"><span>Пароль</span><input v-model="form.password" type="password" /></label>
        <label class="field"><span>Имя</span><input v-model="form.name" /></label>
        <label class="field">
          <span>Роль</span>
          <select v-model="form.role">
            <option v-for="r in roles" :key="r" :value="r">{{ roleLabel(r) }}</option>
          </select>
        </label>
      </div>
      <button type="button" class="btn primary" @click="addUser">Создать</button>
    </section>

    <p v-if="loading" class="muted">Загрузка…</p>
    <table v-else class="table panel">
      <thead>
        <tr>
          <th>Email</th>
          <th>Имя</th>
          <th>Роль</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="u in users" :key="u.id">
          <td>{{ u.email }}</td>
          <td>{{ u.name || "—" }}</td>
          <td>
            <select
              :value="u.role"
              :disabled="u.id === currentUser?.id"
              @change="changeRole(u.id, ($event.target as HTMLSelectElement).value as UserRole)"
            >
              <option v-for="r in roles" :key="r" :value="r">{{ roleLabel(r) }}</option>
            </select>
          </td>
          <td>
            <button
              v-if="u.id !== currentUser?.id"
              type="button"
              class="btn ghost danger"
              @click="remove(u.id)"
            >
              Удалить
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.page-head {
  margin-bottom: 1rem;
}
.page-head h1 {
  margin: 0 0 0.35rem;
  font-size: 1.5rem;
}
.sub,
.muted {
  color: var(--muted);
}
.error {
  color: var(--danger);
}
.form-block {
  margin-bottom: 1.25rem;
}
.form-block h2 {
  margin-top: 0;
  font-size: 1.05rem;
}
.form-grid {
  display: grid;
  gap: 0.75rem;
  margin-bottom: 0.75rem;
}
@media (min-width: 720px) {
  .form-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
.field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  font-size: 0.9rem;
}
.field input,
.field select {
  padding: 0.5rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: rgba(8, 12, 18, 0.55);
  color: var(--text);
}
.btn.danger {
  color: var(--danger);
}
</style>
