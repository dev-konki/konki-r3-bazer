<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Plano' })
const loja = useLojaDoPainel()
const { dados, plano, limite, uso, emUso, temRecurso } = useDados()
const { notificar } = useAcoes()
const { avisar } = useAviso()
const atual = computed(() => plano(loja.licenca.planoId))
const planos = computed(() => dados.value.planos.filter(p => p.ativo || p.id === atual.value?.id))
const recursos = computed(() => dados.value.recursos.filter(r => ['ativo', 'experimental'].includes(r.estado) && (r.estado === 'ativo' || temRecurso(loja, r.id))))
const irmas = computed(() => dados.value.lojas.filter(l => l.empresaId === loja.empresaId).length)
const pedido = computed(() => dados.value.chamados.find(c => c.lojaId === loja.id && c.tipo === 'Mudança de plano' && c.situacao === 'aberto'))
function pedir(p: Plano) {
  const texto = `Quero mudar do plano ${atual.value?.nome} para o ${p.nome}.`
  dados.value.chamados.unshift({ id: novoId('c'), lojaId: loja.id, tipo: 'Mudança de plano', assunto: `Mudar para ${p.nome}`, situacao: 'aberto', mensagens: [{ de: loja.nome, texto, quando: 'agora' }] })
  notificar('admin', 'Pedido de mudança de plano', `${loja.nome}: ${texto}`)
  avisar('Pedido enviado. A resposta chega em Suporte.')
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Plano {{ atual?.nome }}</h1>
    <p class="mt-2"><SeloLicenca :licenca="loja.licenca" /></p>
    <section class="cartao mt-6 grid gap-5 p-5 sm:grid-cols-2">
      <h2 class="text-xl sm:col-span-2">Uso</h2>
      <MedidorUso rotulo="Produtos publicados" :usado="uso(loja).publicados" :limite="uso(loja).limiteProdutos" />
      <MedidorUso rotulo="Usuários da equipe" :usado="uso(loja).usuarios" :limite="uso(loja).limiteUsuarios" />
      <MedidorUso rotulo="Armazenamento em MB" :usado="uso(loja).armazenamento" :limite="uso(loja).limiteArmazenamento" />
      <MedidorUso rotulo="Coleções" :usado="loja.colecoes.length" :limite="limite(loja, 'colecoes')" />
      <MedidorUso v-for="q in (['campanhas', 'promocoes', 'cupons'] as const).filter(q => temRecurso(loja, q))" :key="q" :rotulo="nomesLimites[q]" :usado="emUso(loja, q)" :limite="limite(loja, q)" />
      <MedidorUso rotulo="Lojas da empresa" :usado="irmas" :limite="limite(loja, 'lojas')" />
    </section>
    <section class="cartao mt-6 p-5">
      <h2 class="text-xl">Funcionalidades</h2>
      <ul class="mt-2 divide-y divide-linha">
        <li v-for="r in recursos" :key="r.id" class="flex items-center justify-between gap-4 py-3">
          <div><p class="font-medium">{{ r.nome }}</p><p class="text-sm text-nevoa">{{ r.descricao }}</p></div>
          <span class="shrink-0" :class="!temRecurso(loja, r.id) && 'text-nevoa'">{{ temRecurso(loja, r.id) ? 'Incluída' : 'Não incluída' }}</span>
        </li>
      </ul>
    </section>
    <section class="mt-8">
      <h2 class="text-xl">Comparar planos</h2>
      <p v-if="pedido" class="mt-3 rounded-md bg-etiqueta px-4 py-3">{{ pedido.assunto }}: pedido em análise pela plataforma.</p>
      <ul class="mt-3 grid gap-4 md:grid-cols-3">
        <li v-for="p in planos" :key="p.id" class="cartao flex flex-col p-5" :class="p.id === atual?.id && 'border-tinta'">
          <h3 class="text-xl">{{ p.nome }}</h3>
          <p>{{ formatarPreco(p.precoCentavos) }} por {{ p.periodo }}</p>
          <ul class="mt-3 flex-1 space-y-1 text-sm">
            <li v-for="(nome, l) in nomesLimites" :key="l" class="flex justify-between gap-3"><span class="text-nevoa">{{ nome }}</span><span class="tabular-nums">{{ formatarNumero(p.limites[l]) }}</span></li>
          </ul>
          <p v-if="p.id === atual?.id" class="mt-4 flex min-h-11 items-center font-medium">Plano atual</p>
          <button v-else class="botao-leve mt-4" :disabled="!!pedido" @click="pedir(p)">Pedir mudança</button>
        </li>
      </ul>
    </section>
  </div>
</template>
