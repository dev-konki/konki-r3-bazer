<script setup lang="ts">
const props = defineProps<{ loja: LojaPublica, produto?: string, escolha?: string, cupom?: string }>()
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
const estilo = 'flex min-h-11 items-center underline underline-offset-4'
</script>

<template>
  <div>
    <a v-if="loja.whatsapp" :href="whatsapp" target="_blank" rel="noopener" class="botao w-full bg-zap hover:bg-zap-escuro sm:w-auto" @click="$emit('contato', 'whatsapp')">
      <svg viewBox="0 0 24 24" class="size-5" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" aria-hidden="true">
        <path d="M4 20l1.3-4A8 8 0 1 1 8.5 19z" />
      </svg>
      Chamar no WhatsApp
    </a>
    <ul class="mt-2 flex flex-wrap gap-x-5">
      <li v-if="loja.telefone"><a :href="`tel:${loja.telefone.replace(/[^\d+]/g, '')}`" :class="estilo" @click="$emit('contato', 'contato')">{{ loja.telefone }}</a></li>
      <li v-if="loja.instagram"><a :href="`https://instagram.com/${encodeURIComponent(loja.instagram)}`" target="_blank" rel="noopener" :class="estilo" @click="$emit('contato', 'contato')">Instagram</a></li>
      <li v-if="site"><a :href="site" target="_blank" rel="noopener nofollow" :class="estilo" @click="$emit('contato', 'contato')">Site</a></li>
      <li v-if="loja.endereco"><a :href="mapa" target="_blank" rel="noopener" :class="estilo" @click="$emit('contato', 'contato')">Ver no mapa</a></li>
    </ul>
  </div>
</template>
