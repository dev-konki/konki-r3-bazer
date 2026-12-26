<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Produtos' })
const loja = useLojaDoPainel()
const { dados, produtosDaLoja, subcategoria, uso, promocaoDe } = useDados()
const { publicar, excluirProduto, registrar } = useAcoes()
const { pode } = useAcesso()
const { avisar } = useAviso()

const busca = ref('')
const filtro = ref<'todos' | 'publicados' | 'rascunhos' | 'reprovados' | Disponibilidade>('todos')
const todos = computed(() => produtosDaLoja(loja.id))
const produtos = computed(() => todos.value.filter((p) => {
  if (!semAcento(`${p.nome} ${p.referencia} ${p.marca}`).includes(semAcento(busca.value.trim()))) return false
  if (filtro.value === 'todos') return true
  if (filtro.value === 'publicados') return p.publicado
  if (filtro.value === 'rascunhos') return !p.publicado
  if (filtro.value === 'reprovados') return p.moderacao !== 'aprovado'
  return p.disponibilidade === filtro.value
}))
const cheio = computed(() => uso(loja).publicados >= uso(loja).limiteProdutos)
const podePublicar = computed(() => pode('produtos.publicar'))

const marcados = ref<string[]>([])
const selecionados = computed(() => produtos.value.filter(p => marcados.value.includes(p.id)))
const tudo = computed({
  get: () => produtos.value.length > 0 && selecionados.value.length === produtos.value.length,
  set: (v) => { marcados.value = v ? produtos.value.map(p => p.id) : [] },
})
function publicarVarios(valor: boolean) {
  const mudaram = selecionados.value.filter(p => p.publicado !== valor).filter(p => publicar(p, valor)).length
  const faltaram = selecionados.value.filter(p => p.publicado !== valor).length
  avisar(`${contar(mudaram, 'produto alterado', 'produtos alterados')}${faltaram ? `. ${faltaram} não couberam no limite do plano` : ''}`)
  marcados.value = []
}
function mudarDisponibilidade(lista: Produto[], valor: Disponibilidade) {
  for (const p of lista) {
    registrar('Mudou a disponibilidade', p.nome, { lojaId: loja.id, de: nomesDisponibilidade[p.disponibilidade], para: nomesDisponibilidade[valor] })
    p.disponibilidade = valor
  }
  avisar('Disponibilidade alterada')
}
function mudarVarios(e: Event) {
  const campo = e.target as HTMLSelectElement
  mudarDisponibilidade(selecionados.value, campo.value as Disponibilidade)
  campo.value = ''
  marcados.value = []
}
function permitir(campo: 'aceitaPromocao' | 'aceitaCupom', nome: string, e: Event) {
  const lista = e.target as HTMLSelectElement
  const aceita = lista.value === 'sim'
  for (const p of selecionados.value.filter(p => p[campo] !== aceita)) {
    p[campo] = aceita
    registrar(`Mudou aceita ${nome}`, p.nome, { lojaId: loja.id, de: aceita ? 'não' : 'sim', para: aceita ? 'sim' : 'não' })
  }
  avisar(`Os produtos ${aceita ? '' : 'não '}aceitam ${nome}`)
  lista.value = ''
  marcados.value = []
}
function destacar(p: Produto) {
  p.destaque = !p.destaque
  avisar(p.destaque ? 'Produto em destaque na página da loja' : 'Produto fora dos destaques')
}
function mover(p: Produto, passo: number) {
  const lista = todos.value
  const outro = lista[lista.indexOf(p) + passo]
  if (outro) [p.ordem, outro.ordem] = [outro.ordem, p.ordem]
}
function duplicar(p: Produto) {
  const id = novoId('p')
  const copia: Produto = JSON.parse(JSON.stringify(p))
  Object.assign(copia, {
    id, nome: `${p.nome} (cópia)`, slug: `${p.slug}-${id}`, publicado: false, destaque: false, destaquePlataforma: false, moderacao: 'aprovado',
    criadoHaDias: 0, ordem: Math.max(...dados.value.produtos.map(x => x.ordem)) + 1, metricas: { visitas: 0, whatsapp: 0, links: 0, compartilhamentos: 0 },
  })
  dados.value.produtos.push(copia)
  registrar('Duplicou o produto', p.nome, { lojaId: loja.id })
  avisar('Cópia criada como rascunho')
}
const excluindo = ref<Produto[]>([])
const confirmar = computed({ get: () => excluindo.value.length > 0, set: (v) => { if (!v) excluindo.value = [] } })
function excluir() {
  excluindo.value.forEach(excluirProduto)
  avisar(contar(excluindo.value.length, 'produto excluído', 'produtos excluídos'))
  excluindo.value = []
  marcados.value = []
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Produtos</h1>
      <NuxtLink :to="`/painel/${loja.id}/produtos/novo`" class="botao">Cadastrar produto</NuxtLink>
    </div>
    <div class="cartao mt-6 p-5">
      <MedidorUso rotulo="Produtos publicados" :usado="uso(loja).publicados" :limite="uso(loja).limiteProdutos" />
      <p v-if="cheio" class="mt-3 text-sm">Você chegou ao limite do plano. Ainda dá para cadastrar rascunhos.</p>
    </div>
    <div class="mt-6 grid gap-3 sm:grid-cols-[1fr_14rem]">
      <input v-model="busca" type="search" class="campo" placeholder="Nome, marca ou referência" aria-label="Buscar produtos da loja">
      <select v-model="filtro" class="campo" aria-label="Mostrar">
        <option value="todos">Todos</option>
        <option value="publicados">Publicados</option>
        <option value="rascunhos">Rascunhos</option>
        <option value="reprovados">Em análise ou reprovados</option>
        <option v-for="(nome, d) in nomesDisponibilidade" :key="d" :value="d">{{ nome }}</option>
      </select>
    </div>

    <template v-if="produtos.length">
      <div class="mt-4 flex min-h-12 flex-wrap items-center gap-x-4 gap-y-2">
        <label class="flex min-h-11 items-center gap-3 pl-4"><input v-model="tudo" type="checkbox" class="size-4 accent-anil"> {{ selecionados.length ? contar(selecionados.length, 'selecionado', 'selecionados') : 'Selecionar todos' }}</label>
        <template v-if="selecionados.length">
          <button v-if="podePublicar" class="botao-leve" @click="publicarVarios(true)">Publicar</button>
          <button v-if="podePublicar" class="botao-leve" @click="publicarVarios(false)">Tirar da vitrine</button>
          <select class="campo w-auto!" aria-label="Mudar disponibilidade dos selecionados" @change="mudarVarios">
            <option value="">Disponibilidade</option>
            <option v-for="(nome, d) in nomesDisponibilidade" :key="d" :value="d">{{ nome }}</option>
          </select>
          <select class="campo w-auto!" aria-label="Mudar promoções dos selecionados" @change="permitir('aceitaPromocao', 'promoções', $event)">
            <option value="">Promoções</option>
            <option value="sim">Aceitar</option>
            <option value="nao">Não aceitar</option>
          </select>
          <select class="campo w-auto!" aria-label="Mudar cupons dos selecionados" @change="permitir('aceitaCupom', 'cupons', $event)">
            <option value="">Cupons</option>
            <option value="sim">Aceitar</option>
            <option value="nao">Não aceitar</option>
          </select>
          <button class="botao-leve text-alerta" @click="excluindo = [...selecionados]">Excluir</button>
        </template>
      </div>
      <ul class="cartao mt-2 divide-y divide-linha">
        <li v-for="p in produtos" :key="p.id" class="p-4">
          <div class="flex items-center gap-4">
            <input v-model="marcados" type="checkbox" :value="p.id" class="size-4 shrink-0 accent-anil" :aria-label="`Selecionar ${p.nome}`">
            <ProdutoFoto :produto="p" class="w-14 shrink-0 rounded" />
            <div class="min-w-0 flex-1">
              <NuxtLink :to="`/painel/${loja.id}/produtos/${p.id}`" class="font-medium underline underline-offset-4">{{ p.nome }}</NuxtLink>
              <p class="text-sm text-nevoa">{{ p.referencia }} · {{ subcategoria(p.subcategoriaId)?.nome }} · {{ p.precoCentavos === null ? 'Sem preço' : formatarPreco(p.precoCentavos) }}<template v-if="promocaoDe(p)"> · em promoção por {{ formatarPreco(comDesconto(p.precoCentavos!, promocaoDe(p)!.desconto)) }}</template></p>
              <p class="text-sm">
                {{ p.publicado ? 'Publicado' : 'Rascunho' }}<template v-if="p.disponibilidade !== 'disponivel'">, {{ nomesDisponibilidade[p.disponibilidade].toLowerCase() }}</template><template v-if="p.destaque">, em destaque</template><template v-if="!p.aceitaPromocao">, não aceita promoções</template><template v-if="!p.aceitaCupom">, não aceita cupons</template>
                <strong v-if="p.moderacao !== 'aprovado'" class="font-semibold text-alerta">{{ p.moderacao === 'pendente' ? ' · Em análise' : ' · Reprovado' }}</strong>
              </p>
            </div>
            <Interruptor :model-value="p.publicado" :disabled="!podePublicar" :rotulo="`Publicar ${p.nome}`" @update:model-value="publicar(p, $event)" />
          </div>
          <div class="mt-1 flex flex-wrap items-center gap-x-4 pl-8 text-sm text-anil *:min-h-11 *:underline *:underline-offset-4">
            <button @click="destacar(p)">{{ p.destaque ? 'Tirar destaque' : 'Destacar' }}</button>
            <button @click="duplicar(p)">Duplicar</button>
            <button :disabled="todos[0] === p" class="disabled:opacity-40" :aria-label="`Subir ${p.nome}`" @click="mover(p, -1)">Subir</button>
            <button :disabled="todos.at(-1) === p" class="disabled:opacity-40" :aria-label="`Descer ${p.nome}`" @click="mover(p, 1)">Descer</button>
            <button class="text-alerta" @click="excluindo = [p]">Excluir</button>
          </div>
        </li>
      </ul>
    </template>
    <p v-else class="cartao mt-4 p-8 text-nevoa">Nenhum produto encontrado.</p>

    <Janela v-model="confirmar" :titulo="excluindo.length === 1 ? `Excluir ${excluindo[0]?.nome}?` : `Excluir ${excluindo.length} produtos?`">
      <p class="mt-3">As fotos e as variações também são apagadas. Para só esconder, tire da vitrine.</p>
      <div class="mt-5 flex gap-3">
        <button class="botao bg-alerta hover:bg-alerta" @click="excluir">Excluir</button>
        <button class="botao-leve" @click="confirmar = false">Cancelar</button>
      </div>
    </Janela>
  </div>
</template>
