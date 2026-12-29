<script setup lang="ts">
/** `linhas`: no celular, um por linha, com o valor à direita. Para dinheiro. */
defineProps<{ linhas?: boolean, itens: { nome: string, valor: number | string, para?: string, detalhe?: string }[] }>()
</script>

<template>
  <dl class="cartao grid gap-px overflow-hidden bg-base-300 sm:grid-cols-4" :class="!linhas && 'grid-cols-2'">
    <div v-for="i in itens" :key="i.nome" class="flex flex-col-reverse justify-end bg-base-100 p-4" :class="linhas && 'max-sm:flex-row max-sm:items-center max-sm:justify-between max-sm:py-3'">
      <dt class="text-sm text-base-content/70"><NuxtLink v-if="i.para" :to="i.para" class="link">{{ i.nome }}</NuxtLink><template v-else>{{ i.nome }}</template><span v-if="i.detalhe" class="block">{{ i.detalhe }}</span></dt>
      <dd class="font-titulo text-2xl font-semibold tabular-nums sm:text-3xl">{{ typeof i.valor === 'number' ? formatarNumero(i.valor) : i.valor }}</dd>
    </div>
  </dl>
</template>
