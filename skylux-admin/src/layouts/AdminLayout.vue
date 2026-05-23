<script setup lang="ts">
import { computed } from "vue";
import { RouterLink, RouterView, useRouter } from "vue-router";
import { useAuth, roleLabel } from "@/composables/useAuth";

const router = useRouter();
const { user, logout, isSuperadmin } = useAuth();

const links = computed(() => {
  const base = [
    { to: "/admin", label: "Обзор" },
    { to: "/admin/leads", label: "Заявки" },
    { to: "/admin/orders", label: "Заказы" },
    { to: "/admin/ceilings", label: "Потолки" },
    { to: "/admin/materials", label: "Материалы" },
    { to: "/admin/blog", label: "Блог" },
    { to: "/admin/gallery", label: "Работы" },
    { to: "/admin/faq", label: "FAQ" },
    { to: "/admin/reviews", label: "Отзывы" },
  ];
  if (isSuperadmin.value) {
    base.splice(7, 0, { to: "/admin/users", label: "Пользователи" });
  }
  return base;
});

async function onLogout() {
  logout();
  await router.push({ name: "login" });
}
</script>

<template>
  <div class="shell">
    <aside class="sidebar">
      <div class="brand">
        <span class="brand-mark">SK</span>
        <div>
          <div class="brand-title">Skylux — Небеса</div>
          <div class="brand-sub">Администрирование</div>
        </div>
      </div>
      <p v-if="user" class="user-line">
        {{ user.email }}
        <span class="badge">{{ roleLabel(user.role) }}</span>
      </p>
      <nav class="nav">
        <RouterLink
          v-for="item in links"
          :key="item.to"
          :to="item.to"
          class="nav-link"
          active-class="active"
        >
          {{ item.label }}
        </RouterLink>
      </nav>
      <button type="button" class="back btn ghost" @click="onLogout">Выйти</button>
    </aside>
    <main class="main">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.shell {
  display: grid;
  grid-template-columns: 260px minmax(0, 1fr);
  min-height: 100vh;
}

.sidebar {
  padding: 1.25rem 1rem;
  border-right: 1px solid var(--border);
  background: rgba(12, 18, 25, 0.68);
  backdrop-filter: blur(10px);
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.brand {
  display: flex;
  gap: 0.75rem;
  align-items: center;
}

.brand-mark {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  background: linear-gradient(145deg, var(--accent-strong), #2e5c82);
  display: grid;
  place-items: center;
  font-weight: 700;
  letter-spacing: 0.05em;
}

.brand-title {
  font-weight: 600;
}

.brand-sub {
  font-size: 0.8rem;
  color: var(--muted);
}

.user-line {
  margin: 0;
  font-size: 0.8rem;
  color: var(--muted);
  line-height: 1.4;
}

.nav {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  flex: 1;
}

.nav-link {
  padding: 0.55rem 0.65rem;
  border-radius: 8px;
  color: var(--muted);
}

.nav-link:hover {
  color: var(--text);
  background: rgba(126, 184, 218, 0.08);
}

.nav-link.active {
  color: var(--text);
  background: rgba(126, 184, 218, 0.14);
  border: 1px solid rgba(126, 184, 218, 0.22);
}

.back {
  font-size: 0.85rem;
  text-align: left;
}

.main {
  padding: 1.5rem 1.75rem 2rem;
}
</style>
