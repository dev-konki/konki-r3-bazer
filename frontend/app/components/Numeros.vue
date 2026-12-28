<script setup lang="ts">
defineProps<{ itens: { nome: string, valor: number | string, para?: string, detalhe?: string }[] }>()
</script>

<template>
  <dl class="cartao grid grid-cols-2 gap-px overflow-hidden bg-linha sm:grid-cols-4">
    <div v-for="i in itens" :key="i.nome" class="flex flex-col-reverse justify-end bg-white p-4">
      <dt class="text-sm text-nevoa"><NuxtLink v-if="i.para" :to="i.para" class="underline underline-offset-4">{{ i.nome }}</NuxtLink><template v-else>{{ i.nome }}</template><span v-if="i.detalhe" class="block">{{ i.detalhe }}</span></dt>
      <dd class="font-titulo text-3xl font-semibold">{{ typeof i.valor === 'number' ? formatarNumero(i.valor) : i.valor }}</dd>
    </div>
  </dl>
</template>
