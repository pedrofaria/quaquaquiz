<script setup lang="ts">
import { ref, onMounted } from "vue";

// M0: proves the binary serves the SPA and talks to the API.
const health = ref<"verificando" | "ok" | "erro">("verificando");
const version = ref("");

onMounted(async () => {
  try {
    const res = await fetch("/healthz");
    const body = await res.json();
    health.value = body.status === "ok" ? "ok" : "erro";
    version.value = body.version ?? "";
  } catch {
    health.value = "erro";
  }
});
</script>

<template>
  <main
    class="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-6 p-6"
  >
    <div>
      <h1 class="text-3xl font-bold tracking-tight">quaquaquiz</h1>
      <p class="text-sm text-gray-500">ok</p>
    </div>

    <UCard>
      <dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm">
        <dt class="text-gray-500">Servidor</dt>
        <dd class="font-medium">
          <UBadge v-if="health === 'ok'" color="success" variant="subtle"
            >conectado</UBadge
          >
          <UBadge v-else-if="health === 'erro'" color="error" variant="subtle"
            >sem resposta</UBadge
          >
          <UBadge v-else color="neutral" variant="subtle">verificando…</UBadge>
        </dd>
        <dt class="text-gray-500">Versão</dt>
        <dd class="font-mono">{{ version || "—" }}</dd>
      </dl>
    </UCard>

    <p class="text-xs text-gray-500">
      M0 concluída: o binário serve API, SPA e (em breve) o WebSocket na mesma
      porta.
    </p>
  </main>
</template>
