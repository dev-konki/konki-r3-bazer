<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Licenças' })
const { data: lojas, error, refresh } = await useFetch<LicencaDaLoja[]>('/api/admin/licencas')
</script>

<template>
  <div>
    <h1 class="text-3xl">Licenças</h1>
    <p class="mt-1 text-nevoa">As que ficam sem licença antes aparecem primeiro. Para contratar, renovar ou ajustar, abra a loja.</p>
    <p v-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar as licenças. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <p v-else-if="!lojas?.length" class="cartao mt-6 p-8 text-nevoa">Nenhuma loja cadastrada ainda.</p>
    <ul v-else class="cartao mt-6 divide-y divide-linha">
      <li v-for="l in lojas" :key="l.lojaId" class="flex flex-wrap items-center justify-between gap-x-6 gap-y-2 p-5">
        <div>
          <h2 class="font-sans text-base font-medium"><NuxtLink :to="`/admin/lojas/${l.lojaId}`" class="underline underline-offset-4">{{ l.loja }}</NuxtLink><span v-if="!l.ativa" class="font-normal text-nevoa"> · desativada</span></h2>
          <p v-if="l.atual" class="text-sm text-nevoa">{{ l.atual.plano }}, {{ precoPorPeriodo(l.atual) }}</p>
          <p v-if="l.proxima" class="text-sm text-nevoa">{{ l.atual ? 'Próxima' : 'Contratada' }}: {{ l.proxima.plano }}, a partir de {{ formatarData(l.proxima.inicio) }}</p>
        </div>
        <SeloLicenca v-if="l.atual" :licenca="{ ...l.atual, suspensa: false }" />
        <p v-else class="text-sm font-medium" :class="!l.proxima && 'text-alerta'">{{ l.proxima ? 'Ainda não começou' : 'Sem licença' }}</p>
      </li>
    </ul>
  </div>
</template>
