<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Publicação' })
const loja = useLojaDoPainel()
const { registrar } = useAcoes()
const campos: [CampoPublico, string, string][] = [
  ['precos', 'Preços', 'Desligado, todos os produtos mostram "Consulte".'],
  ['whatsapp', 'WhatsApp', 'O botão principal de contato.'],
  ['telefone', 'Telefone', ''], ['instagram', 'Instagram', ''], ['site', 'Site', ''],
  ['endereco', 'Endereço', 'A cidade continua aparecendo.'],
]
const semContato = computed(() => !(['whatsapp', 'telefone', 'instagram', 'site'] as const).some(c => loja.publico[c] && loja[c]))
function mudar(c: CampoPublico, nome: string, valor: boolean) {
  registrar('Mudou o que é público', nome, { lojaId: loja.id, de: valor ? 'escondido' : 'visível', para: valor ? 'visível' : 'escondido' })
  loja.publico[c] = valor
}
</script>

<template>
  <div>
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-3xl">Publicação</h1>
      <NuxtLink :to="`/lojas/${loja.slug}`" class="botao-leve">Ver como consumidor</NuxtLink>
    </div>
    <p class="mt-1 text-nevoa">Escolha o que os consumidores veem na página da loja.</p>
    <ul class="cartao mt-6 divide-y divide-linha">
      <li v-for="[c, nome, ajuda] in campos" :key="c" class="flex min-h-16 items-center justify-between gap-4 px-5 py-3">
        <div><p class="font-medium">{{ nome }}</p><p v-if="ajuda" class="text-sm text-nevoa">{{ ajuda }}</p></div>
        <Interruptor :model-value="loja.publico[c]" :rotulo="`Mostrar ${nome}`" @update:model-value="mudar(c, nome, $event)" />
      </li>
    </ul>
    <p v-if="semContato" role="alert" class="mt-4 rounded-md bg-etiqueta px-4 py-3">Sem nenhum contato visível, o consumidor não consegue falar com a loja.</p>
  </div>
</template>
