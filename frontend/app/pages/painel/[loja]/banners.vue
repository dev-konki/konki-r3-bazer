<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Banners' })
const { acesso, pode } = useAcesso()
const { avisar } = useAviso()
const api = useApi()
const loja = acesso.value!
const caminho = `/lojas/${loja.id}/banners`
const { data, error, refresh } = await useFetch<BannersDaLoja>(`/api${caminho}`, { immediate: pode('loja.editar') })

const aberta = ref(false)
const atual = ref<BannerGerido>()
function abrir(b?: BannerGerido) {
  atual.value = b
  aberta.value = true
}
async function salvo() {
  aberta.value = false
  avisar('Banner salvo')
  await refresh()
}
const ocupado = ref(false)
async function enviar(resto: string, method: 'PUT' | 'PATCH' | 'DELETE', aviso: string, body?: object) {
  ocupado.value = true
  if (await api(`${caminho}/${resto}`, { method, body }) !== undefined) avisar(aviso)
  await refresh()
  ocupado.value = false
}
const excluindo = ref<BannerGerido>()
const confirmar = computed({ get: () => !!excluindo.value, set: (v) => { if (!v) excluindo.value = undefined } })
async function excluir() {
  const { id } = excluindo.value!
  excluindo.value = undefined
  await enviar(id, 'DELETE', 'Banner excluído')
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-2xl sm:text-3xl">Banners</h1>
      <button v-if="data?.limite" class="btn btn-primary" :disabled="data.banners.length >= data.limite" @click="abrir()">Criar banner</button>
    </div>
    <p class="mt-1 text-base-content/70">Avisos no topo da página da loja, do mais novo ao mais antigo. Para marcar um produto como lançamento, edite o produto.</p>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar os banners. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <template v-else-if="data">
      <MedidorUso v-if="data.limite" rotulo="Banners no plano, contando os escondidos" :usado="data.banners.length" :limite="data.limite" class="cartao mt-6 p-4 sm:p-5" />
      <Alerta v-else class="mt-6">
        {{ data.limite === null ? 'A loja está sem licença.' : 'O plano da loja não inclui banners.' }}
        <template v-if="data.banners.length"> Os que existem ficam guardados, mas não aparecem.</template> Para ter banners, fale com a plataforma.
      </Alerta>
      <ul class="mt-4 space-y-4">
        <li v-for="b in data.banners" :key="b.id" class="cartao p-4 sm:p-5" :aria-label="b.titulo">
          <div class="mb-4 flex items-center justify-between gap-4">
            <p class="text-sm text-base-content/70">{{ b.ativo ? 'Aparece na loja' : 'Escondido' }}</p>
            <Interruptor :model-value="b.ativo" :disabled="ocupado" :rotulo="`Mostrar ${b.titulo} na loja`" @update:model-value="enviar(b.id, 'PATCH', $event ? 'Banner à mostra' : 'Banner escondido', { ativo: $event })" />
          </div>
          <BannerLoja :banner="b" class="max-w-xl" :class="!b.ativo && 'opacity-50'" />
          <CampoImagem :rotulo="b.imagem ? 'Trocar imagem' : 'Pôr imagem'" :disabled="ocupado" class="mt-4" @escolhidas="enviar(`${b.id}/imagem`, 'PUT', 'Imagem salva', $event[0])" />
          <p class="text-sm text-base-content/70">Use uma imagem deitada. As bordas podem ser cortadas.</p>
          <div class="mt-4 flex flex-wrap gap-3">
            <button class="btn" :disabled="ocupado" :aria-label="`Editar ${b.titulo}`" @click="abrir(b)">Editar texto</button>
            <button v-if="b.imagem" class="btn" :disabled="ocupado" :aria-label="`Remover a imagem de ${b.titulo}`" @click="enviar(`${b.id}/imagem`, 'DELETE', 'Imagem removida')">Remover imagem</button>
            <button class="btn text-error" :disabled="ocupado" :aria-label="`Excluir ${b.titulo}`" @click="excluindo = b">Excluir</button>
          </div>
        </li>
      </ul>
      <p v-if="data.limite && !data.banners.length" class="cartao mt-4 p-5 sm:p-8 text-base-content/70">Nenhum banner ainda.</p>
    </template>
    <Janela v-model="aberta" :titulo="atual ? 'Editar banner' : 'Criar banner'">
      <FormBanner :loja-id="loja.id" :banner="atual" @salvo="salvo" />
    </Janela>
    <Janela v-model="confirmar" titulo="Excluir banner">
      <p class="mt-3">O banner {{ excluindo?.titulo }} sai da página da loja, e a imagem dele é apagada.</p>
      <button class="btn btn-error mt-5" @click="excluir">Excluir</button>
    </Janela>
  </div>
</template>
