<script setup lang="ts">
// Visual editor for one quiz (specs/13 M3, 17 A1): the presenter fills fields,
// toggles options and reorders questions; nothing here asks for YAML.
import {
  addChoice,
  emptyQuestion,
  removeChoice,
  type DraftError,
  type QuizDraft,
} from "../lib/quizDraft";

const props = defineProps<{
  disabled?: boolean;
  errors?: DraftError[];
}>();

const draft = defineModel<QuizDraft>({ required: true });

function errorFor(path: string): string | undefined {
  return props.errors?.find((e) => e.path === path)?.message;
}

const toggles: { key: keyof QuizDraft["config"]; label: string }[] = [
  { key: "randomizeQuestions", label: "Embaralhar perguntas" },
  {
    key: "randomizeChoices",
    label: "Embaralhar alternativas (na tela do jogador)",
  },
  { key: "showLeaderboard", label: "Mostrar placar ao jogador" },
  { key: "allowLateJoin", label: "Permitir entrar depois do início" },
  { key: "speedScoring", label: "Bônus por velocidade" },
  { key: "lockOnFirstTap", label: "Travar na primeira escolha" },
];

function moveQuestion(index: number, delta: number) {
  const list = draft.value.questions;
  const target = index + delta;
  if (target < 0 || target >= list.length) return;
  const [item] = list.splice(index, 1);
  list.splice(target, 0, item);
}

function removeQuestion(index: number) {
  draft.value.questions.splice(index, 1);
}

function addQuestion() {
  draft.value.questions.push(emptyQuestion());
}

function setCorrect(qIndex: number, choice: number) {
  draft.value.questions[qIndex].correct = choice;
}

function removeQuestionChoice(qIndex: number, choice: number) {
  draft.value.questions[qIndex] = removeChoice(
    draft.value.questions[qIndex],
    choice,
  );
}

function addQuestionChoice(qIndex: number) {
  draft.value.questions[qIndex] = addChoice(draft.value.questions[qIndex]);
}
</script>

<template>
  <div class="flex flex-col gap-6">
    <UCard>
      <template #header>
        <h2 class="font-semibold">Dados do quiz</h2>
      </template>
      <div class="flex flex-col gap-4">
        <UFormField label="Nome do quiz" :error="errorFor('name')">
          <UInput
            v-model="draft.name"
            :disabled="disabled"
            maxlength="120"
            class="w-full"
          />
        </UFormField>

        <div class="grid gap-3 sm:grid-cols-2">
          <UFormField
            label="Tempo por pergunta"
            hint="ex.: 30s ou 1m"
            :error="errorFor('config.questionTime')"
          >
            <UInput
              v-model="draft.config.questionTime"
              :disabled="disabled"
              class="w-full"
            />
          </UFormField>
          <UFormField
            label="Tempo do placar antes da próxima pergunta"
            hint="0s = você avança manualmente"
            :error="errorFor('config.leaderboardTime')"
          >
            <UInput
              v-model="draft.config.leaderboardTime"
              :disabled="disabled"
              class="w-full"
            />
          </UFormField>
        </div>

        <fieldset class="grid gap-2 sm:grid-cols-2">
          <legend class="mb-1 text-sm font-medium">Opções</legend>
          <UCheckbox
            v-for="t in toggles"
            :key="t.key"
            v-model="draft.config[t.key]"
            :label="t.label"
            :disabled="disabled"
          />
        </fieldset>
      </div>
    </UCard>

    <section aria-label="Perguntas" class="flex flex-col gap-4">
      <h2 class="font-semibold">Perguntas ({{ draft.questions.length }})</h2>

      <UCard v-for="(q, qi) in draft.questions" :key="qi">
        <template #header>
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h3 class="font-medium">Pergunta {{ qi + 1 }}</h3>
            <div class="flex gap-1">
              <UButton
                size="xs"
                variant="ghost"
                color="neutral"
                :disabled="disabled || qi === 0"
                :aria-label="`Subir pergunta ${qi + 1}`"
                @click="moveQuestion(qi, -1)"
                >Subir</UButton
              >
              <UButton
                size="xs"
                variant="ghost"
                color="neutral"
                :disabled="disabled || qi === draft.questions.length - 1"
                :aria-label="`Descer pergunta ${qi + 1}`"
                @click="moveQuestion(qi, 1)"
                >Descer</UButton
              >
              <UButton
                size="xs"
                variant="ghost"
                color="error"
                :disabled="disabled"
                :aria-label="`Remover pergunta ${qi + 1}`"
                @click="removeQuestion(qi)"
                >Remover</UButton
              >
            </div>
          </div>
        </template>

        <div class="flex flex-col gap-4">
          <UFormField
            label="Enunciado"
            :error="errorFor(`questions[${qi}].prompt`)"
          >
            <UTextarea
              v-model="q.prompt"
              :disabled="disabled"
              :rows="2"
              maxlength="300"
              class="w-full"
            />
          </UFormField>

          <div class="flex flex-col gap-2">
            <p class="text-sm font-medium">
              Alternativas
              <span class="font-normal text-gray-500">(marque a correta)</span>
            </p>
            <p
              v-if="errorFor(`questions[${qi}].choices`)"
              class="text-sm text-red-600"
            >
              {{ errorFor(`questions[${qi}].choices`) }}
            </p>

            <div
              v-for="(choice, ci) in q.choices"
              :key="ci"
              class="flex items-start gap-2"
            >
              <label class="mt-2 flex items-center gap-1 text-sm">
                <input
                  type="radio"
                  :name="`correct-${qi}`"
                  :checked="q.correct === ci"
                  :disabled="disabled"
                  :aria-label="`Alternativa ${ci + 1} é a correta`"
                  @change="setCorrect(qi, ci)"
                />
                <span class="sr-only">correta</span>
              </label>
              <div class="flex-1">
                <UInput
                  v-model="q.choices[ci]"
                  :disabled="disabled"
                  maxlength="120"
                  :placeholder="`Alternativa ${ci + 1}`"
                  :aria-label="`Texto da alternativa ${ci + 1}`"
                  :color="
                    errorFor(`questions[${qi}].choices[${ci}]`)
                      ? 'error'
                      : 'primary'
                  "
                  class="w-full"
                />
                <p
                  v-if="errorFor(`questions[${qi}].choices[${ci}]`)"
                  class="mt-1 text-sm text-red-600"
                >
                  {{ errorFor(`questions[${qi}].choices[${ci}]`) }}
                </p>
              </div>
              <UButton
                size="xs"
                variant="ghost"
                color="error"
                :disabled="disabled || q.choices.length <= 2"
                :aria-label="`Remover alternativa ${ci + 1}`"
                @click="removeQuestionChoice(qi, ci)"
                >Remover</UButton
              >
            </div>

            <div>
              <UButton
                size="xs"
                variant="outline"
                color="neutral"
                :disabled="disabled"
                @click="addQuestionChoice(qi)"
                >Adicionar alternativa</UButton
              >
            </div>
            <p
              v-if="errorFor(`questions[${qi}].correct`)"
              class="text-sm text-red-600"
            >
              {{ errorFor(`questions[${qi}].correct`) }}
            </p>
          </div>
        </div>
      </UCard>

      <p v-if="errorFor('questions')" class="text-sm text-red-600">
        {{ errorFor("questions") }}
      </p>
      <div>
        <UButton variant="outline" :disabled="disabled" @click="addQuestion"
          >Adicionar pergunta</UButton
        >
      </div>
    </section>
  </div>
</template>
