<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import {
  ApiError,
  api,
  adminToken,
  type QuizListItem,
  type QuizState,
} from "../lib/api";

const POLL_MS = 3000;

const router = useRouter();
const items = ref<QuizListItem[]>([]);
const loading = ref(true);
const error = ref<string | null>(null);
const hasToken = computed(() => adminToken() !== "");

const stateLabel: Record<QuizState, string> = {
  loaded: "desabilitado",
  enabled: "recebendo jogadores",
  running: "em andamento",
  finished: "finalizado",
};

const stateColor: Record<
  QuizState,
  "neutral" | "primary" | "warning" | "success"
> = {
  loaded: "neutral",
  enabled: "primary",
  running: "warning",
  finished: "success",
};

let timer: number | undefined;
const fileInput = ref<HTMLInputElement | null>(null);
const actionError = ref<string | null>(null);
const busy = ref(false);

// createQuiz asks only the name: the file is generated with one placeholder
// question, then the panel editor opens (specs/17 §2.3).
async function createQuiz() {
  const name = window.prompt("Nome do novo quiz");
  if (!name) return;
  busy.value = true;
  actionError.value = null;
  try {
    const created = await api.createQuiz(name);
    await router.push({ name: "admin-quiz", params: { id: created.id } });
  } catch (err) {
    actionError.value =
      err instanceof ApiError ? (err.detail ?? err.message) : "Falha ao criar.";
  } finally {
    busy.value = false;
  }
}

// importQuiz validates the file on the server and never overwrites (V-02).
async function importQuiz(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  busy.value = true;
  actionError.value = null;
  try {
    const created = await api.importQuiz(file);
    await load();
    await router.push({ name: "admin-quiz", params: { id: created.id } });
  } catch (err) {
    if (err instanceof ApiError) {
      actionError.value = err.errors.length
        ? err.errors.map((e) => `${e.path} — ${e.message}`).join("; ")
        : (err.detail ?? err.message);
    } else {
      actionError.value = "Falha ao importar.";
    }
  } finally {
    busy.value = false;
    input.value = "";
  }
}

async function load() {
  try {
    const res = await api.listQuizzes();
    items.value = res.items;
    error.value = null;
  } catch (err) {
    if (err instanceof ApiError) {
      error.value =
        err.status === 403
          ? "Token do painel inválido. Use o link impresso no terminal do servidor."
          : `${err.message}${err.detail ? ` — ${err.detail}` : ""}`;
    } else {
      error.value = "Não consegui falar com o servidor.";
    }
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  if (!hasToken.value) {
    loading.value = false;
    return;
  }
  load();
  timer = window.setInterval(load, POLL_MS);
});

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer);
});
</script>

<template>
  <main class="mx-auto max-w-4xl space-y-6 p-6">
    <header class="space-y-1">
      <h1 class="text-2xl font-bold tracking-tight">quaquaquiz</h1>
      <p class="text-sm text-gray-500">
        Quizzes encontrados na pasta do executável.
      </p>
    </header>

    <UAlert
      v-if="!hasToken"
      color="error"
      variant="subtle"
      icon="i-lucide-key-round"
      title="Acesso pelo link do terminal"
      description="Abra o painel pelo endereço impresso quando o servidor iniciou — ele inclui o token."
    />

    <UAlert
      v-else-if="error"
      color="error"
      variant="subtle"
      icon="i-lucide-triangle-alert"
      :title="error"
      :actions="[{ label: 'Tentar novamente', onClick: load }]"
    />

    <UAlert
      v-if="actionError"
      color="error"
      variant="subtle"
      :title="actionError"
    />

    <div v-if="hasToken && !error" class="flex flex-wrap items-center gap-2">
      <UButton
        icon="i-lucide-upload"
        label="Importar quiz"
        :loading="busy"
        @click="fileInput?.click()"
      />
      <UButton
        icon="i-lucide-plus"
        label="Criar quiz"
        variant="subtle"
        :loading="busy"
        @click="createQuiz"
      />
      <input
        ref="fileInput"
        type="file"
        accept=".yaml,.qqq.yaml"
        class="hidden"
        @change="importQuiz"
      />
      <span class="self-center text-xs text-gray-500">
        Importar lê o `.qqq.yaml` e valida antes de gravar.
      </span>
    </div>

    <USkeleton v-if="loading" class="h-40 w-full" />

    <UCard v-else-if="items.length === 0 && hasToken">
      <div class="space-y-2 text-center">
        <p class="font-medium">Nenhum quiz encontrado.</p>
        <p class="text-sm text-gray-500">
          Coloque um arquivo <code>nome.qqq.yaml</code> na pasta do executável.
        </p>
      </div>
    </UCard>

    <ul v-else class="space-y-3">
      <li v-for="quiz in items" :key="quiz.id">
        <UCard>
          <div class="flex flex-wrap items-start justify-between gap-4">
            <div class="min-w-0 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <span class="font-mono text-sm text-gray-500">{{
                  quiz.id
                }}</span>
                <span class="truncate font-semibold">{{
                  quiz.name ?? quiz.file
                }}</span>
                <UBadge
                  :color="stateColor[quiz.state]"
                  variant="subtle"
                  size="sm"
                >
                  {{ stateLabel[quiz.state] }}
                </UBadge>
              </div>
              <p class="text-sm text-gray-500">
                {{ quiz.file }} · {{ quiz.questionCount }}
                {{ quiz.questionCount === 1 ? "pergunta" : "perguntas" }}
              </p>
              <p v-if="quiz.error" class="text-sm text-red-600">
                ⚠ {{ quiz.error }}
              </p>
              <ul v-if="quiz.warnings?.length" class="text-xs text-amber-600">
                <li v-for="warning in quiz.warnings" :key="warning">
                  ⚠ {{ warning }}
                </li>
              </ul>
            </div>
            <UButton
              :to="`/admin/q/${quiz.id}`"
              label="Administrar"
              trailing-icon="i-lucide-arrow-right"
              :disabled="Boolean(quiz.error)"
            />
          </div>
        </UCard>
      </li>
    </ul>
  </main>
</template>
