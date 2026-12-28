<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Auditoria' })
const rota = useRoute()
const digitado = ref('')
const vazio = { busca: '', loja: '', assunto: '', autor: '', alvo: '', de: '', ate: '', pagina: 1 }
const filtro = reactive({ ...vazio, loja: String(rota.query.loja ?? '') })
/** Nomes da pessoa e do item escolhidos na própria lista. */
const escolhido = reactive({ autor: '', alvo: '' })
let espera: ReturnType<typeof setTimeout> | undefined
watch(digitado, (v) => {
  clearTimeout(espera)
  espera = setTimeout(() => { filtro.busca = v.trim() }, 300)
})
onBeforeUnmount(() => clearTimeout(espera))
watch(() => [filtro.busca, filtro.loja, filtro.assunto, filtro.autor, filtro.alvo, filtro.de, filtro.ate], () => { filtro.pagina = 1 }, { flush: 'sync' })
const [{ data, error, refresh }, { data: lojas }] = await Promise.all([
  useFetch<PaginaAuditoria>('/api/admin/auditoria', { query: filtro }),
  useFetch<LojaGerida[]>('/api/admin/lojas'),
])
const paginas = computed(() => Math.max(1, Math.ceil((data.value?.total ?? 0) / (data.value?.porPagina ?? 1))))
const filtrando = computed(() => Object.entries(filtro).some(([k, v]) => k !== 'pagina' && !!v))
const itens = computed(() => data.value?.itens.map(r => ({ r, mudancas: mudancasNaAuditoria(r, data.value!.nomes) })) ?? [])
function so(qual: 'autor' | 'alvo', id: string, nome: string) {
  escolhido[qual] = nome
  filtro[qual] = id
  scrollTo({ top: 0 })
}
function limpar() {
  clearTimeout(espera)
  digitado.value = ''
  Object.assign(filtro, vazio)
}
const link = 'min-h-11 underline underline-offset-4 sm:min-h-0'
</script>

<template>
  <div>
    <h1 class="text-3xl">Auditoria</h1>
    <p class="mt-2 text-nevoa">Quem alterou o quê, com o valor anterior e o novo. Fica guardado por 2 anos.</p>
    <div class="mt-6 grid gap-3 sm:grid-cols-2">
      <input v-model="digitado" type="search" maxlength="100" class="campo sm:col-span-2" placeholder="Pessoa ou item, como o nome de um produto" aria-label="Buscar na auditoria">
      <select v-model="filtro.loja" class="campo" aria-label="Loja">
        <option value="">Todas as lojas</option>
        <option value="plataforma">Só da plataforma</option>
        <option v-for="l in lojas" :key="l.id" :value="l.id">{{ l.nome }}</option>
      </select>
      <select v-model="filtro.assunto" class="campo" aria-label="Assunto">
        <option value="">Todos os assuntos</option>
        <option v-for="(nome, a) in assuntosDaAuditoria" :key="a" :value="a">{{ nome }}</option>
      </select>
      <label class="text-sm font-medium">De <input v-model="filtro.de" type="date" :max="filtro.ate || undefined" class="campo mt-1"></label>
      <label class="text-sm font-medium">Até <input v-model="filtro.ate" type="date" :min="filtro.de || undefined" class="campo mt-1"></label>
    </div>
    <div v-if="filtro.autor || filtro.alvo" class="mt-3 flex flex-wrap gap-2">
      <button v-if="filtro.autor" class="botao-leve" :aria-label="`Tirar o filtro: feito por ${escolhido.autor}`" @click="filtro.autor = ''">Feito por {{ escolhido.autor }} <span aria-hidden="true">×</span></button>
      <button v-if="filtro.alvo" class="botao-leve" :aria-label="`Tirar o filtro: só ${escolhido.alvo}`" @click="filtro.alvo = ''">Só {{ escolhido.alvo }} <span aria-hidden="true">×</span></button>
    </div>

    <p v-if="error" role="alert" class="cartao mt-4 p-8">Não deu para carregar a auditoria. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-else-if="itens.length">
      <p class="mt-4 text-sm text-nevoa" aria-live="polite">{{ contar(data!.total, 'registro', 'registros') }}<template v-if="filtrando">. <button class="min-h-11 text-anil underline underline-offset-4" @click="limpar">Limpar filtros</button></template></p>
      <ul class="cartao mt-2 divide-y divide-linha">
        <li v-for="{ r, mudancas } in itens" :key="r.id" class="px-5 py-4">
          <p class="break-words">{{ acaoDaAuditoria(r.acao) }} <strong v-if="r.alvo" class="font-semibold">{{ r.alvo }}</strong></p>
          <component :is="mudancas.length > 4 ? 'details' : 'div'" v-if="mudancas.length" class="mt-1 text-sm">
            <summary v-if="mudancas.length > 4" class="flex min-h-11 cursor-pointer items-center text-anil underline underline-offset-4 sm:min-h-0">Ver {{ mudancas.length }} campos</summary>
            <dl class="space-y-0.5">
              <div v-for="m in mudancas" :key="m.campo" class="wrap-anywhere">
                <dt class="inline text-nevoa">{{ m.campo }}: </dt>
                <dd class="inline"><template v-if="m.de !== null && m.para !== null">de <s class="text-nevoa">{{ m.de }}</s> para {{ m.para }}</template><template v-else>{{ m.para ?? m.de }}</template></dd>
              </div>
            </dl>
          </component>
          <p class="mt-1 text-sm text-nevoa">{{ autorNaAuditoria(r) }}, {{ formatarMomento(r.quando) }}<template v-if="r.loja && r.loja !== r.alvo">, {{ r.loja }}</template></p>
          <div v-if="!filtro.autor && r.autor || !filtro.alvo && r.alvoId && r.alvo" class="flex flex-wrap gap-x-5 text-sm text-anil sm:mt-1">
            <button v-if="!filtro.alvo && r.alvoId && r.alvo" :class="link" :aria-label="`Ver só o que aconteceu com ${r.alvo}`" @click="so('alvo', r.alvoId, r.alvo)">Só este item</button>
            <button v-if="!filtro.autor && r.autor" :class="link" :aria-label="`Ver só o que ${r.autor.nome} fez`" @click="so('autor', r.autor.id, r.autor.nome)">Só esta pessoa</button>
          </div>
        </li>
      </ul>
      <nav v-if="paginas > 1" aria-label="Páginas" class="mt-4 flex flex-wrap items-center gap-4">
        <button class="botao-leve" :disabled="filtro.pagina <= 1" @click="filtro.pagina--">Anterior</button>
        <span>Página {{ filtro.pagina }} de {{ paginas }}</span>
        <button class="botao-leve" :disabled="filtro.pagina >= paginas" @click="filtro.pagina++">Próxima</button>
      </nav>
    </template>
    <p v-else class="cartao mt-4 p-8 text-nevoa">{{ filtrando ? 'Nenhum registro encontrado.' : 'Nenhum registro ainda.' }} <button v-if="filtrando" class="min-h-11 text-anil underline underline-offset-4" @click="limpar">Limpar filtros</button></p>
  </div>
</template>
