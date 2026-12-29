<script setup lang="ts">
/** Escolha do período, totais e gráfico. O que é de cada tela entra no fim. */
const props = defineProps<{ dados?: PeriodoContado, erro: boolean, carregando: boolean, vazio: string, todas?: boolean }>()
const dias = defineModel<number>('dias', { required: true })
defineEmits<{ tentar: [] }>()
const periodos = [{ dias: 7, nome: '7 dias' }, { dias: 30, nome: '30 dias' }, { dias: 91, nome: '3 meses' }]
const aLoja = props.todas ? 'às lojas' : 'à loja'
const nomes: [keyof NumerosContados, string][] = [
  ['visitasLoja', props.todas ? 'Visitas às páginas de loja' : 'Visitas à página da loja'], ['visitasProdutos', 'Visitas aos produtos'], ['whatsapp', 'Toques no WhatsApp'],
  ['contatos', 'Toques em outros contatos'], ['compartilhamentos', 'Compartilhamentos'], ['cupons', 'Usos de cupons'],
]
const numeros = computed(() => props.dados ? nomes.map(([n, nome]) => ({
  nome, valor: props.dados!.agora[n], detalhe: props.dados!.antes ? `antes: ${formatarNumero(props.dados!.antes[n])}` : undefined,
})) : [])
/** Em 3 meses, uma coluna por semana. */
const porSemana = computed(() => (props.dados?.porDia.length ?? 0) > 31)
const pontos = computed(() => {
  const { porDia, inicio } = props.dados!
  const passo = porSemana.value ? 7 : 1
  return Array.from({ length: porDia.length / passo }, (_, i) => ({
    nome: formatarData(maisDias(inicio, i * passo)).slice(0, 5),
    valor: porDia.slice(i * passo, (i + 1) * passo).reduce((a, b) => a + b, 0),
  }))
})
</script>

<template>
  <div>
    <div class="mt-5 flex flex-wrap gap-2" role="group" aria-label="Período">
      <button
        v-for="p in periodos" :key="p.dias" type="button" :aria-pressed="dias === p.dias"
        class="btn" :class="dias === p.dias && 'btn-neutral'" @click="dias = p.dias"
      >{{ p.nome }}</button>
    </div>
    <Alerta tipo="erro" v-if="erro" role="alert" class="mt-6">Não deu para carregar os números. <button class="min-h-11 link link-primary" @click="$emit('tentar')">Tentar de novo</button></Alerta>
    <div v-else-if="dados" :aria-busy="carregando" :class="carregando && 'opacity-60'">
      <Alerta v-if="!dados.desde" class="mt-6">{{ vazio }}</Alerta>
      <p v-else-if="dados.desde > dados.inicio" class="mt-6 text-sm text-base-content/70">As visitas são contadas desde {{ formatarData(dados.desde) }}.</p>
      <p v-else-if="dados.antes" class="mt-6 text-sm text-base-content/70">"Antes" é o período de mesmo tamanho logo anterior.</p>
      <Numeros class="mt-3 sm:grid-cols-3!" :itens="numeros" />
      <GraficoColunas :titulo="`Visitas por ${porSemana ? 'semana' : 'dia'}, ${aLoja} e aos produtos`" medida="Visitas" :pontos="pontos" class="mt-6" />
      <div class="mt-6 grid gap-6 md:grid-cols-2"><slot /></div>
    </div>
  </div>
</template>
