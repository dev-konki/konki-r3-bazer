<script setup lang="ts">
defineProps<{ categorias: CategoriaDoMenu[] }>()
const janela = useTemplateRef('janela')
const fechar = () => janela.value?.close()
/** Na tela larga o botão some: aberto ali, o menu deixaria a página inerte. */
const fecharNaLarga = (e: MediaQueryListEvent) => { if (e.matches) fechar() }
let larga: MediaQueryList | undefined
onMounted(() => {
  larga = matchMedia('(min-width: 64rem)')
  larga.addEventListener('change', fecharNaLarga)
})
onBeforeUnmount(() => larga?.removeEventListener('change', fecharNaLarga))
const rota = useRoute()
watch(() => rota.fullPath, fechar)
/** O link da página atual não muda o endereço, mas também fecha o menu. */
const aoTocar = (e: MouseEvent) => { if ((e.target as Element).closest('a')) fechar() }
const linha = 'flex min-h-12 items-center gap-3 px-4'
</script>

<template>
  <div>
    <button type="button" class="btn btn-ghost btn-circle -ml-2" aria-label="Abrir o menu" aria-haspopup="dialog" @click="janela?.showModal()"><Icone nome="menu" class="size-6" /></button>
    <dialog ref="janela" aria-label="Menu" class="modal modal-start" @click.self="fechar">
      <div class="modal-box w-80 max-w-[85vw] p-0" @click="aoTocar">
        <div class="sticky top-0 z-10 flex min-h-16 items-center justify-between border-b border-base-300 bg-base-100 px-4">
          <p class="font-titulo text-2xl font-bold tracking-tight">Konki</p>
          <button type="button" class="btn btn-ghost btn-circle -mr-2" aria-label="Fechar o menu" @click="fechar"><Icone nome="fechar" /></button>
        </div>
        <nav aria-label="Menu" class="pb-6">
          <NuxtLink to="/buscar?promocao=1" class="font-bold text-error" :class="linha"><Icone nome="porcento" /> Promoções</NuxtLink>
          <NuxtLink to="/campanhas" class="font-medium" :class="linha"><Icone nome="campanha" /> Campanhas</NuxtLink>
          <div class="border-y border-base-300 py-2">
            <details v-for="c in categorias" :key="c.slug" name="categorias-do-menu" class="group">
              <summary class="list-none justify-between font-medium [&::-webkit-details-marker]:hidden" :class="linha">{{ c.nome }}<Icone nome="seta" class="transition-transform group-open:rotate-90 motion-reduce:transition-none" /></summary>
              <ul class="bg-base-200 py-1">
                <li><NuxtLink :to="{ path: '/buscar', query: { categoria: c.slug } }" class="font-medium" :class="linha">Ver tudo em {{ c.nome }}</NuxtLink></li>
                <li v-for="s in c.subs" :key="s.sub"><NuxtLink :to="{ path: '/buscar', query: { categoria: c.slug, sub: s.sub } }" :class="linha">{{ s.nome }}</NuxtLink></li>
                <li><NuxtLink :to="{ path: '/buscar', query: { categoria: c.slug, promocao: '1' } }" class="text-error" :class="linha">Promoções</NuxtLink></li>
              </ul>
            </details>
          </div>
          <NuxtLink to="/lojas" class="font-medium" :class="linha"><Icone nome="loja" /> Lojas</NuxtLink>
          <NuxtLink to="/painel" class="font-medium" :class="linha"><Icone nome="grafico" /> Sou lojista</NuxtLink>
        </nav>
      </div>
    </dialog>
  </div>
</template>
