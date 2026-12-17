<script setup lang="ts">
// Player screen: join, lobby, question, reveal, final ranking (specs/20).
import { computed, onMounted, onUnmounted, ref } from "vue";
import { useRoute } from "vue-router";
import { ApiError, api } from "../lib/api";
import { connect, type Connection, type Frame } from "../lib/ws";

type Phase =
  "loading" | "name" | "lobby" | "question" | "reveal" | "finished" | "gone";

type Choice = { index: number; text: string };
type Question = {
  index: number;
  total: number;
  prompt: string;
  choices: Choice[];
  endsAt: number;
};
type Reveal = {
  index: number;
  correct: number;
  counts: number[];
  points?: number;
  myChoice?: number;
};
type Participant = { id: string; name: string; connected: boolean };
type RankRow = { rank: number; name: string; score: number; state: string };
type Profile = {
  participantId: string;
  name: string;
  score: number;
  streak: number;
};

const route = useRoute();
const quizId = Number(route.params.id);

const phase = ref<Phase>("loading");
const quizName = ref("");
const name = ref("");
const me = ref<Profile | null>(null);
const participants = ref<Participant[]>([]);
const question = ref<Question | null>(null);
const reveal = ref<Reveal | null>(null);
const top = ref<RankRow[]>([]);
const ranking = ref<RankRow[]>([]);
const selected = ref<number | null>(null);
const locked = ref(false);
const notice = ref("");
const errorText = ref("");
const busy = ref(false);
const now = ref(Date.now());
const skew = ref(0);

let socket: Connection | null = null;
let ticker: number | undefined;
let retry: number | undefined;

const remainingMs = computed(() => {
  if (!question.value) return 0;
  return Math.max(0, question.value.endsAt - (now.value + skew.value));
});

const remainingLabel = computed(() => {
  const seconds = Math.ceil(remainingMs.value / 1000);
  return `${seconds}s`;
});

const progress = computed(() => {
  if (!question.value) return 0;
  const total = 30000;
  return Math.min(100, Math.max(0, (remainingMs.value / total) * 100));
});

const myRank = computed(() => {
  if (!me.value) return null;
  return ranking.value.find((row) => row.name === me.value?.name) ?? null;
});

function onFrame(frame: Frame) {
  switch (frame.type) {
    case "hello_ok": {
      const data = frame.data as {
        serverTime: number;
        state: { status: string; question?: Question };
        quiz: { name: string };
        me?: Profile;
        participants: Participant[];
      };
      skew.value = data.serverTime - Date.now();
      quizName.value = data.quiz.name;
      me.value = data.me ?? null;
      participants.value = data.participants ?? [];
      if (!data.me) {
        phase.value = "name";
        return;
      }
      if (data.state.question) {
        question.value = data.state.question;
        phase.value = "question";
        return;
      }
      phase.value = data.state.status === "running" ? "reveal" : "lobby";
      return;
    }
    case "lobby":
      participants.value = (frame.data.participants as Participant[]) ?? [];
      if (phase.value === "loading" || phase.value === "name")
        phase.value = "lobby";
      return;
    case "question": {
      const data = frame.data as unknown as Question;
      question.value = data;
      reveal.value = null;
      selected.value = null;
      locked.value = false;
      notice.value = "";
      phase.value = "question";
      return;
    }
    case "reveal": {
      const data = frame.data as unknown as Reveal;
      reveal.value = data;
      selected.value = data.myChoice ?? selected.value;
      phase.value = "reveal";
      return;
    }
    case "leaderboard": {
      top.value = (frame.data.top as RankRow[]) ?? [];
      // Keep the header score in sync with the official scoreboard.
      if (me.value) {
        const mine = top.value.find((row) => row.name === me.value?.name);
        if (mine) me.value = { ...me.value, score: mine.score };
      }
      return;
    }
    case "finished":
      ranking.value = (frame.data.ranking as RankRow[]) ?? [];
      phase.value = "finished";
      return;
    case "answer_accepted":
      notice.value = frame.data.changed
        ? "Resposta alterada."
        : "Resposta registrada!";
      return;
    case "answer_locked":
      locked.value = true;
      notice.value = "Resposta travada.";
      return;
    case "answer_rejected": {
      const code = String(frame.data.code);
      notice.value =
        code === "LATE"
          ? "O tempo acabou."
          : code === "CLOSED"
            ? "A pergunta já fechou."
            : code === "LOCKED"
              ? "Sua resposta já foi travada."
              : "Não foi possível registrar.";
      return;
    }
    case "error":
      errorText.value = String(frame.data.message ?? "");
      return;
  }
}

