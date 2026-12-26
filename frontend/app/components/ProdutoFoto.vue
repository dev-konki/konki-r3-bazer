<script setup lang="ts">
const props = defineProps<{ produto: Pick<Produto, 'peca' | 'cor' | 'nome' | 'fotos'>, foto?: Foto }>()
const atual = computed(() => props.foto ?? props.produto.fotos[0])
const cores: Record<string, string> = { Verde: '#7a9e7e', Branca: '#f4f1ea', Preta: '#39393f', Caramelo: '#8a5a44', Mostarda: '#e0a526', Azul: '#8fb3d9' }
const cor = computed(() => (atual.value?.opcao && cores[atual.value.opcao]) || props.produto.cor)
</script>

<template>
  <img v-if="atual?.url" :src="atual.url" :alt="produto.nome" class="aspect-4/5 object-cover">
  <div
    v-else
    class="relative aspect-4/5 overflow-hidden"
    :style="{ backgroundColor: `color-mix(in oklab, ${produto.cor} 16%, white)` }"
    role="img"
    :aria-label="`Imagem de exemplo: ${produto.nome}`"
  >
    <PecaDesenho :peca="produto.peca" :cor="cor" :cabide="atual?.vista === 'cabide'" class="absolute top-[7%] left-[12.5%] h-3/4 w-3/4" :class="atual?.vista === 'detalhe' && 'scale-200'" />
  </div>
</template>
