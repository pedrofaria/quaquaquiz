<script setup lang="ts">
// Create a quiz from scratch with the same editor form (specs/17 §6). The
// server still has only "create by name" and "save the file": the form is
// saved as the file right after the quiz is created (two calls, no new contract).
import { ref } from "vue";
import { useRouter } from "vue-router";
import QuizForm from "../components/QuizForm.vue";
import { ApiError, api } from "../lib/api";
import {
  newQuizDraft,
  toYaml,
  validateDraft,
  type DraftError,
  type QuizDraft,
} from "../lib/quizDraft";

const router = useRouter();
const draft = ref<QuizDraft>(newQuizDraft());
const fieldErrors = ref<DraftError[]>([]);
const errorText = ref("");
const busy = ref(false);
// Set when the quiz exists on disk but its content did not save: the presenter
// can open it and fix the content instead of losing the new quiz.
const createdId = ref<number | null>(null);

function describe(err: unknown): string {
  if (err instanceof ApiError) {
    return err.errors.length
      ? `${err.detail ?? err.message}: ${err.errors.map((e) => `${e.path} — ${e.message}`).join("; ")}`
      : (err.detail ?? err.message);
  }
  return "Não foi possível criar o quiz.";
}

async function save() {
  errorText.value = "";
  fieldErrors.value = [];
  draft.value.name = draft.value.name.trim();
  const problems = validateDraft(draft.value);
  if (problems.length > 0) {
    fieldErrors.value = problems;
    errorText.value = "Corrija os campos destacados antes de criar.";
    return;
  }

  busy.value = true;
  try {
    const created = await api.createQuiz(draft.value.name);
    createdId.value = created.id;
    try {
      await api.saveQuiz(created.id, toYaml(draft.value));
    } catch (err) {
      fieldErrors.value = err instanceof ApiError ? err.errors : [];
      errorText.value = `O quiz foi criado, mas o conteúdo não foi salvo. ${describe(err)}`;
      return;
    }
    await router.push({
      name: "admin-quiz",
      params: { id: created.id },
      query: { tab: "editar" },
    });
  } catch (err) {
    errorText.value = describe(err);
  } finally {
    busy.value = false;
  }
}

async function openCreated() {
  if (createdId.value === null) return;
  await router.push({
    name: "admin-quiz",
    params: { id: createdId.value },
    query: { tab: "editar" },
  });
}
</script>

<template>
  <main
    class="mx-auto flex min-h-dvh w-full max-w-3xl flex-col gap-4 p-4 md:p-6"
  >
    <header class="flex items-center gap-3">
      <UButton
        variant="ghost"
        color="neutral"
        icon="i-lucide-arrow-left"
        aria-label="Voltar para a lista"
        @click="router.push('/admin')"
      />
      <div>
        <h1 class="text-xl font-bold">Novo quiz</h1>
        <p class="text-xs text-gray-500">
          O quiz é salvo como arquivo .qqq.yaml ao criar.
        </p>
      </div>
    </header>

    <UAlert
      v-if="errorText"
      color="error"
      variant="subtle"
      :title="errorText"
    />
    <div v-if="createdId !== null" class="flex gap-2">
      <UButton variant="outline" color="neutral" @click="openCreated"
        >Abrir o quiz criado</UButton
      >
    </div>

    <QuizForm v-model="draft" :disabled="busy" :errors="fieldErrors" />

    <div class="flex gap-2">
      <UButton :loading="busy" :disabled="createdId !== null" @click="save"
        >Criar quiz</UButton
      >
      <UButton
        variant="outline"
        color="neutral"
        :disabled="busy"
        @click="router.push('/admin')"
      >
        Cancelar
      </UButton>
    </div>
  </main>
</template>
