<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Cupons' })
const loja = useLojaDoPainel()
const { dados, produtosDaLoja, acharCupom, problemaCupom, produto, valeNoProduto, descreverAlcance, limite, emUso, semVaga } = useDados()
const { pode } = useAcesso()
const { registrar } = useAcoes()
const { avisar } = useAviso()
const podeCriar = computed(() => pode('descontos.gerenciar'))

// Conferência no atendimento
const consulta = reactive({ codigo: '', valor: '', telefone: '' })
const conferido = computed(() => lerCodigo(consulta.codigo) ? acharCupom(loja, consulta.codigo) : undefined)
const valor = computed(() => lerPreco(consulta.valor))
const problema = computed(() => {
  if (!lerCodigo(consulta.codigo)) return ''
  if (!conferido.value) return 'Cupom não encontrado.'
  const motivo = problemaCupom(conferido.value)
  if (motivo) return motivo
  if (!valor.value) return 'Informe o valor da compra.'
  if (valor.value < (conferido.value.minimoCentavos ?? 0)) return `A compra mínima é ${formatarPreco(conferido.value.minimoCentavos!)}.`
  if (!conferido.value.limitePorPessoa) return ''
  const telefone = lerTelefone(consulta.telefone)
  if (!telefone) return 'Informe o telefone, com DDD. Este cupom tem limite por pessoa.'
  return (conferido.value.usosPorTelefone[telefone] ?? 0) >= conferido.value.limitePorPessoa ? 'Esta pessoa já usou o cupom o máximo de vezes.' : ''
})
function usar() {
  const c = conferido.value
  if (!c || problema.value) return
  c.usos++
  if (c.limitePorPessoa) {
    const telefone = lerTelefone(consulta.telefone)
    c.usosPorTelefone[telefone] = (c.usosPorTelefone[telefone] ?? 0) + 1
  }
  const daPlataforma = dados.value.cupons.find(x => x.id === c.id)
  if (daPlataforma) daPlataforma.usosPorLoja[loja.id] = (daPlataforma.usosPorLoja[loja.id] ?? 0) + 1
  registrar('Registrou o uso do cupom', c.codigo, { lojaId: loja.id, de: formatarPreco(valor.value!), para: formatarPreco(comDesconto(valor.value!, c.desconto)) })
  Object.assign(consulta, { codigo: '', valor: '', telefone: '' })
  avisar(`Uso do cupom ${c.codigo} registrado`)
}

// Cadastro
const editando = ref<Cupom>()
const aberta = ref(false)
function abrir(c?: Cupom) {
  editando.value = c
  aberta.value = true
}
const codigoEmUso = (codigo: string) =>
  [...loja.cupons, ...dados.value.cupons].some(c => c.id !== editando.value?.id && c.codigo === codigo)
function salvar(novo: Cupom) {
  const atual = editando.value
  if (semVaga(loja, 'cupons', novo, atual)) return avisar('Limite de cupons do plano atingido')
  if (atual) Object.assign(atual, novo)
  else loja.cupons.push({ ...novo, id: novoId('cp') })
  registrar(atual ? 'Editou o cupom' : 'Criou o cupom', novo.codigo, { lojaId: loja.id, para: descreverDesconto(novo.desconto) })
  aberta.value = false
  avisar('Cupom salvo')
}
function excluir(c: Cupom) {
  loja.cupons = loja.cupons.filter(x => x.id !== c.id)
  registrar('Excluiu o cupom', c.codigo, { lojaId: loja.id })
  avisar('Cupom excluído')
}
// Cupons da plataforma
const doSite = computed(() => dados.value.cupons.filter(c => ['Valendo', 'Agendado'].includes(situacaoCupom(c)) || c.lojas.includes(loja.id)))
function participar(c: CupomSite, sim: boolean) {
  c.lojas = sim ? [...c.lojas, loja.id] : c.lojas.filter(id => id !== loja.id)
  registrar(sim ? 'Entrou no cupom da plataforma' : 'Saiu do cupom da plataforma', c.codigo, { lojaId: loja.id })
  avisar(sim ? `A loja aceita o cupom ${c.codigo}` : `A loja não aceita mais o cupom ${c.codigo}`)
}

