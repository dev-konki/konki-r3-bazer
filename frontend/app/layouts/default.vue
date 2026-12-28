<script setup lang="ts">
const plataforma = usePlataforma()
const conta = useConta()
const { quantos } = useFavoritos()
const contatos = computed(() => {
  const { emailAtendimento: email = '', telefone = '' } = plataforma.value ?? {}
  return [{ texto: email, link: `mailto:${email}` }, { texto: telefone, link: linkTelefone(telefone) }].filter(c => c.texto)
})
const empresa = computed(() => {
  const p = plataforma.value
  return p ? [p.razaoSocial, p.cnpj && `CNPJ ${formatarCnpj(p.cnpj)}`, p.endereco].filter(Boolean).join(' · ') : ''
})
const estilo = 'flex min-h-11 items-center px-2 whitespace-nowrap hover:underline'
</script>

<template>
  <div class="flex min-h-dvh flex-col">
    <header class="border-b border-linha bg-white">
      <div class="conteudo flex min-h-16 flex-wrap items-center justify-between gap-x-4 py-1">
        <NuxtLink to="/" class="flex min-h-11 items-center font-titulo text-2xl font-bold tracking-tight">Konki</NuxtLink>
        <nav aria-label="Principal" class="-mx-2 flex flex-wrap items-center sm:gap-3">
          <NuxtLink to="/buscar" :class="estilo">Produtos</NuxtLink>
          <NuxtLink to="/lojas" :class="estilo">Lojas</NuxtLink>
          <NuxtLink to="/favoritos" :class="estilo">Favoritos{{ quantos ? ` (${quantos})` : '' }}</NuxtLink>
          <NuxtLink v-if="conta" to="/conta" :class="estilo">Minha conta</NuxtLink>
          <NuxtLink v-else to="/entrar" :class="estilo">Entrar</NuxtLink>
        </nav>
      </div>
    </header>
    <main class="flex-1"><slot /></main>
    <footer class="mt-16 border-t border-linha bg-white">
      <div class="conteudo flex flex-wrap items-center justify-between gap-x-8 gap-y-2 py-8 text-sm text-nevoa">
        <div class="min-w-0 space-y-1">
          <p>A Konki mostra os produtos. A compra é combinada direto com a loja.</p>
          <p v-if="contatos.length">Fale conosco: <template v-for="(c, i) in contatos" :key="c.link">{{ i ? ' ou ' : '' }}<a :href="c.link" class="inline-block py-2 break-all underline underline-offset-4">{{ c.texto }}</a></template></p>
          <p v-if="empresa">{{ empresa }}</p>
        </div>
        <nav aria-label="Rodapé" class="-mx-2 flex flex-wrap">
          <NuxtLink to="/painel" :class="estilo">Sou lojista</NuxtLink>
          <NuxtLink to="/termos" :class="estilo">Termos de uso</NuxtLink>
          <NuxtLink to="/privacidade" :class="estilo">Privacidade</NuxtLink>
        </nav>
      </div>
    </footer>
  </div>
</template>
