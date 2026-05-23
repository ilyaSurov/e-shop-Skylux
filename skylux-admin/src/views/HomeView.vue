<script setup lang="ts">
import { onMounted } from "vue";
import { useRouter } from "vue-router";
import { useAuth } from "@/composables/useAuth";

const router = useRouter();
const { isAuthenticated, workspace, bootstrap, bootstrapped } = useAuth();

onMounted(async () => {
  if (!bootstrapped.value) await bootstrap();
  if (isAuthenticated.value && workspace.value) {
    await router.replace(workspace.value === "admin" ? "/admin" : "/pro");
  } else {
    await router.replace({ name: "login" });
  }
});
</script>

<template>
  <p class="muted center">Перенаправление…</p>
</template>

<style scoped>
.center {
  text-align: center;
  padding: 3rem;
  color: var(--muted);
}
</style>
