<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Empresas e lojas' })
const { dados, plano } = useDados()
const lojasDe = (id: string) => dados.value.lojas.filter(l => l.empresaId === id)
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Empresas e lojas</h1>
      <NuxtLink to="/admin/nova-loja" class="botao">Cadastrar loja</NuxtLink>
    </div>
    <section v-for="e in dados.empresas" :key="e.id" class="cartao mt-6">
      <div class="p-5">
        <h2 class="text-xl">{{ e.nome }}</h2>
        <p class="text-sm text-nevoa">Dono: {{ e.dono }} · {{ e.email }}</p>
      </div>
      <ul class="divide-y divide-linha border-t border-linha">
        <li v-for="l in lojasDe(e.id)" :key="l.id" class="flex flex-wrap items-center gap-x-6 gap-y-2 px-5 py-4">
          <div class="min-w-40 flex-1">
            <NuxtLink :to="`/painel/${l.id}/produtos`" class="font-medium underline underline-offset-4">{{ l.nome }}</NuxtLink>
            <p class="text-sm text-nevoa">{{ l.cidade }}, {{ l.uf }}</p>
          </div>
          <span class="text-sm">Licença {{ plano(l.licenca.planoId)?.nome }}</span>
          <SeloLicenca :licenca="l.licenca" />
        </li>
      </ul>
    </section>
  </div>
</template>
