<script setup lang="ts">
// Panel screen for one quiz: state machine, share, participants, live ranking
// and the YAML editor (specs/17 §2).
import { computed, onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import QRCode from "qrcode";
import {
  ApiError,
  api,
  type ParticipantRow,
  type QuizDetail,
  type RankRow,
} from "../lib/api";
import QuizForm from "../components/QuizForm.vue";
import {
  fromDetail,
  toYaml,
  validateDraft,
  type DraftError,
  type QuizDraft,
} from "../lib/quizDraft";

type Tab = "partida" | "perguntas" | "editar";

const route = useRoute();
const router = useRouter();
const quizId = Number(route.params.id);

const quiz = ref<QuizDetail | null>(null);
const participants = ref<ParticipantRow[]>([]);
const ranking = ref<RankRow[]>([]);
const tab = ref<Tab>(route.query.tab === "editar" ? "editar" : "partida");
const draft = ref<QuizDraft | null>(null);
const yamlText = ref("");
const editMode = ref<"form" | "yaml">("form");
const fieldErrors = ref<DraftError[]>([]);
const qr = ref("");
const joinUrl = ref("");
const notice = ref("");
const errorText = ref("");
const busy = ref(false);
const resultFile = ref("");

let poll: number | undefined;

const canEdit = computed(
  () => quiz.value?.state === "loaded" || quiz.value?.state === "finished",
);
const canEnable = computed(() => canEdit.value);
const canStart = computed(() => quiz.value?.state === "enabled");
const canStop = computed(() => quiz.value?.state === "running");
const shareable = computed(
  () => quiz.value?.state === "enabled" || quiz.value?.state === "running",
);

const stateLabel = computed(() => {
  switch (quiz.value?.state) {
    case "loaded":
      return "desabilitado";
    case "enabled":
      return "recebendo jogadores";
    case "running":
      return "em andamento";
    case "finished":
      return "finalizado";
    default:
      return "—";
  }
});

const stateColor = computed(() => {
  switch (quiz.value?.state) {
    case "enabled":
      return "success";
    case "running":
      return "warning";
    case "finished":
      return "info";
    default:
      return "neutral";
  }
});

function handle(err: unknown) {
  if (err instanceof ApiError) {
    errorText.value = err.errors.length
      ? `${err.detail ?? err.message}: ${err.errors.map((e) => `${e.path} — ${e.message}`).join("; ")}`
      : (err.detail ?? err.message);
  } else {
    errorText.value = "Não foi possível concluir a ação.";
  }
}

async function load() {
  try {
    quiz.value = await api.getQuiz(quizId);
    if (!draft.value) {
      draft.value = fromDetail(quiz.value);
    }
    await buildShare();
  } catch (err) {
    handle(err);
  }
}

async function loadLive() {
  try {
    const [people, results] = await Promise.all([
      api.participants(quizId),
      api.results(quizId),
    ]);
    participants.value = people.items;
    ranking.value = results.items;
  } catch {
    // Polling is best effort; the visible error comes from the actions.
  }
}

async function buildShare() {
  if (!quiz.value) return;
  const url = `${window.location.origin}/q/${quiz.value.id}`;
  joinUrl.value = url;
  try {
    qr.value = await QRCode.toDataURL(url, { margin: 1, width: 220 });
  } catch {
    qr.value = "";
  }
}

async function run(action: () => Promise<unknown>, done: string) {
  busy.value = true;
  errorText.value = "";
  notice.value = "";
  try {
    // An action may return its own message (e.g. the last advance finishing the
    // match); otherwise the generic one is shown.
    const message = await action();
    notice.value = typeof message === "string" && message ? message : done;
    await load();
    await loadLive();
  } catch (err) {
    handle(err);
  } finally {
    busy.value = false;
  }
}

const enable = () =>
  run(() => api.enable(quizId), "Quiz habilitado. Já pode receber jogadores.");
const disable = () => run(() => api.disable(quizId), "Quiz desabilitado.");
const start = () => run(() => api.start(quizId), "Partida iniciada.");
const next = () =>
  run(async () => {
    const out = await api.next(quizId);
    // The last advance finishes the match and writes the report (L-5).
    if (out.resultFile) {
      resultFile.value = out.resultFile;
      return out.partial
        ? "Partida finalizada e resultado parcial gravado."
        : "Partida finalizada e resultado gravado.";
    }
    return "";
  }, "Próxima pergunta liberada.");

const stop = () =>
  run(async () => {
    const out = await api.stop(quizId);
    resultFile.value = out.resultFile;
    return out.partial
      ? "Partida encerrada e resultado parcial gravado."
      : "Partida encerrada e resultado gravado.";
  }, "Partida encerrada e resultado gravado.");

// Switching to the YAML view generates the text from the form; leaving it
// discards unsaved YAML edits (there is no YAML parser in the browser).
watch(editMode, (mode, previous) => {
  if (!draft.value) return;
  if (mode === "yaml") {
    yamlText.value = toYaml(draft.value);
  } else if (previous === "yaml" && yamlText.value !== toYaml(draft.value)) {
    if (!window.confirm("Descartar as alterações feitas no YAML?")) {
      editMode.value = "yaml";
      return;
    }
    yamlText.value = "";
  }
});

async function save() {
  busy.value = true;
  errorText.value = "";
  notice.value = "";
  fieldErrors.value = [];
  let body: string;
  if (editMode.value === "form") {
    if (!draft.value) return;
    const problems = validateDraft(draft.value);
    if (problems.length > 0) {
      fieldErrors.value = problems;
      errorText.value = "Corrija os campos destacados antes de salvar.";
      busy.value = false;
      return;
    }
    body = toYaml(draft.value);
  } else {
    body = yamlText.value;
  }
  try {
    quiz.value = await api.saveQuiz(quizId, body);
    draft.value = fromDetail(quiz.value);
    yamlText.value = "";
    notice.value = "Quiz salvo.";
  } catch (err) {
    if (err instanceof ApiError && err.errors.length > 0) {
      fieldErrors.value = err.errors;
    }
    handle(err);
  } finally {
    busy.value = false;
  }
}

function discardEdits() {
  if (quiz.value) draft.value = fromDetail(quiz.value);
  yamlText.value = "";
  fieldErrors.value = [];
  errorText.value = "";
}

function copyLink() {
  void navigator.clipboard.writeText(joinUrl.value);
}

function moderate(pid: string, name: string, action: "kick" | "ban") {
  const verb = action === "ban" ? "banir" : "remover";
  if (!window.confirm(`Confirma ${verb} ${name}?`)) return;
  void run(
    () => api.moderate(quizId, pid, action),
    `${name}: ${verb === "banir" ? "banido" : "removido"}.`,
  );
}

onMounted(async () => {
  await load();
  await loadLive();
  poll = window.setInterval(loadLive, 2000);
});

onUnmounted(() => {
  if (poll) window.clearInterval(poll);
});
</script>

<template>
  <main
    class="mx-auto flex min-h-dvh w-full max-w-3xl flex-col gap-4 p-4 md:p-6"
  >
    <header class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-3">
        <UButton
          variant="ghost"
          color="neutral"
          icon="i-lucide-arrow-left"
          @click="router.push('/admin')"
        />
        <div>
          <h1 class="text-xl font-bold">{{ quiz?.name ?? "Quiz" }}</h1>
          <p class="font-mono text-xs text-gray-500">
            código {{ quiz?.id }} · {{ quiz?.file }}
          </p>
        </div>
      </div>
      <UBadge :color="stateColor" variant="subtle">{{ stateLabel }}</UBadge>
    </header>

    <UAlert
      v-if="errorText"
      color="error"
      variant="subtle"
      :title="errorText"
    />
    <UAlert v-if="notice" color="success" variant="subtle" :title="notice" />
    <UAlert
      v-if="quiz?.error"
      color="warning"
      variant="subtle"
      title="O arquivo tem um erro e o quiz não pode rodar"
      :description="quiz.error"
    />
    <UAlert
      v-for="warning in quiz?.warnings ?? []"
      :key="warning"
      color="warning"
      variant="subtle"
      :title="warning"
    />

    <div class="flex gap-2 border-b pb-2">
      <UButton
        v-for="item in ['partida', 'perguntas', 'editar'] as Tab[]"
        :key="item"
        :variant="tab === item ? 'solid' : 'ghost'"
        :color="tab === item ? 'primary' : 'neutral'"
        size="sm"
        class="capitalize"
        @click="tab = item"
      >
        {{ item }}
      </UButton>
    </div>

    <!-- Partida -->
    <template v-if="tab === 'partida'">
      <UCard>
        <div class="flex flex-wrap gap-2">
          <UButton
            v-if="canEnable"
            :loading="busy"
            icon="i-lucide-power"
            @click="enable"
          >
            Habilitar
          </UButton>
          <UButton
            v-if="canStart"
            :loading="busy"
            icon="i-lucide-play"
            @click="start"
          >
            Iniciar partida
          </UButton>
          <UButton
            v-if="canStop"
            :loading="busy"
            icon="i-lucide-skip-forward"
            @click="next"
          >
            Próxima pergunta
          </UButton>
          <UButton
            v-if="canStop"
            :loading="busy"
            icon="i-lucide-square"
            color="error"
            @click="stop"
          >
            Encerrar e gravar resultado
          </UButton>
          <UButton
            v-if="quiz?.state === 'enabled'"
            :loading="busy"
            variant="outline"
            color="neutral"
            @click="disable"
          >
            Desabilitar
          </UButton>
        </div>
        <p class="mt-3 text-sm text-gray-500">
          <template v-if="quiz?.state === 'loaded'">
            Habilitar libera o link para os jogadores. Ninguém entra enquanto o
            quiz está desabilitado.
          </template>
          <template v-else-if="quiz?.state === 'enabled'">
            Compartilhe o código ou o QR abaixo. Inicie quando todos estiverem
            na sala.
          </template>
          <template v-else-if="quiz?.state === 'running'">
            A partida está rodando. Encerrar grava o resultado e desabilita o
            quiz.
          </template>
          <template v-else-if="quiz?.state === 'finished'">
            Partida finalizada. O resultado foi gravado; o quiz pode ser
            habilitado de novo.
          </template>
        </p>
        <p
          v-if="resultFile"
          class="mt-2 font-mono text-xs break-all text-gray-500"
        >
          {{ resultFile }}
        </p>
      </UCard>

      <UCard v-if="shareable">
        <div
          class="flex flex-col items-center gap-3 sm:flex-row sm:items-start"
        >
          <img
            v-if="qr"
            :src="qr"
            alt="QR code para entrar no quiz"
            class="h-44 w-44"
          />
          <div class="min-w-0 flex-1">
            <p class="text-xs tracking-wide text-gray-500 uppercase">
              Código na tela
            </p>
            <p class="font-mono text-5xl font-bold tracking-[0.2em]">
              {{ quiz?.id }}
            </p>
            <p class="mt-3 text-xs tracking-wide text-gray-500 uppercase">
              Link
            </p>
            <p class="font-mono text-sm break-all">{{ joinUrl }}</p>
            <UButton
              class="mt-2"
              size="xs"
              variant="outline"
              color="neutral"
              icon="i-lucide-copy"
              @click="copyLink"
            >
              Copiar link
            </UButton>
          </div>
        </div>
      </UCard>

      <UCard>
        <div class="flex items-center justify-between">
          <h2 class="font-semibold">Jogadores na sala</h2>
          <UBadge color="neutral" variant="subtle">{{
            participants.length
          }}</UBadge>
        </div>
        <p v-if="!participants.length" class="mt-2 text-sm text-gray-500">
          Ninguém conectado ainda.
        </p>
        <ul class="mt-3 divide-y">
          <li
            v-for="person in participants"
            :key="person.id"
            class="flex items-center justify-between gap-2 py-2"
          >
            <div class="min-w-0">
              <p class="truncate text-sm font-medium">{{ person.name }}</p>
              <p class="text-xs text-gray-500">
                {{ person.state }} · {{ person.score }} pts
              </p>
            </div>
            <div class="flex shrink-0 gap-1">
              <UButton
                size="xs"
                variant="ghost"
                color="neutral"
                @click="moderate(person.id, person.name, 'kick')"
              >
                remover
              </UButton>
              <UButton
                size="xs"
                variant="ghost"
                color="error"
                @click="moderate(person.id, person.name, 'ban')"
              >
                banir
              </UButton>
            </div>
          </li>
        </ul>
      </UCard>

      <UCard v-if="ranking.length">
        <h2 class="font-semibold">Prévia do placar</h2>
        <ol class="mt-2 flex flex-col gap-1 text-sm">
          <li
            v-for="row in ranking"
            :key="row.rank + row.name"
            class="flex justify-between gap-2"
          >
            <span class="truncate">{{ row.rank }}. {{ row.name }}</span>
            <span class="font-mono tabular-nums">{{ row.score }}</span>
          </li>
        </ol>
      </UCard>
    </template>

    <!-- Perguntas (read only, with the answer key) -->
    <template v-else-if="tab === 'perguntas'">
      <UCard>
        <ol class="flex flex-col gap-4">
          <li v-for="(question, index) in quiz?.questions ?? []" :key="index">
            <p class="font-semibold">{{ index + 1 }}. {{ question.prompt }}</p>
            <ul class="mt-1 text-sm">
              <li
                v-for="(choice, choiceIndex) in question.choices"
                :key="choiceIndex"
                :class="
                  choiceIndex === question.correct
                    ? 'font-semibold text-green-600'
                    : 'text-gray-600'
                "
              >
                {{ String.fromCharCode(65 + choiceIndex) }}) {{ choice }}
                <span v-if="choiceIndex === question.correct"> ✅</span>
              </li>
            </ul>
          </li>
        </ol>
      </UCard>
    </template>

    <!-- Editar -->
    <template v-else>
      <UAlert
        v-if="!canEdit"
        color="warning"
        variant="subtle"
        title="Pare a partida para editar"
        class="mb-3"
      />
      <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
        <p class="text-sm text-gray-500">
          Salvar valida tudo e regrava o arquivo (a versão anterior fica
          guardada num .bak).
        </p>
        <div class="flex gap-1" role="group" aria-label="Modo de edição">
          <UButton
            size="sm"
            :variant="editMode === 'form' ? 'solid' : 'outline'"
            color="primary"
            :aria-pressed="editMode === 'form'"
            @click="editMode = 'form'"
            >Formulário</UButton
          >
          <UButton
            size="sm"
            :variant="editMode === 'yaml' ? 'solid' : 'outline'"
            color="primary"
            :aria-pressed="editMode === 'yaml'"
            @click="editMode = 'yaml'"
            >YAML (avançado)</UButton
          >
        </div>
      </div>

      <QuizForm
        v-if="editMode === 'form' && draft"
        v-model="draft"
        :disabled="!canEdit"
        :errors="fieldErrors"
      />

      <UCard v-else>
        <textarea
          v-model="yamlText"
          spellcheck="false"
          rows="24"
          class="w-full rounded-lg border border-gray-200 bg-white p-3 font-mono text-xs leading-relaxed text-black outline-none focus:border-primary disabled:opacity-50"
          :disabled="!canEdit"
        />
      </UCard>

      <div class="mt-4 flex gap-2">
        <UButton :loading="busy" :disabled="!canEdit" @click="save"
          >Salvar</UButton
        >
        <UButton
          variant="outline"
          color="neutral"
          :disabled="!quiz"
          @click="discardEdits"
        >
          Descartar alterações
        </UButton>
      </div>
    </template>
  </main>
</template>
