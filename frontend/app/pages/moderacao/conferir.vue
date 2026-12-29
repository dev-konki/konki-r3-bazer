<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Conferir produtos' })
const { avisar } = useAviso()
const api = useApi()
const { data, error, refresh } = await useFetch<PaginaConferencia>('/api/moderacao/produtos')
const ocupado = ref(false)
async function certo(produtos: ProdutoParaConferir[]) {
  ocupado.value = true
  const r = await api<{ conferidos: number }>('/moderacao/produtos/conferidos', { method: 'POST', body: { produtos: produtos.map(({ id, versao }) => ({ id, versao })) } })
  if (r) {
    const resto = produtos.length - r.conferidos
    avisar(`${contar(r.conferidos, 'produto conferido', 'produtos conferidos')}${resto ? `. ${contar(resto, 'mudou', 'mudaram')} enquanto você olhava` : ''}`)
  }
  await Promise.all([refresh(), atualizarContagens()])
  ocupado.value = false
  if (produtos.length > 1) window.scrollTo({ top: 0 })
}

const suspeito = ref<ProdutoParaConferir>()
const aberta = computed({ get: () => !!suspeito.value, set: (v) => { if (!v) suspeito.value = undefined } })
const form = reactive({ motivo: '', texto: '' })
function suspeitar(p: ProdutoParaConferir) {
  Object.assign(form, { motivo: '', texto: '' })
  suspeito.value = p
}
async function abrir() {
  ocupado.value = true
  const r = await api<{ id: string }>('/moderacao/casos', { method: 'POST', body: { produtoId: suspeito.value!.id, ...form } })
  ocupado.value = false
  if (r) await navigateTo(`/moderacao/casos/${r.id}`)
}
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Conferir produtos</h1>
    <p class="mt-2 text-base-content/70">Produtos na vitrine que ninguém conferiu, ou que mudaram de nome, texto ou foto desde então. Eles já aparecem para os clientes.</p>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar os produtos. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <template v-else-if="data?.produtos.length">
      <p class="mt-6 text-sm text-base-content/70" aria-live="polite">{{ contar(data.total, 'produto espera', 'produtos esperam') }}<template v-if="data.total > data.produtos.length">. Aqui estão os {{ data.produtos.length }} primeiros</template></p>
      <ul class="mt-2 grid gap-4 sm:grid-cols-2">
        <li v-for="p in data.produtos" :key="p.id" class="cartao flex flex-col p-4 sm:p-5">
          <ul class="flex flex-wrap gap-2">
            <li v-for="(f, i) in p.fotos" :key="f"><a :href="urlImagem(f, 1600)" target="_blank" rel="noopener"><img :src="urlImagem(f, 400)" :alt="`Foto ${i + 1} de ${p.nome}, ampliar`" loading="lazy" class="aspect-4/5 rounded bg-base-300 object-cover" :class="i ? 'w-14' : 'w-32'"></a></li>
          </ul>
          <h2 class="mt-3 text-lg break-words">{{ p.nome }}</h2>
          <p class="text-sm break-words text-base-content/70">{{ [p.loja, p.subcategoria, p.marca, p.precoCentavos === null ? 'Sem preço' : formatarPreco(p.precoCentavos)].filter(Boolean).join(' · ') }}</p>
          <p v-if="p.descricao" class="mt-2 line-clamp-6 text-sm break-words whitespace-pre-line">{{ p.descricao }}</p>
          <a :href="`/lojas/${p.lojaSlug}/${p.slug}`" target="_blank" rel="noopener" class="flex min-h-11 w-fit items-center text-sm link link-primary">Ver no site</a>
          <div class="mt-auto flex flex-wrap gap-3 pt-2">
            <button class="btn btn-primary" :disabled="ocupado" :aria-label="`${p.nome} está certo`" @click="certo([p])">Está certo</button>
            <button class="btn" :disabled="ocupado" :aria-label="`Abrir um caso sobre ${p.nome}`" @click="suspeitar(p)">Abrir um caso</button>
          </div>
        </li>
      </ul>
      <button v-if="data.produtos.length > 1" class="btn mt-6" :disabled="ocupado" @click="certo(data.produtos)">Os {{ data.produtos.length }} desta página estão certos</button>
    </template>
    <p v-else class="cartao mt-6 p-5 sm:p-8 text-base-content/70">Nada para conferir agora.</p>

    <Janela v-model="aberta" :titulo="`Abrir um caso sobre ${suspeito?.nome}`">
      <form class="mt-3 space-y-4" @submit.prevent="abrir">
        <p>O caso fica com você, e o produto continua na vitrine até a decisão.</p>
        <label class="block font-medium">Motivo
          <select v-model="form.motivo" required class="select w-full mt-1"><option value="" disabled>Escolha</option><option v-for="(rotulo, m) in motivosModeracao" :key="m" :value="m">{{ rotulo }}</option></select>
        </label>
        <label class="block font-medium">O que você viu {{ form.motivo === 'outro' ? '' : '(opcional)' }}
          <textarea v-model="form.texto" maxlength="1000" rows="3" :required="form.motivo === 'outro'" class="textarea w-full mt-1" />
        </label>
        <p class="text-sm text-base-content/70">Só a equipe de moderação lê.</p>
        <div class="flex gap-3"><button class="btn btn-primary" :disabled="ocupado">Abrir o caso</button><button type="button" class="btn" @click="aberta = false">Cancelar</button></div>
      </form>
    </Janela>
  </div>
</template>