/** Estariam no cupom, mas o cadastro do produto não permite. */
const deFora = (c: Cupom) => produtosDaLoja(loja.id).filter(p => valeNoProduto(c, p) && !p.aceitaCupom).map(p => p.nome).join(', ')
const ondeVale = (c: Cupom) => c.alcance === 'categorias' ? descreverAlcance(c) : c.produtos.map(id => produto(id)?.nome).filter(Boolean).join(', ')
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Cupons</h1>
      <button v-if="podeCriar" class="botao" :disabled="emUso(loja, 'cupons') >= limite(loja, 'cupons')" @click="abrir()">Criar cupom</button>
    </div>

    <form class="cartao mt-6 p-5" @submit.prevent="usar">
      <h2 class="text-xl">Conferir cupom</h2>
      <p class="text-sm text-nevoa">Use quando alguém apresentar um código. Registrar o uso faz o limite valer.</p>
      <div class="mt-4 grid gap-4 sm:grid-cols-2">
        <label class="font-medium">Código <input v-model="consulta.codigo" required autocomplete="off" class="campo mt-1 uppercase"></label>
        <label class="font-medium">Valor da compra em reais <input v-model="consulta.valor" required inputmode="decimal" class="campo mt-1"></label>
        <label v-if="conferido?.limitePorPessoa" class="font-medium">Telefone da pessoa <input v-model="consulta.telefone" type="tel" required autocomplete="off" placeholder="(00) 90000-0000" class="campo mt-1"></label>
      </div>
      <div aria-live="polite" class="mt-4">
        <p v-if="problema" class="text-alerta">{{ problema }}</p>
        <template v-else-if="conferido">
          <p class="text-lg font-semibold">Cobrar {{ formatarPreco(comDesconto(valor!, conferido.desconto)) }} <span class="font-normal">({{ descreverDesconto(conferido.desconto) }})</span></p>
          <p v-if="conferido.alcance !== 'loja'">Vale só para: {{ ondeVale(conferido) }}. Informe o valor desses produtos.</p>
          <p v-if="deFora(conferido)">Não aceitam cupons: {{ deFora(conferido) }}.</p>
          <p v-if="!conferido.comPromocao">Não vale para produtos em promoção.</p>
        </template>
      </div>
      <button class="botao mt-4" :disabled="!conferido || !!problema">Registrar uso</button>
    </form>

    <h2 class="mt-10 text-2xl">Da sua loja</h2>
    <MedidorUso rotulo="Cupons no plano, sem contar os vencidos" :usado="emUso(loja, 'cupons')" :limite="limite(loja, 'cupons')" class="cartao mt-4 p-5" />
    <ul class="mt-4 space-y-4">
      <li v-for="c in loja.cupons" :key="c.id" class="cartao p-5">
        <div class="flex items-start justify-between gap-4">
          <div>
            <h3 class="text-xl">{{ c.codigo }}</h3>
            <p>{{ descreverDesconto(c.desconto) }}</p>
            <p class="mt-1 text-sm text-nevoa">{{ condicoesCupom(c, descreverAlcance(c)) }}</p>
            <p v-if="c.alcance === 'produtos'" class="text-sm text-nevoa">{{ ondeVale(c) }}</p>
            <p v-if="deFora(c)" class="text-sm text-nevoa">Não aceitam cupons e ficam de fora: {{ deFora(c) }}.</p>
          </div>
          <Interruptor v-if="podeCriar" v-model="c.ativa" :rotulo="`Cupom ${c.codigo} ativo`" />
        </div>
        <p class="mt-3">{{ situacaoCupom(c) }} · {{ c.limiteUsos ? `${c.usos} de ${contar(c.limiteUsos, 'uso', 'usos')}` : contar(c.usos, 'uso', 'usos') }} · {{ c.publico ? 'Aparece na página da loja' : 'Só para quem tem o código' }}</p>
        <div v-if="podeCriar" class="mt-4 flex flex-wrap gap-3">
          <button class="botao-leve" :aria-label="`Editar ${c.codigo}`" @click="abrir(c)">Editar</button>
          <button class="botao-leve text-alerta" :aria-label="`Excluir ${c.codigo}`" @click="excluir(c)">Excluir</button>
        </div>
      </li>
    </ul>
    <p v-if="!loja.cupons.length" class="cartao p-5 text-nevoa">Nenhum cupom próprio ainda.</p>

    <h2 class="mt-10 text-2xl">Da plataforma</h2>
    <p class="mt-1 text-nevoa">Valem nas lojas que aceitarem, e cada loja paga o desconto que der. Produtos que não aceitam cupons continuam de fora.</p>
    <ul class="mt-4 space-y-4">
      <li v-for="c in doSite" :key="c.id" class="cartao flex flex-wrap items-center justify-between gap-4 p-5">
        <div>
          <h3 class="text-xl">{{ c.codigo }}</h3>
          <p>{{ descreverDesconto(c.desconto) }}</p>
          <p class="mt-1 text-sm text-nevoa">{{ condicoesCupom(c, descreverAlcance(c)) }}</p>
          <p class="mt-2">{{ c.lojas.includes(loja.id) ? `Sua loja aceita. ${contar(c.usosPorLoja[loja.id] ?? 0, 'uso', 'usos')} aqui.` : 'Sua loja não aceita.' }}</p>
        </div>
        <template v-if="podeCriar">
          <button v-if="c.lojas.includes(loja.id)" class="botao-leve text-alerta" :aria-label="`Deixar de aceitar ${c.codigo}`" @click="participar(c, false)">Deixar de aceitar</button>
          <button v-else class="botao" :aria-label="`Aceitar ${c.codigo}`" @click="participar(c, true)">Aceitar na loja</button>
        </template>
      </li>
    </ul>
    <p v-if="!doSite.length" class="cartao p-5 text-nevoa">Nenhum cupom da plataforma no momento.</p>

    <Janela v-model="aberta" :titulo="editando ? 'Editar cupom' : 'Criar cupom'">
      <FormCupom :cupom="editando" :produtos="produtosDaLoja(loja.id)" :codigo-em-uso="codigoEmUso" @salvar="salvar" />
    </Janela>
  </div>
</template>
