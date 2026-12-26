<script setup lang="ts">
defineProps<{ titulo?: string, produtos: Produto[], esconderLoja?: boolean, para?: string }>()
</script>

<template>
  <section>
    <div v-if="titulo" class="mb-4 flex items-baseline justify-between gap-4">
      <h2 class="text-2xl">{{ titulo }}</h2>
      <NuxtLink v-if="para" :to="para" class="text-anil underline underline-offset-4">Ver todos</NuxtLink>
    </div>
    <div class="grid grid-cols-2 gap-x-4 gap-y-8 lg:grid-cols-4">
      <ProdutoCartao v-for="p in produtos" :key="p.id" :produto="p" :esconder-loja="esconderLoja" />
    </div>
  </section>
</template>
