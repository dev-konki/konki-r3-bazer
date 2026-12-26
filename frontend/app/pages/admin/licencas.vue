<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Licenças' })
const { dados, uso } = useDados()
const { mudarPlano, renovar } = useAcoes()
const lojas = computed(() => [...dados.value.lojas].sort((a, b) => a.licenca.diasRestantes - b.licenca.diasRestantes))
const historico = computed(() => dados.value.auditoria.filter(r => /licença|plano|limite|funcionalidade|validade|tolerância/i.test(r.acao)))
</script>

<template>
  <div>
    <h1 class="text-3xl">Licenças</h1>
    <p class="mt-1 text-nevoa">As que vencem antes aparecem primeiro. Validade, limites e exceções ficam na página de cada loja.</p>
    <section class="mt-6">
      <ul class="mt-3 space-y-4">
        <li v-for="l in lojas" :key="l.id" class="cartao grid items-center gap-4 p-5 sm:grid-cols-[1fr_12rem_auto]">
          <div>
            <h2 class="text-lg"><NuxtLink :to="`/admin/lojas?busca=${encodeURIComponent(l.nome)}`" class="underline underline-offset-4">{{ l.nome }}</NuxtLink></h2>
            <SeloLicenca :licenca="l.licenca" class="mt-1" />
            <MedidorUso rotulo="Produtos publicados" :usado="uso(l).publicados" :limite="uso(l).limiteProdutos" class="mt-3 max-w-xs" />
          </div>
          <label class="text-sm font-medium">Plano
            <select :value="l.licenca.planoId" class="campo mt-1" @change="mudarPlano(l, ($event.target as HTMLSelectElement).value)">
              <option v-for="p in dados.planos.filter(p => p.ativo || p.id === l.licenca.planoId)" :key="p.id" :value="p.id">{{ p.nome }}</option>
            </select>
          </label>
          <button class="botao-leve sm:self-end" :aria-label="`Renovar ${l.nome} por 30 dias`" @click="renovar(l)">Renovar 30 dias</button>
        </li>
      </ul>
    </section>
    <section class="mt-10"><h2 class="text-xl">Histórico de alterações</h2><ListaAuditoria :registros="historico" class="mt-3" /></section>
  </div>
</template>
