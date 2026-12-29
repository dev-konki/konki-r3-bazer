<script setup lang="ts">
defineProps<{ itens: { nome: string, para: string, icone: NomeIcone }[] }>()
</script>

<template>
  <ul class="grid grid-cols-2 gap-3 sm:grid-cols-4">
    <li v-for="i in itens" :key="i.para">
      <NuxtLink :to="i.para" class="cartao flex h-full min-h-24 flex-col justify-between gap-3 p-4 font-medium hover:border-base-content"><Icone :nome="i.icone" class="size-6" /> {{ i.nome }}</NuxtLink>
    </li>
  </ul>
</template>
