<script setup lang="ts">
/** O HTML vem dos nossos arquivos em app/textos. O que a plataforma preenche nele entra escapado, em preencherTexto. */
const { titulo, html } = defineProps<{ titulo: string, html: string }>()
const plataforma = usePlataforma()
const site = useRequestURL().host
const texto = computed(() => preencherTexto(html, plataforma.value, site))
useHead({ title: () => titulo })
</script>

<template>
  <article class="conteudo pt-8">
    <h1 class="text-3xl">{{ titulo }}</h1>
    <p class="mt-2 text-nevoa">Versão de {{ VERSAO_DOS_TERMOS.split('-').reverse().join('/') }}</p>
    <p class="cartao mt-6 max-w-3xl p-5"><strong>Proposta inicial.</strong> Este texto ainda passará por revisão jurídica. O que está entre colchetes será preenchido antes da publicação do site.</p>
    <div class="texto mt-6 max-w-3xl" v-html="texto" />
  </article>
</template>

<style scoped>
@reference "~/assets/css/main.css";

.texto :deep(h2) { @apply mt-12 text-2xl; }
.texto :deep(h3) { @apply mt-8 text-xl; }
.texto :deep(h4) { @apply mt-6 font-semibold; }
.texto :deep(p) { @apply mt-3; }
.texto :deep(ul) { @apply mt-3 list-disc space-y-2 pl-5; }
.texto :deep(a) { @apply text-anil underline underline-offset-4; }
.texto :deep(table) { @apply mt-4 block overflow-x-auto text-sm; }
.texto :deep(th), .texto :deep(td) { @apply min-w-36 border border-linha bg-white px-3 py-2 text-left align-top; }
</style>
