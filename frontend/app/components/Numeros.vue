<script setup lang="ts">
defineProps<{ itens: { nome: string, valor: number | string, para?: string, detalhe?: string }[] }>()
</script>

<template>
  <dl class="cartao grid grid-cols-2 gap-px overflow-hidden bg-base-300 sm:grid-cols-4">
    <div v-for="i in itens" :key="i.nome" class="flex flex-col-reverse justify-end bg-base-100 p-4">
      <dt class="text-sm text-base-content/70"><NuxtLink v-if="i.para" :to="i.para" class="link">{{ i.nome }}</NuxtLink><template v-else>{{ i.nome }}</template><span v-if="i.detalhe" class="block">{{ i.detalhe }}</span></dt>
      <dd class="font-titulo text-3xl font-semibold">{{ typeof i.valor === 'number' ? formatarNumero(i.valor) : i.valor }}</dd>
    </div>
  </dl>
</template>
