<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Licenças' })
const { data: lojas, error, refresh } = await useFetch<LicencaDaLoja[]>('/api/admin/licencas')
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Licenças</h1>
    <p class="mt-1 text-base-content/70">As que ficam sem licença antes aparecem primeiro. Para contratar, renovar ou ajustar, abra a loja.</p>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar as licenças. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <p v-else-if="!lojas?.length" class="cartao mt-6 p-5 sm:p-8 text-base-content/70">Nenhuma loja cadastrada ainda.</p>
    <ul v-else class="cartao mt-6 divide-y divide-base-300">
      <li v-for="l in lojas" :key="l.lojaId" class="flex flex-wrap items-center justify-between gap-x-6 gap-y-2 p-5">
        <div>
          <h2 class="font-sans text-base font-medium"><NuxtLink :to="`/admin/lojas/${l.lojaId}`" class="link">{{ l.loja }}</NuxtLink><span v-if="!l.ativa" class="font-normal text-base-content/70"> · desativada</span></h2>
          <p v-if="l.atual" class="text-sm text-base-content/70">{{ l.atual.plano }}, {{ precoPorPeriodo(l.atual) }}</p>
          <p v-if="l.proxima" class="text-sm text-base-content/70">{{ l.atual ? 'Próxima' : 'Contratada' }}: {{ l.proxima.plano }}, a partir de {{ formatarData(l.proxima.inicio) }}</p>
        </div>
        <SeloLicenca v-if="l.atual" :licenca="{ ...l.atual, suspensa: false }" />
        <p v-else class="text-sm font-medium" :class="!l.proxima && 'text-error'">{{ l.proxima ? 'Ainda não começou' : 'Sem licença' }}</p>
      </li>
    </ul>
  </div>
</template>
