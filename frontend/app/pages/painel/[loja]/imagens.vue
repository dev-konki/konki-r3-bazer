<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Imagens' })
const loja = useLojaDoPainel()
const { produtosDaLoja, uso, limite } = useDados()
const { avisar } = useAviso()
const produtos = computed(() => produtosDaLoja(loja.id).filter(p => p.fotos.length))
const kb = (p: Produto) => p.fotos.reduce((s, f) => s + f.tamanhoKb, 0)
function remover(p: Produto, id: string) {
  p.fotos = p.fotos.filter(f => f.id !== id)
  avisar('Imagem removida')
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Imagens</h1>
    <div class="cartao mt-6 p-5">
      <MedidorUso rotulo="Armazenamento em MB" :usado="uso(loja).armazenamento" :limite="uso(loja).limiteArmazenamento" />
      <p class="mt-3 text-sm text-nevoa">Até {{ limite(loja, 'imagens') }} imagens por produto. JPG, PNG ou WebP, com {{ tamanhoMaximoMb }} MB no máximo. As miniaturas serão geradas pelo sistema.</p>
    </div>
    <section v-for="p in produtos" :key="p.id" class="cartao mt-4 p-5">
      <div class="flex flex-wrap items-baseline justify-between gap-2">
        <h2 class="text-lg"><NuxtLink :to="`/painel/${loja.id}/produtos/${p.id}`" class="underline underline-offset-4">{{ p.nome }}</NuxtLink></h2>
        <span class="text-sm text-nevoa">{{ contar(p.fotos.length, 'imagem', 'imagens') }}, {{ formatarNumero(kb(p)) }} KB</span>
      </div>
      <ul class="mt-3 flex flex-wrap gap-4">
        <li v-for="(f, i) in p.fotos" :key="f.id" class="w-24 text-sm">
          <ProdutoFoto :produto="p" :foto="f" class="w-full rounded" />
          <p class="mt-1">{{ i === 0 ? 'Principal' : f.opcao ?? `Foto ${i + 1}` }}</p>
          <button class="min-h-11 text-alerta underline underline-offset-4" :aria-label="`Remover a foto ${i + 1} de ${p.nome}`" @click="remover(p, f.id)">Remover</button>
        </li>
      </ul>
    </section>
  </div>
</template>
