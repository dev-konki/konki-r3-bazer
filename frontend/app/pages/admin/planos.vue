<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Planos' })
const { avisar } = useAviso()
const api = useApi()
const caminho = '/admin/planos'
const { data: planos, error, refresh } = await useFetch<PlanoGerido[]>(`/api${caminho}`)

const ocupado = ref(false)
async function enviar(rota: string, method: 'POST' | 'PATCH', body: object) {
  ocupado.value = true
  const certo = await api(rota, { method, body }) !== undefined
  await refresh()
  ocupado.value = false
  return certo
}

const aberta = ref(false)
const vazio = { nome: '', limiteProdutos: 20, limiteUsuarios: 3, limitePromocoes: 0, limiteCupons: 0, limiteCampanhas: 0, limiteColecoes: 0, limiteBanners: 0, periodoMeses: 1 as PlanoGerido['periodoMeses'] }
const atual = ref<PlanoGerido>()
const form = ref({ ...vazio })
const preco = ref('')
function abrir(p?: PlanoGerido) {
  atual.value = p
  form.value = p ? { nome: p.nome, limiteProdutos: p.limiteProdutos, limiteUsuarios: p.limiteUsuarios, limitePromocoes: p.limitePromocoes, limiteCupons: p.limiteCupons, limiteCampanhas: p.limiteCampanhas, limiteColecoes: p.limiteColecoes, limiteBanners: p.limiteBanners, periodoMeses: p.periodoMeses } : { ...vazio }
  preco.value = p ? escreverPreco(p.precoCentavos) : ''
  aberta.value = true
}
async function salvar() {
  const precoCentavos = lerPreco(preco.value)
  if (precoCentavos === null || Number.isNaN(precoCentavos)) return avisar('Digite um preço como 99,90')
  const dados = { ...form.value, precoCentavos }
  if (!await (atual.value ? enviar(`${caminho}/${atual.value.id}`, 'PATCH', dados) : enviar(caminho, 'POST', dados))) return
  aberta.value = false
  avisar('Plano salvo')
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4"><h1 class="text-2xl sm:text-3xl">Planos</h1><button v-if="planos" class="btn btn-primary" @click="abrir()">Criar plano</button></div>
    <p class="mt-1 text-base-content/70">Um plano desativado não é oferecido a novas lojas, mas continua valendo para quem já o tem.</p>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar os planos. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <p v-else-if="planos && !planos.length" class="cartao mt-6 p-5 text-base-content/70">Nenhum plano ainda. Uma loja precisa de um para ter licença.</p>
    <ul class="mt-6 space-y-4">
      <li v-for="p in planos" :key="p.id" class="cartao p-4 sm:p-5">
        <div class="flex items-start justify-between gap-4">
          <div>
            <h2 class="text-xl">{{ p.nome }}<span v-if="!p.ativo" class="font-sans text-base font-normal text-base-content/70"> · desativado</span></h2>
            <p>{{ precoPorPeriodo(p) }} · {{ contar(p.lojas, 'loja', 'lojas') }}</p>
          </div>
          <Interruptor :model-value="p.ativo" :disabled="ocupado" :rotulo="`Oferecer o plano ${p.nome}`" @update:model-value="enviar(`${caminho}/${p.id}`, 'PATCH', { ativo: $event })" />
        </div>
        <dl class="mt-4 grid grid-cols-2 gap-x-6 gap-y-2 text-sm sm:grid-cols-4">
          <div><dt class="text-base-content/70">Produtos publicados</dt><dd class="font-medium tabular-nums">{{ formatarNumero(p.limiteProdutos) }}</dd></div>
          <div><dt class="text-base-content/70">Usuários, além do dono</dt><dd class="font-medium tabular-nums">{{ formatarNumero(p.limiteUsuarios) }}</dd></div>
          <div><dt class="text-base-content/70">Promoções ao mesmo tempo</dt><dd class="font-medium tabular-nums">{{ p.limitePromocoes ? formatarNumero(p.limitePromocoes) : 'Não inclui' }}</dd></div>
          <div><dt class="text-base-content/70">Cupons ao mesmo tempo</dt><dd class="font-medium tabular-nums">{{ p.limiteCupons ? formatarNumero(p.limiteCupons) : 'Não inclui' }}</dd></div>
          <div><dt class="text-base-content/70">Campanhas ao mesmo tempo</dt><dd class="font-medium tabular-nums">{{ p.limiteCampanhas ? formatarNumero(p.limiteCampanhas) : 'Não inclui' }}</dd></div>
          <div><dt class="text-base-content/70">Coleções</dt><dd class="font-medium tabular-nums">{{ p.limiteColecoes ? formatarNumero(p.limiteColecoes) : 'Não inclui' }}</dd></div>
          <div><dt class="text-base-content/70">Banners</dt><dd class="font-medium tabular-nums">{{ p.limiteBanners ? formatarNumero(p.limiteBanners) : 'Não inclui' }}</dd></div>
        </dl>
        <button class="btn mt-4" :disabled="ocupado" :aria-label="`Editar ${p.nome}`" @click="abrir(p)">Editar</button>
      </li>
    </ul>
    <Janela v-model="aberta" :titulo="atual ? `Editar ${atual.nome}` : 'Criar plano'">
      <form class="mt-4 grid grid-cols-2 gap-4" @submit.prevent="salvar">
        <label class="col-span-2 font-medium">Nome <input v-model="form.nome" required maxlength="40" class="input w-full mt-1"></label>
        <label class="font-medium">Preço em reais <input v-model="preco" required inputmode="decimal" class="input w-full mt-1"></label>
        <label class="font-medium">Cobrança a cada <select v-model="form.periodoMeses" class="select w-full mt-1"><option v-for="(nome, meses) in nomesPeriodos" :key="meses" :value="Number(meses)">{{ nome }}</option></select></label>
        <label class="flex flex-col justify-end font-medium">Produtos publicados <input v-model.number="form.limiteProdutos" type="number" min="1" max="1000000" required class="input w-full mt-1"></label>
        <label class="flex flex-col justify-end font-medium">Usuários, além do dono <input v-model.number="form.limiteUsuarios" type="number" min="0" max="10000" required class="input w-full mt-1"></label>
        <label class="flex flex-col justify-end font-medium">Promoções ao mesmo tempo <input v-model.number="form.limitePromocoes" type="number" min="0" max="1000" required class="input w-full mt-1" aria-describedby="ajuda-descontos"></label>
        <label class="flex flex-col justify-end font-medium">Cupons ao mesmo tempo <input v-model.number="form.limiteCupons" type="number" min="0" max="1000" required class="input w-full mt-1" aria-describedby="ajuda-descontos"></label>
        <label class="flex flex-col justify-end font-medium">Campanhas ao mesmo tempo <input v-model.number="form.limiteCampanhas" type="number" min="0" max="1000" required class="input w-full mt-1" aria-describedby="ajuda-descontos"></label>
        <label class="flex flex-col justify-end font-medium">Coleções <input v-model.number="form.limiteColecoes" type="number" min="0" max="1000" required class="input w-full mt-1" aria-describedby="ajuda-descontos"></label>
        <label class="flex flex-col justify-end font-medium">Banners <input v-model.number="form.limiteBanners" type="number" min="0" max="20" required class="input w-full mt-1" aria-describedby="ajuda-descontos"></label>
        <p id="ajuda-descontos" class="col-span-2 text-sm text-base-content/70">Nos cinco últimos limites, o que está agendado, pausado ou escondido conta, e o que encerrou, não. Com zero, o plano não inclui. Sem cupons, a loja também não aceita os da plataforma. Participar das campanhas do site é livre.</p>
        <Alerta v-if="atual?.lojas" class="col-span-2 text-sm">Os limites mudam na hora para {{ contar(atual.lojas, 'loja', 'lojas') }}. Diminuir não apaga nada, só impede novos. Com zero em um dos cinco últimos, os que existem param de valer. O preço novo só vale na renovação de cada uma.</Alerta>
        <button class="btn btn-primary justify-self-start" :disabled="ocupado">Salvar</button>
      </form>
    </Janela>
  </div>
</template>
