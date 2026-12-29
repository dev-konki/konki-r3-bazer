<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Plano' })
const { acesso, pode } = useAcesso()
const { id, slug } = acesso.value!
const immediate = pode('loja.editar')
const [{ data: lojas, error, refresh }, { data: licencas, error: erroLicencas, refresh: recarregarLicencas }] = await Promise.all([
  useFetch<UsoDaLoja[]>('/api/eu/lojas', { immediate }),
  useFetch<LicencaGerida[]>(`/api/lojas/${id}/licencas`, { immediate }),
])
const loja = computed(() => lojas.value?.find(l => l.slug === slug))
const nomes = { futura: 'Ainda não começou', vigente: 'Em vigor', tolerancia: 'Vencida, em tolerância', encerrada: 'Encerrada' }
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">{{ loja?.atual ? `Plano ${loja.atual.plano}` : 'Plano' }}</h1>
    <Alerta tipo="erro" v-if="error || erroLicencas" role="alert" class="mt-6">Não deu para carregar o plano. <button class="min-h-11 link link-primary" @click="refresh(); recarregarLicencas()">Tentar de novo</button></Alerta>
    <template v-else-if="loja">
      <p v-if="loja.atual" class="mt-2"><SeloLicenca :licenca="{ ...loja.atual, suspensa: false }" /></p>
      <section class="cartao mt-6 p-4 sm:p-5">
        <h2 class="mb-4 text-xl">Uso</h2>
        <LojaUso :loja="loja" />
        <p class="mt-5 text-sm text-base-content/70">O dono não conta como usuário. A renovação é cobrada em <NuxtLink :to="`/painel/${slug}/faturas`" class="link link-primary">Faturas</NuxtLink>. Para mudar de plano, fale com a plataforma.</p>
      </section>
      <section v-if="licencas?.length" class="cartao mt-6 p-4 sm:p-5">
        <h2 class="text-xl">Licenças</h2>
        <ul class="mt-2 divide-y divide-base-300">
          <li v-for="l in licencas" :key="l.id" class="flex flex-wrap items-center justify-between gap-x-6 gap-y-1 py-3">
            <div>
              <p class="font-medium">{{ l.plano }}, {{ precoPorPeriodo(l) }}</p>
              <p class="text-sm text-base-content/70">De {{ formatarData(l.inicio) }} a {{ formatarData(l.fim) }}</p>
            </div>
            <p class="text-sm">{{ nomes[l.situacao] }}</p>
          </li>
        </ul>
      </section>
    </template>
  </div>
</template>
