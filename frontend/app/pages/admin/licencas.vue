<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Licenças' })
const { dados, uso } = useDados()
const { avisar } = useAviso()
const lojas = computed(() => [...dados.value.lojas].sort((a, b) => a.licenca.diasRestantes - b.licenca.diasRestantes))
function renovar(l: Loja) {
  l.licenca.diasRestantes = Math.max(0, l.licenca.diasRestantes) + 30
  avisar(`Licença da ${l.nome} renovada por 30 dias`)
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Licenças</h1>
    <section class="mt-6">
      <h2 class="text-xl">Tipos de licença</h2>
      <div class="cartao mt-3 overflow-x-auto">
        <table class="w-full text-left whitespace-nowrap">
          <thead class="border-b border-linha text-sm text-nevoa">
            <tr><th class="px-3 py-3 sm:px-5 font-medium">Nome</th><th class="px-3 py-3 sm:px-5 text-right font-medium">Produtos</th><th class="px-3 py-3 sm:px-5 text-right font-medium">Usuários</th><th class="px-3 py-3 sm:px-5 text-right font-medium">Preço por mês</th></tr>
          </thead>
          <tbody class="divide-y divide-linha tabular-nums">
            <tr v-for="p in dados.planos" :key="p.id">
              <th class="px-3 py-3 sm:px-5 font-medium">{{ p.nome }}</th><td class="px-3 py-3 sm:px-5 text-right">{{ p.limiteProdutos }}</td><td class="px-3 py-3 sm:px-5 text-right">{{ p.limiteUsuarios }}</td><td class="px-3 py-3 sm:px-5 text-right">{{ formatarPreco(p.precoCentavos) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p class="mt-2 text-sm text-nevoa">Nomes, limites e preços de exemplo.</p>
    </section>
    <section class="mt-10">
      <h2 class="text-xl">Licenças das lojas</h2>
      <ul class="mt-3 space-y-4">
        <li v-for="l in lojas" :key="l.id" class="cartao grid items-center gap-4 p-5 sm:grid-cols-[1fr_12rem_auto]">
          <div>
            <h3 class="text-lg">{{ l.nome }}</h3>
            <SeloLicenca :licenca="l.licenca" class="mt-1" />
            <MedidorUso rotulo="Produtos publicados" :usado="uso(l).publicados" :limite="uso(l).limiteProdutos" class="mt-3 max-w-xs" />
          </div>
          <label class="text-sm font-medium">Tipo
            <select v-model="l.licenca.planoId" class="campo mt-1">
              <option v-for="p in dados.planos" :key="p.id" :value="p.id">{{ p.nome }}</option>
            </select>
          </label>
          <button class="botao-leve sm:self-end" :aria-label="`Renovar ${l.nome} por 30 dias`" @click="renovar(l)">Renovar 30 dias</button>
        </li>
      </ul>
    </section>
  </div>
</template>
