<template>
  <div class="flex min-h-dvh flex-col">
    <header class="border-b border-linha bg-white">
      <div class="conteudo flex min-h-16 items-center justify-between gap-4">
        <NuxtLink to="/" class="font-titulo text-2xl font-bold tracking-tight">Konki</NuxtLink>
        <nav aria-label="Principal" class="flex items-center gap-1 sm:gap-3">
          <NuxtLink to="/buscar" class="flex min-h-11 items-center px-2 hover:underline">Produtos</NuxtLink>
          <NuxtLink to="/lojas" class="flex min-h-11 items-center px-2 hover:underline">Lojas</NuxtLink>
          <NuxtLink to="/entrar" class="flex min-h-11 items-center px-2 whitespace-nowrap hover:underline">Sou lojista</NuxtLink>
        </nav>
      </div>
    </header>
    <main class="flex-1"><slot /></main>
    <footer class="mt-16 border-t border-linha bg-white">
      <p class="conteudo py-8 text-sm text-nevoa">A Konki mostra os produtos. A compra é combinada direto com a loja.</p>
    </footer>
  </div>
</template>