function openSocket() {
  if (retry) {
    window.clearInterval(retry);
    retry = undefined;
  }
  socket?.close();
  socket = connect({
    onFrame,
    onClose: (event) => {
      if (event.code === 4401 || event.code === 4403) {
        phase.value = "name";
      }
    },
  });
}

async function joinNow() {
  busy.value = true;
  errorText.value = "";
  try {
    await api.join(quizId, name.value.trim());
    me.value = null;
    phase.value = "loading";
    openSocket();
  } catch (err) {
    if (err instanceof ApiError) {
      errorText.value = err.detail ?? err.message;
    } else {
      errorText.value = "Não foi possível entrar. Tente de novo.";
    }
  } finally {
    busy.value = false;
  }
}

function choose(index: number) {
  if (locked.value) return;
  selected.value = index;
  socket?.send("answer", { choice: index });
}

// barWidth sizes the bar of one choice in the reveal screen.
function barWidth(data: Reveal, index: number): number {
  const total = data.counts.reduce((sum, value) => sum + value, 0);
  if (!total) return 0;
  return ((data.counts[index] ?? 0) / total) * 100;
}

function stateLabel(state: string) {
  return state === "conectado" ? "na sala" : "saiu";
}

// waitForQuiz retries while the quiz is disabled: the presenter may enable it a
// few seconds after the player scans the code (D-33).
async function waitForQuiz(first: boolean) {
  try {
    const meta = await api.quizMeta(quizId);
    quizName.value = meta.name;
    if (phase.value === "gone") phase.value = "loading";
    openSocket();
  } catch {
    phase.value = "gone";
    if (first) {
      retry = window.setInterval(() => void waitForQuiz(false), 3000);
    }
  }
}

onMounted(async () => {
  ticker = window.setInterval(() => {
    now.value = Date.now();
  }, 200);
  await waitForQuiz(true);
});

onUnmounted(() => {
  socket?.close();
  if (ticker) window.clearInterval(ticker);
  if (retry) window.clearInterval(retry);
});
</script>

