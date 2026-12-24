<script setup lang="ts">
const props = defineProps<{ loja: Loja, produto?: Produto }>()
const endereco = computed(() => {
  const texto = props.produto
    ? `Olá! Vi "${props.produto.nome}" na Konki e quero saber mais.`
    : `Olá! Encontrei a ${props.loja.nome} na Konki.`
  return `https://wa.me/${props.loja.whatsapp}?text=${encodeURIComponent(texto)}`
})
</script>

<template>
  <a :href="endereco" target="_blank" rel="noopener" class="botao bg-zap hover:bg-zap-escuro">
    <svg viewBox="0 0 24 24" class="size-5" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" aria-hidden="true">
      <path d="M4 20l1.3-4A8 8 0 1 1 8.5 19z" />
    </svg>
    Chamar no WhatsApp
  </a>
</template>
