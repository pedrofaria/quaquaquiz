<script setup lang="ts">
import { useRoute } from 'vue-router'

const route = useRoute()
</script>

<template>
  <main class="mx-auto max-w-3xl space-y-4 p-6">
    <UButton to="/admin" variant="ghost" icon="i-lucide-arrow-left" label="Voltar" />
    <h1 class="text-2xl font-bold">Quiz {{ route.params.id }}</h1>
    <UCard>
      <p class="text-sm text-gray-500">
        Edição, compartilhamento e controle da partida chegam na M3/M4.
      </p>
    </UCard>
  </main>
</template>
