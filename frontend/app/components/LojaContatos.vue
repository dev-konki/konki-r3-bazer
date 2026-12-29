<script setup lang="ts">
const props = defineProps<{ loja: LojaPublica, produto?: string, escolha?: string, cupom?: string, /** No celular, prende o botão na borda de baixo. */ fixo?: boolean }>()
defineEmits<{ contato: [tipo: 'whatsapp' | 'contato'] }>()
const pagina = useRequestURL()
const rota = useRoute()
const whatsapp = computed(() => {
  const texto = props.produto
    ? `Olá! Vi "${props.produto}"${props.escolha ? ` (${props.escolha})` : ''} na Konki e quero saber mais.${props.cupom ? ` Tenho o cupom ${props.cupom}.` : ''} ${pagina.origin}${rota.path}`
    : `Olá! Encontrei a ${props.loja.nome} na Konki.`
  return `https://wa.me/${props.loja.whatsapp}?text=${encodeURIComponent(texto)}`
})
const mapa = computed(() => `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent([props.loja.endereco, props.loja.bairro, props.loja.cidade, props.loja.uf].filter(Boolean).join(', '))}`)
/** Só abre endereços http(s): o site é digitado pela loja. */
const site = computed(() => /^https?:\/\//i.test(props.loja.site) ? props.loja.site : '')
const estilo = 'flex min-h-11 items-center link'
</script>

<template>
  <div>
    <div v-if="loja.whatsapp" class="flex items-center gap-3" :class="fixo && 'max-md:fixed max-md:inset-x-0 max-md:bottom-0 max-md:z-30 max-md:border-t max-md:border-base-300 max-md:bg-base-100 max-md:p-3'">
      <div v-if="fixo" class="shrink-0 md:hidden"><slot /></div>
      <a :href="whatsapp" target="_blank" rel="noopener" class="btn btn-success min-w-0 max-sm:flex-1" @click="$emit('contato', 'whatsapp')"><Icone nome="whatsapp" /> Chamar no WhatsApp</a>
    </div>
    <ul class="mt-2 flex flex-wrap gap-x-5">
      <li v-if="loja.telefone"><a :href="`tel:${loja.telefone.replace(/[^\d+]/g, '')}`" :class="estilo" @click="$emit('contato', 'contato')">{{ loja.telefone }}</a></li>
      <li v-if="loja.instagram"><a :href="`https://instagram.com/${encodeURIComponent(loja.instagram)}`" target="_blank" rel="noopener" :class="estilo" @click="$emit('contato', 'contato')">Instagram</a></li>
      <li v-if="site"><a :href="site" target="_blank" rel="noopener nofollow" :class="estilo" @click="$emit('contato', 'contato')">Site</a></li>
      <li v-if="loja.endereco"><a :href="mapa" target="_blank" rel="noopener" :class="estilo" @click="$emit('contato', 'contato')">Ver no mapa</a></li>
    </ul>
  </div>
</template>
