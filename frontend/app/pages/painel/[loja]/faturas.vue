<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Faturas' })
const { acesso, pode } = useAcesso()
const { data, error, refresh } = await useFetch<FaturasDaLoja>(`/api/lojas/${acesso.value!.id}/faturas`, { immediate: pode('loja.editar') })
const emAberto = computed(() => data.value?.faturas.find(f => f.situacao === 'aberta' || f.situacao === 'atrasada'))
const outras = computed(() => data.value?.faturas.filter(f => f !== emAberto.value) ?? [])
</script>

<template>
  <div>
    <h1 class="text-3xl">Faturas</h1>
    <p v-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar as faturas. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-else-if="data">
      <section v-if="emAberto" class="cartao mt-6 p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h2 class="text-xl">Fatura nº {{ emAberto.numero }}</h2>
            <p class="mt-1 font-titulo text-3xl font-semibold">{{ formatarPreco(emAberto.valorCentavos) }}</p>
          </div>
          <SeloFatura :fatura="emAberto" />
        </div>
        <p class="mt-2">Plano {{ emAberto.plano }}, por 1 {{ nomesPeriodos[emAberto.periodoMeses] }}. Vencimento em {{ formatarData(emAberto.vencimento) }}.</p>
        <h3 class="mt-5 text-lg">Como pagar</h3>
        <p class="mt-1 break-words whitespace-pre-line">{{ data.comoPagar || 'Fale com a plataforma para combinar o pagamento.' }}</p>
        <p class="mt-4 text-sm text-nevoa">A plataforma confere o pagamento e renova a licença. Confira sempre os dados de pagamento nesta página: não os enviamos por e-mail.</p>
      </section>
      <p v-else class="cartao mt-6 p-5">Nada a pagar agora. A fatura da renovação aparece aqui antes do fim da licença, e o dono recebe um aviso.</p>
      <section v-if="outras.length" class="cartao mt-6 p-5">
        <h2 class="text-xl">Anteriores</h2>
        <ul class="mt-2 divide-y divide-linha">
          <li v-for="f in outras" :key="f.id" class="flex flex-wrap items-center justify-between gap-x-6 gap-y-1 py-3">
            <div>
              <p class="font-medium">Nº {{ f.numero }}, {{ formatarPreco(f.valorCentavos) }}</p>
              <p class="text-sm text-nevoa">Plano {{ f.plano }}<template v-if="f.licencaInicio && f.licencaFim">, de {{ formatarData(f.licencaInicio) }} a {{ formatarData(f.licencaFim) }}</template></p>
            </div>
            <SeloFatura :fatura="f" />
          </li>
        </ul>
      </section>
    </template>
  </div>
</template>
