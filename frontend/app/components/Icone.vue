<script setup lang="ts">
defineProps<{ nome: NomeIcone }>()
</script>

<template>
  <svg viewBox="0 0 24 24" class="size-5 shrink-0" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path :d="desenhosDosIcones[nome]" /></svg>
</template>
