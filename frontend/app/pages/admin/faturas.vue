<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Faturas' })
const { avisar } = useAviso()
const api = useApi()
const lojaDaRota = String(useRoute().query.loja ?? '')
/** De uma loja só, interessa também o que ela já pagou. */
const filtro = reactive({ situacao: lojaDaRota ? '' : 'abertas', loja: lojaDaRota, pagina: 1 })
watch(() => [filtro.situacao, filtro.loja], () => { filtro.pagina = 1 }, { flush: 'sync' })
const [{ data, error, refresh }, { data: lojas }, { data: planos }, { data: pendencias, refresh: verPendencias }] = await Promise.all([
  useFetch<PaginaFaturas>('/api/admin/faturas', { query: filtro }),
  useFetch<LojaGerida[]>('/api/admin/lojas'),
  useFetch<PlanoGerido[]>('/api/admin/planos'),
  useFetch<PendenciaDePagamento[]>('/api/admin/pagamentos/pendencias'),
])
const paginas = computed(() => Math.max(1, Math.ceil((data.value?.total ?? 0) / (data.value?.porPagina ?? 1))))
const numeros = computed(() => {
  const r = data.value!.resumo
  return ([['A vencer', r.aVencer], ['Atrasadas', r.atrasadas], ['Recebidas neste mês', r.recebidas]] as const)
    .map(([nome, s]) => ({ nome, valor: formatarPreco(s.centavos), detalhe: contar(s.quantas, 'fatura', 'faturas') }))
})

const ocupado = ref(false)
async function enviar(rota: string, method: 'POST' | 'PATCH' | 'DELETE', aviso: string, body?: object) {
  ocupado.value = true
  const certo = await api(rota, { method, body }) !== undefined
  await Promise.all([refresh(), verPendencias()])
  ocupado.value = false
  if (certo) avisar(aviso)
  return certo
}

/** Uma janela por vez, sempre sobre uma fatura. */
const janela = ref<'pagar' | 'vencimento' | 'cancelar' | 'desfazer'>()
const atual = ref<FaturaGerida>()
const aberta = (qual: typeof janela.value) => computed({ get: () => janela.value === qual, set: (v) => { if (!v) janela.value = undefined } })
const [pagando, mudando, cancelando, desfazendo] = [aberta('pagar'), aberta('vencimento'), aberta('cancelar'), aberta('desfazer')]
const pagamento = ref({ data: '', forma: '' as FormaDePagamento | '', observacao: '' })
const vencimento = ref('')
function abrir(qual: NonNullable<typeof janela.value>, f: FaturaGerida) {
  atual.value = f
  pagamento.value = { data: hojeNoBrasil(), forma: '', observacao: '' }
  vencimento.value = f.vencimento
  janela.value = qual
}
async function concluir(rota: string, method: 'POST' | 'PATCH' | 'DELETE', aviso: string, body?: object) {
  if (await enviar(rota, method, aviso, body)) janela.value = undefined
}
const rotaDaAtual = computed(() => `/admin/faturas/${atual.value?.id}`)

