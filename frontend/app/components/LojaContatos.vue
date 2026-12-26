<script setup lang="ts">
const props = defineProps<{ loja: Loja, produto?: Produto, escolha?: string, cupom?: string }>()
const mapa = computed(() => `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(`${props.loja.endereco}, ${props.loja.cidade}, ${props.loja.uf}`)}`)
/** Só abre endereços http(s): o site é digitado pela loja. */
const site = computed(() => /^https?:\/\//i.test(props.loja.site) ? props.loja.site : '')
function contar() {
  props.loja.metricas.links++
  if (props.produto) props.produto.metricas.links++
}
const estilo = 'flex min-h-11 items-center underline underline-offset-4'
</script>

<template>
  <div>
    <BotaoWhatsapp v-if="loja.publico.whatsapp && loja.whatsapp" :loja="loja" :produto="produto" :escolha="escolha" :cupom="cupom" class="w-full sm:w-auto" />
    <ul class="mt-2 flex flex-wrap gap-x-5">
      <li v-if="loja.publico.telefone && loja.telefone"><a :href="`tel:${loja.telefone.replace(/\D/g, '')}`" :class="estilo" @click="contar">{{ loja.telefone }}</a></li>
      <li v-if="loja.publico.instagram && loja.instagram"><a :href="`https://instagram.com/${encodeURIComponent(loja.instagram)}`" target="_blank" rel="noopener" :class="estilo" @click="contar">Instagram</a></li>
      <li v-if="loja.publico.site && site"><a :href="site" target="_blank" rel="noopener" :class="estilo" @click="contar">Site</a></li>
      <li v-if="loja.publico.endereco && loja.endereco"><a :href="mapa" target="_blank" rel="noopener" :class="estilo" @click="contar">Ver no mapa</a></li>
    </ul>
  </div>
</template>
