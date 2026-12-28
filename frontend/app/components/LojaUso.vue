<script setup lang="ts">
const props = defineProps<{ loja: UsoDaLoja }>()
/** Com a licença encerrada, não há limite para comparar. */
const noAr = computed(() => props.loja.atual?.situacao === 'vigente' || props.loja.atual?.situacao === 'tolerancia')
</script>

<template>
  <div>
    <p v-if="alertaDaLoja(loja)" class="mb-5 rounded-md bg-etiqueta px-4 py-3">{{ alertaDaLoja(loja) }}</p>
    <div v-if="loja.atual && noAr" class="grid gap-5 sm:grid-cols-2">
      <MedidorUso rotulo="Produtos publicados" :usado="loja.publicados" :limite="loja.atual.limiteProdutos" />
      <MedidorUso rotulo="Usuários da equipe" :usado="loja.usuarios" :limite="loja.atual.limiteUsuarios" />
      <MedidorUso v-if="loja.atual.limitePromocoes" rotulo="Promoções, sem contar as encerradas" :usado="loja.promocoes" :limite="loja.atual.limitePromocoes" />
      <MedidorUso v-if="loja.atual.limiteCupons" rotulo="Cupons, sem contar os encerrados" :usado="loja.cupons" :limite="loja.atual.limiteCupons" />
      <MedidorUso v-if="loja.atual.limiteCampanhas" rotulo="Campanhas próprias, sem contar as encerradas" :usado="loja.campanhas" :limite="loja.atual.limiteCampanhas" />
      <MedidorUso v-if="loja.atual.limiteColecoes" rotulo="Coleções, contando as escondidas" :usado="loja.colecoes" :limite="loja.atual.limiteColecoes" />
      <MedidorUso v-if="loja.atual.limiteBanners" rotulo="Banners, contando os escondidos" :usado="loja.banners" :limite="loja.atual.limiteBanners" />
    </div>
  </div>
</template>