<template>
  <main class="mx-auto flex min-h-dvh w-full max-w-md flex-col gap-4 p-4">
    <header class="flex items-center justify-between gap-3 pt-2">
      <div class="min-w-0">
        <p
          class="truncate text-xs font-medium tracking-wide text-gray-500 uppercase"
        >
          {{ quizName || "quaquaquiz" }}
        </p>
        <h1 class="truncate text-xl font-bold">
          {{ me?.name ?? "Entrar na partida" }}
        </h1>
      </div>
      <UBadge v-if="me" color="success" variant="subtle"
        >{{ me.score }} pts</UBadge
      >
    </header>

    <UAlert
      v-if="errorText"
      color="error"
      variant="subtle"
      :title="errorText"
      icon="i-lucide-alert-triangle"
    />

    <!-- Code screen: the id was not found or the quiz is disabled (D-33). -->
    <UCard v-if="phase === 'gone'">
      <p class="text-center text-sm text-gray-600">
        Este quiz não está disponível. Confira o código ou peça o link ao
        apresentador.
      </p>
    </UCard>

    <UCard v-else-if="phase === 'loading'">
      <p class="animate-pulse text-center text-sm text-gray-500">Conectando…</p>
    </UCard>

    <UCard v-else-if="phase === 'name'">
      <form class="flex flex-col gap-4" @submit.prevent="joinNow">
        <div>
          <h2 class="text-base font-semibold">Qual é o seu nome?</h2>
          <p class="text-sm text-gray-500">De 2 a 20 caracteres.</p>
        </div>
        <UInput
          v-model="name"
          size="xl"
          placeholder="Seu nome"
          maxlength="20"
          autocomplete="off"
          autofocus
        />
        <UButton
          type="submit"
          size="xl"
          block
          :loading="busy"
          :disabled="name.trim().length < 2"
        >
          Entrar
        </UButton>
      </form>
    </UCard>

    <!-- Lobby (specs/20 §3) -->
    <template v-else-if="phase === 'lobby'">
      <UCard>
        <div class="flex items-center justify-between">
          <h2 class="font-semibold">Sala de espera</h2>
          <UBadge color="neutral" variant="subtle">{{
            participants.length
          }}</UBadge>
        </div>
        <p class="mt-1 text-sm text-gray-500">
          Aguardando o apresentador iniciar a partida.
        </p>
        <ul class="mt-4 flex flex-col gap-1">
          <li
            v-for="p in participants"
            :key="p.id"
            class="flex items-center justify-between rounded-lg px-2 py-1 text-sm"
            :class="
              p.id === me?.participantId ? 'bg-primary/10 font-semibold' : ''
            "
          >
            <span class="truncate">{{ p.name }}</span>
            <span class="text-xs text-gray-400">{{
              stateLabel(p.connected ? "conectado" : "")
            }}</span>
          </li>
        </ul>
      </UCard>
    </template>

    <!-- Question (specs/20 §4) -->
    <template v-else-if="phase === 'question' && question">
      <div class="flex items-center justify-between text-sm text-gray-500">
        <span>Pergunta {{ question.index + 1 }} de {{ question.total }}</span>
        <span
          class="font-mono tabular-nums"
          :class="remainingMs < 5000 ? 'text-red-500' : ''"
        >
          {{ remainingLabel }}
        </span>
      </div>
      <div class="h-1.5 w-full overflow-hidden rounded-full bg-gray-200">
        <div
          class="h-full bg-primary transition-[width] duration-200"
          :style="{ width: `${progress}%` }"
        />
      </div>

      <h2 class="text-lg leading-snug font-semibold">{{ question.prompt }}</h2>

      <div class="flex flex-col gap-2">
        <button
          v-for="choice in question.choices"
          :key="choice.index"
          type="button"
          class="flex items-center gap-3 rounded-xl border p-3 text-left text-base transition disabled:cursor-not-allowed disabled:opacity-80"
          :class="
            selected === choice.index
              ? 'border-emerald-600 bg-emerald-50 text-gray-800 font-semibold shadow-sm ring-2 ring-emerald-600/25'
              : 'border-gray-200 text-gray-500 hover:border-gray-300 hover:bg-gray-50'
          "
          :disabled="locked"
          :aria-pressed="selected === choice.index"
          :aria-label="`Alternativa ${String.fromCharCode(65 + choice.index)}: ${choice.text}${selected === choice.index ? ' (selecionada)' : ''}`"
          @click="choose(choice.index)"
        >
          <span
            class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg text-xs font-bold"
            :class="
              selected === choice.index
                ? 'bg-emerald-700 text-white'
                : 'bg-gray-100 text-gray-500'
            "
          >
            {{ String.fromCharCode(65 + choice.index) }}
          </span>
          <span class="min-w-0 flex-1">{{ choice.text }}</span>
          <!-- A marca não é só cor: quem não distingue verde vê o check (specs/09 §2) -->
          <svg
            v-if="selected === choice.index"
            class="h-5 w-5 shrink-0 text-emerald-700"
            viewBox="0 0 20 20"
            fill="currentColor"
            aria-hidden="true"
          >
            <path
              fill-rule="evenodd"
              d="M16.7 5.3a1 1 0 0 1 0 1.4l-7.5 7.5a1 1 0 0 1-1.4 0L3.3 9.7a1 1 0 1 1 1.4-1.4l3.8 3.8 6.8-6.8a1 1 0 0 1 1.4 0Z"
              clip-rule="evenodd"
            />
          </svg>
        </button>
      </div>

      <p v-if="notice" class="text-center text-sm text-gray-500">
        {{ notice }}
      </p>
      <p v-else class="text-center text-xs text-gray-400">
        Toque para responder. Você pode trocar até o tempo acabar.
      </p>
    </template>

    <!-- Reveal + partial leaderboard (specs/20 §5) -->
    <template v-else-if="phase === 'reveal' && reveal && question">
      <h2 class="text-lg leading-snug font-semibold">{{ question.prompt }}</h2>

      <div class="flex flex-col gap-2">
        <div
          v-for="choice in question.choices"
          :key="choice.index"
          class="rounded-xl border p-3"
          :class="
            choice.index === reveal.correct
              ? 'border-emerald-600 bg-emerald-50 text-gray-800'
              : choice.index === reveal.myChoice
                ? 'border-gray-300 bg-gray-50 text-gray-600'
                : 'border-gray-200 text-gray-500'
          "
        >
          <div class="flex items-center justify-between text-sm">
            <span
              :class="choice.index === reveal.correct ? 'font-semibold' : ''"
            >
              {{ choice.text }}
              <span v-if="choice.index === reveal.correct"> ✅</span>
              <span v-if="choice.index === reveal.myChoice">
                · sua resposta</span
              >
            </span>
            <span class="font-mono tabular-nums text-gray-500">
              {{ reveal.counts[choice.index] ?? 0 }}
            </span>
          </div>
          <div
            class="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-gray-200"
          >
            <div
              class="h-full"
              :class="
                choice.index === reveal.correct
                  ? 'bg-emerald-600'
                  : 'bg-gray-400'
              "
              :style="{ width: `${barWidth(reveal, choice.index)}%` }"
            />
          </div>
        </div>
      </div>

      <UCard v-if="typeof reveal.points === 'number'">
        <p class="text-center text-sm">
          <template v-if="reveal.myChoice === undefined || reveal.myChoice < 0">
            Você não respondeu esta pergunta.
          </template>
          <template v-else-if="reveal.points > 0">
            Você ganhou <strong>+{{ reveal.points }}</strong> pontos.
          </template>
          <template v-else> Resposta incorreta desta vez. </template>
        </p>
      </UCard>

      <UCard v-if="top.length">
        <h3 class="text-sm font-semibold">Placar parcial</h3>
        <ol class="mt-2 flex flex-col gap-1 text-sm">
          <li v-for="row in top" :key="row.rank" class="flex justify-between">
            <span class="truncate">{{ row.rank }}. {{ row.name }}</span>
            <span class="font-mono tabular-nums">{{ row.score }}</span>
          </li>
        </ol>
      </UCard>

      <p class="text-center text-xs text-gray-400">
        Aguardando a próxima pergunta…
      </p>
    </template>

    <!-- Final ranking (specs/20 §6) -->
    <template v-else-if="phase === 'finished'">
      <UCard>
        <h2 class="text-center text-lg font-bold">Fim do quiz!</h2>
        <p v-if="myRank" class="mt-1 text-center text-sm text-gray-500">
          Você ficou em {{ myRank.rank }}º lugar com {{ myRank.score }} pontos.
        </p>
        <ol class="mt-4 flex flex-col gap-1 text-sm">
          <li
            v-for="row in ranking"
            :key="row.rank + row.name"
            class="flex justify-between rounded-lg px-2 py-1"
            :class="row.name === me?.name ? 'bg-primary/10 font-semibold' : ''"
          >
            <span class="truncate">{{ row.rank }}. {{ row.name }}</span>
            <span class="font-mono tabular-nums">{{ row.score }}</span>
          </li>
        </ol>
      </UCard>
    </template>
  </main>
</template>
