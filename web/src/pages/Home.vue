<script setup lang="ts">
// Entry screen: type the four-digit code shown on the presenter screen, or open
// the shared link / QR code which goes straight to /q/{id} (specs/20 §1).
import { computed, ref } from "vue";
import { useRouter } from "vue-router";

const router = useRouter();
const code = ref("");
const digits = computed(() => code.value.replace(/\D/g, "").slice(0, 4));
const ready = computed(() => digits.value.length === 4);

function go() {
  if (!ready.value) return;
  router.push({ name: "player", params: { id: digits.value } });
}
</script>

<template>
  <main
    class="mx-auto flex min-h-dvh w-full max-w-md flex-col justify-center gap-6 p-6"
  >
    <div class="text-center">
      <h1 class="text-3xl font-bold tracking-tight">quaquaquiz</h1>
      <p class="mt-1 text-sm text-gray-500">
        Digite o código que está na tela.
      </p>
    </div>

    <form class="flex flex-col gap-3" @submit.prevent="go">
      <input
        v-model="code"
        inputmode="numeric"
        autocomplete="off"
        placeholder="0000"
        maxlength="4"
        autofocus
        class="w-full rounded-2xl border border-gray-200 py-4 text-center font-mono text-4xl font-bold tracking-[0.4em] outline-none focus:border-primary"
      />
      <UButton type="submit" size="xl" block :disabled="!ready">Entrar</UButton>
    </form>

    <p class="text-center text-xs text-gray-400">
      O apresentador mostra o código na tela dele.
    </p>
  </main>
</template>
