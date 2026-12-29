<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Publicação' })
const { acesso, pode } = useAcesso()
const { avisar } = useAviso()
const api = useApi()
const caminho = `/lojas/${acesso.value!.id}`
const { data, error, refresh } = await useFetch<RespostaDados>(`/api${caminho}/dados`, { immediate: pode('loja.editar') })
const campos: [CampoPublico, string, string][] = [
  ['precos', 'Preços', 'Desligado, todos os produtos mostram "Consulte".'],
  ['whatsapp', 'WhatsApp', 'O botão principal de contato.'],
  ['telefone', 'Telefone', ''], ['instagram', 'Instagram', ''], ['site', 'Site', ''],
  ['endereco', 'Endereço', 'Junto com o bairro.'],
]
const mostra = (c: CampoPublico) => !data.value?.exibicao.ocultos.includes(c)
const semContato = computed(() => !!data.value && !(['whatsapp', 'telefone', 'instagram', 'site'] as const).some(c => mostra(c) && data.value!.dados[c]))

const ocupado = ref(false)
async function gravar(mudanca: Partial<RespostaDados['exibicao']>, aviso?: string) {
  ocupado.value = true
  const certo = await api(`${caminho}/exibicao`, { method: 'PUT', body: { ...data.value!.exibicao, ...mudanca } }) !== undefined
  await refresh()
  ocupado.value = false
  if (certo && aviso) avisar(aviso)
}
const mudar = (c: CampoPublico, valor: boolean) => {
  const outros = data.value!.exibicao.ocultos.filter(o => o !== c)
  return gravar({ ocultos: valor ? outros : [...outros, c] })
}
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Publicação</h1>
    <p class="mt-1 text-base-content/70">Escolha o que os clientes veem na página da loja.</p>
    <Alerta tipo="erro" v-if="error" role="alert" class="mt-6">Não deu para carregar. <button class="min-h-11 link link-primary" @click="refresh()">Tentar de novo</button></Alerta>
    <template v-else-if="data">
      <div class="cartao mt-6 flex items-center justify-between gap-4 p-4 sm:p-5">
        <div><h2 class="text-lg">Loja visível</h2><p class="text-sm text-base-content/70">Desligada, a página e os produtos saem do ar. Nada é apagado.</p></div>
        <Interruptor :model-value="data.exibicao.exibir" :disabled="ocupado" rotulo="Loja visível para os clientes" @update:model-value="gravar({ exibir: $event }, $event ? 'Loja visível' : 'Loja escondida. Nada foi apagado.')" />
      </div>
      <ul class="cartao mt-6 divide-y divide-base-300">
        <li v-for="[c, nome, ajuda] in campos" :key="c" class="flex min-h-16 items-center justify-between gap-4 px-5 py-3">
          <div><p class="font-medium">{{ nome }}</p><p v-if="ajuda" class="text-sm text-base-content/70">{{ ajuda }}</p></div>
          <Interruptor :model-value="mostra(c)" :disabled="ocupado" :rotulo="`Mostrar ${nome}`" @update:model-value="mudar(c, $event)" />
        </li>
      </ul>
      <Alerta v-if="semContato" role="alert" class="mt-4">Sem nenhum contato visível, o cliente não consegue falar com a loja.</Alerta>
    </template>
  </div>
</template>
