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
  ['endereco', 'Endereço', 'A cidade continua aparecendo.'],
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
    <h1 class="text-3xl">Publicação</h1>
    <p class="mt-1 text-nevoa">Escolha o que os clientes veem na página da loja.</p>
    <p v-if="error" role="alert" class="cartao mt-6 p-8">Não deu para carregar. <button class="min-h-11 text-anil underline underline-offset-4" @click="refresh()">Tentar de novo</button></p>
    <template v-else-if="data">
      <div class="cartao mt-6 flex items-center justify-between gap-4 p-5">
        <div><h2 class="text-lg">Loja visível</h2><p class="text-sm text-nevoa">Desligada, a página e os produtos saem do ar. Nada é apagado.</p></div>
        <Interruptor :model-value="data.exibicao.exibir" :disabled="ocupado" rotulo="Loja visível para os clientes" @update:model-value="gravar({ exibir: $event }, $event ? 'Loja visível' : 'Loja escondida. Nada foi apagado.')" />
      </div>
      <ul class="cartao mt-6 divide-y divide-linha">
        <li v-for="[c, nome, ajuda] in campos" :key="c" class="flex min-h-16 items-center justify-between gap-4 px-5 py-3">
          <div><p class="font-medium">{{ nome }}</p><p v-if="ajuda" class="text-sm text-nevoa">{{ ajuda }}</p></div>
          <Interruptor :model-value="mostra(c)" :disabled="ocupado" :rotulo="`Mostrar ${nome}`" @update:model-value="mudar(c, $event)" />
        </li>
      </ul>
      <p v-if="semContato" role="alert" class="mt-4 rounded-md bg-etiqueta px-4 py-3">Sem nenhum contato visível, o cliente não consegue falar com a loja.</p>
    </template>
  </div>
</template>