const emitindo = ref(false)
const nova = ref({ lojaId: '', planoId: '', vencimento: '' })
const pagos = computed(() => planos.value?.filter(p => p.precoCentavos) ?? [])
function abrirEmissao() {
  nova.value = { lojaId: filtro.loja, planoId: '', vencimento: maisDias(hojeNoBrasil(), 7) }
  emitindo.value = true
}
async function emitir() {
  if (await enviar('/admin/faturas', 'POST', 'Fatura emitida. O dono será avisado.', nova.value)) emitindo.value = false
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4"><h1 class="text-3xl">Faturas</h1><button v-if="data && planos && lojas" class="btn btn-primary" @click="abrirEmissao">Emitir fatura</button></div>
    <p class="mt-1 text-base-content/70">A da renovação sai sozinha antes do fim da licença. Com o pagamento, online ou registrado aqui, a licença é criada. O prazo e as instruções de pagamento estão em <NuxtLink to="/admin/configuracoes" class="link link-primary">Configurações</NuxtLink>.</p>
    <Numeros v-if="data" class="mt-6 grid-cols-1! sm:grid-cols-3!" :itens="numeros" />
    <section v-if="pendencias?.length" class="cartao mt-6 border-error p-5" aria-labelledby="pendencias">
      <h2 id="pendencias" class="text-xl">Pagamentos online para decidir</h2>
      <ul class="mt-2 divide-y divide-base-300">
        <li v-for="p in pendencias" :key="p.id" class="py-4">
          <h3 class="font-sans text-base font-medium break-words">{{ pendenciasDePagamento[p.motivo].titulo }}: {{ formatarPreco(p.centavos) }}<template v-if="p.lojaId">, <NuxtLink :to="`/admin/lojas/${p.lojaId}`" class="link">{{ p.loja }}</NuxtLink>, fatura nº {{ p.numero }}</template><template v-else>, de uma empresa excluída</template></h3>
          <p class="mt-1 text-sm">{{ pendenciasDePagamento[p.motivo].texto }}</p>
          <p class="mt-1 text-sm break-words text-base-content/70">No {{ nomeDoGateway(p.gateway) }}, é a cobrança {{ p.idExterno }}<template v-if="p.pagoEm">, paga em {{ formatarData(p.pagoEm) }}</template>. Devoluções são feitas lá.</p>
          <button class="btn mt-3" :disabled="ocupado" :aria-label="`Marcar como resolvido: ${pendenciasDePagamento[p.motivo].titulo}, ${p.loja ?? 'empresa excluída'}`" @click="enviar(`/admin/pagamentos/pendencias/${p.id}/resolucao`, 'POST', 'Pendência resolvida')">Já resolvi</button>
        </li>
      </ul>
    </section>
    <div class="mt-6 grid gap-3 sm:grid-cols-2">
      <select v-model="filtro.situacao" class="select w-full" aria-label="Situação">
        <option value="abertas">Abertas, com as atrasadas</option>
        <option value="atrasadas">Só as atrasadas</option>
        <option value="pagas">Pagas</option>
        <option value="canceladas">Canceladas</option>
        <option value="">Todas</option>
      </select>
      <select v-model="filtro.loja" class="select w-full" aria-label="Loja">
        <option value="">Todas as lojas</option>
        <option v-for="l in lojas" :key="l.id" :value="l.id">{{ l.nome }}</option>
      </select>
    </div>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-4">Não deu para carregar as faturas. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <p v-else-if="!data?.itens.length" class="cartao mt-4 p-8 text-base-content/70">Nenhuma fatura aqui.</p>
    <template v-else>
      <ul class="cartao mt-4 divide-y divide-base-300">
        <li v-for="f in data.itens" :key="f.id" class="p-5">
          <div class="flex flex-wrap items-start justify-between gap-x-6 gap-y-2">
            <div class="min-w-0">
              <h2 class="font-sans text-base font-medium break-words"><NuxtLink :to="`/admin/lojas/${f.lojaId}`" class="link">{{ f.loja }}</NuxtLink>, {{ formatarPreco(f.valorCentavos) }}</h2>
              <p class="text-sm text-base-content/70">Nº {{ f.numero }}, plano {{ f.plano }} por 1 {{ nomesPeriodos[f.periodoMeses] }}. Emitida em {{ formatarData(f.emitidaEm) }}, com vencimento em {{ formatarData(f.vencimento) }}.</p>
              <p v-if="f.licencaInicio && f.licencaFim" class="text-sm text-base-content/70">Licença de {{ formatarData(f.licencaInicio) }} a {{ formatarData(f.licencaFim) }}.</p>
              <p v-if="f.gateway" class="text-sm text-base-content/70">Paga online, pelo {{ nomeDoGateway(f.gateway) }}.</p>
              <p v-if="f.observacao" class="mt-1 text-sm break-words">{{ f.observacao }}</p>
            </div>
            <SeloFatura :fatura="f" />
          </div>
          <div v-if="f.situacao === 'aberta' || f.situacao === 'atrasada'" class="mt-3 flex flex-wrap gap-3">
            <button class="btn btn-primary" :disabled="ocupado" :aria-label="`Registrar o pagamento da fatura nº ${f.numero}`" @click="abrir('pagar', f)">Registrar pagamento</button>
            <button class="btn" :disabled="ocupado" :aria-label="`Mudar o vencimento da fatura nº ${f.numero}`" @click="abrir('vencimento', f)">Mudar vencimento</button>
            <button class="min-h-11 px-2 link link-error" :disabled="ocupado" :aria-label="`Cancelar a fatura nº ${f.numero}`" @click="abrir('cancelar', f)">Cancelar fatura</button>
          </div>
          <button v-else-if="f.podeDesfazer" class="btn mt-3" :disabled="ocupado" :aria-label="`Desfazer o pagamento da fatura nº ${f.numero}`" @click="abrir('desfazer', f)">Desfazer pagamento</button>
        </li>
      </ul>
      <nav v-if="paginas > 1" aria-label="Páginas" class="mt-4 flex flex-wrap items-center gap-4">
        <button class="btn" :disabled="filtro.pagina <= 1" @click="filtro.pagina--">Anterior</button>
        <span>Página {{ filtro.pagina }} de {{ paginas }}</span>
        <button class="btn" :disabled="filtro.pagina >= paginas" @click="filtro.pagina++">Próxima</button>
      </nav>
    </template>

    <Janela v-model="emitindo" titulo="Emitir fatura">
      <form class="mt-4 grid gap-4" @submit.prevent="emitir">
        <p class="text-sm text-base-content/70">Para a primeira licença, para quem está voltando ou para renovar em outro plano. O valor é o preço do plano hoje.</p>
        <label class="font-medium">Loja
          <select v-model="nova.lojaId" required class="select w-full mt-1"><option value="" disabled>Escolha</option><option v-for="l in lojas" :key="l.id" :value="l.id">{{ l.nome }}</option></select>
        </label>
        <label class="font-medium">Plano
          <select v-model="nova.planoId" required class="select w-full mt-1"><option value="" disabled>Escolha</option><option v-for="p in pagos" :key="p.id" :value="p.id">{{ p.nome }}, {{ precoPorPeriodo(p) }}{{ p.ativo ? '' : ' (desativado)' }}</option></select>
        </label>
        <label class="font-medium">Vencimento <input v-model="nova.vencimento" type="date" required :min="hojeNoBrasil()" :max="maisDias(hojeNoBrasil(), 90)" class="input w-full mt-1"></label>
        <button class="btn btn-primary justify-self-start" :disabled="ocupado">Emitir</button>
      </form>
    </Janela>
    <template v-if="atual">
      <Janela v-model="pagando" titulo="Registrar pagamento">
        <form class="mt-4 grid gap-4 sm:grid-cols-2" @submit.prevent="concluir(`${rotaDaAtual}/pagamento`, 'POST', 'Pagamento registrado e licença criada', pagamento)">
          <p class="sm:col-span-2">{{ atual.loja }}, fatura nº {{ atual.numero }}: <strong>{{ formatarPreco(atual.valorCentavos) }}</strong>.</p>
          <label class="font-medium">Pago em <input v-model="pagamento.data" type="date" required :max="hojeNoBrasil()" class="input w-full mt-1"></label>
          <label class="font-medium">Forma
            <select v-model="pagamento.forma" required class="select w-full mt-1"><option value="" disabled>Escolha</option><option v-for="(nome, forma) in formasDePagamento" :key="forma" :value="forma">{{ nome }}</option></select>
          </label>
          <label class="font-medium sm:col-span-2">Observação, se precisar <input v-model="pagamento.observacao" maxlength="300" class="input w-full mt-1" aria-describedby="ajuda-observacao"></label>
          <p id="ajuda-observacao" class="-mt-2 text-sm text-base-content/70 sm:col-span-2">Só a plataforma vê. Serve para o número da nota fiscal, por exemplo.</p>
          <p class="text-sm text-base-content/70 sm:col-span-2">Para o que foi pago por fora. O pagamento online se registra sozinho.</p>
          <Alerta class="text-sm sm:col-span-2">A licença do plano {{ atual.plano }} é criada agora, por 1 {{ nomesPeriodos[atual.periodoMeses] }}. Ela começa no dia seguinte ao fim da atual ou, se a loja estiver sem licença, hoje.</Alerta>
          <button class="btn btn-primary justify-self-start" :disabled="ocupado">Registrar pagamento</button>
        </form>
      </Janela>
      <Janela v-model="mudando" titulo="Mudar vencimento">
        <form class="mt-4 grid gap-4" @submit.prevent="concluir(rotaDaAtual, 'PATCH', 'Vencimento mudado', { vencimento })">
          <label class="font-medium">Vencimento <input v-model="vencimento" type="date" required :min="hojeNoBrasil()" :max="maisDias(hojeNoBrasil(), 90)" class="input w-full mt-1"></label>
          <p class="text-sm text-base-content/70">Não muda o fim da licença. Se a loja for pagar depois da tolerância, aumente também a tolerância na página dela.</p>
          <button class="btn btn-primary justify-self-start" :disabled="ocupado">Salvar</button>
        </form>
      </Janela>
      <Janela v-model="cancelando" :titulo="`Cancelar a fatura nº ${atual.numero}?`">
        <p class="mt-3">A loja deixa de ver a cobrança em aberto. A licença atual não muda, e a renovação não é cobrada de novo sozinha: se precisar, emita outra fatura.</p>
        <div class="mt-5 flex flex-wrap gap-3">
          <button class="btn btn-error" :disabled="ocupado" @click="concluir(`${rotaDaAtual}/cancelamento`, 'POST', 'Fatura cancelada')">Cancelar a fatura</button>
          <button class="btn" @click="janela = undefined">Voltar</button>
        </div>
      </Janela>
      <Janela v-model="desfazendo" titulo="Desfazer o pagamento?">
        <p class="mt-3">A fatura nº {{ atual.numero }} volta a ficar aberta, e a licença criada por ela é apagada. Se a licença já começou, {{ atual.loja }} sai da vitrine.</p>
        <div class="mt-5 flex flex-wrap gap-3">
          <button class="btn btn-error" :disabled="ocupado" @click="concluir(`/admin/licencas/${atual.licencaId}`, 'DELETE', 'Pagamento desfeito')">Desfazer o pagamento</button>
          <button class="btn" @click="janela = undefined">Voltar</button>
        </div>
      </Janela>
    </template>
  </div>
</template>
