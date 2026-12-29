<script setup lang="ts">
defineProps<{ categorias: CategoriaDoMenu[] }>()
const rota = useRoute()
const aberta = ref('')
/** A espera evita trocar de painel quando o mouse só passa por cima de outra categoria. */
let espera: ReturnType<typeof setTimeout> | undefined
function abrir(slug: string) {
  clearTimeout(espera)
  aberta.value = slug
}
function agendar(e: PointerEvent, slug: string) {
  if (e.pointerType !== 'mouse') return
  clearTimeout(espera)
  espera = setTimeout(abrir, 120, slug)
}
function aoSairDoFoco(e: FocusEvent) {
  if (!(e.currentTarget as HTMLElement).contains(e.relatedTarget as Node | null)) abrir('')
}
const fecharNoEsc = (e: KeyboardEvent) => { if (e.key === 'Escape') abrir('') }
onMounted(() => addEventListener('keydown', fecharNoEsc))
onBeforeUnmount(() => {
  clearTimeout(espera)
  removeEventListener('keydown', fecharNoEsc)
})

const naCategoria = (slug: string) => rota.path === '/buscar' && rota.query.categoria === slug
const naPagina = (para: string) => rota.path === para || rota.path.startsWith(`${para}/`)
const emPromocoes = computed(() => rota.path === '/buscar' && rota.query.promocao === '1' && !rota.query.categoria)
const item = 'flex min-h-10 items-center rounded-full px-2 text-sm font-medium whitespace-nowrap hover:bg-base-200 xl:px-4'
const fundo = (atual: boolean) => atual && 'bg-base-200'
</script>

<template>
  <!-- O painel ocupa a largura do cabeçalho, que é quem tem a posição. Se as categorias não couberem, a lista rola de lado. -->
  <nav aria-label="Principal" @click="abrir('')" @focusout="aoSairDoFoco">
    <ul class="-my-1 flex items-center overflow-x-auto py-1 [scrollbar-width:none]">
      <li><NuxtLink to="/campanhas" :class="[item, fundo(naPagina('/campanhas'))]" :aria-current="naPagina('/campanhas') ? 'page' : undefined" @focus="abrir('')">Campanhas</NuxtLink></li>
      <li v-for="c in categorias" :key="c.slug" @pointerenter="agendar($event, c.slug)" @pointerleave="agendar($event, '')">
        <NuxtLink :to="{ path: '/buscar', query: { categoria: c.slug } }" :class="[item, fundo(aberta === c.slug || naCategoria(c.slug))]" :aria-current="naCategoria(c.slug) ? 'page' : undefined" @focus="abrir(c.slug)">{{ c.nome }}</NuxtLink>
        <div v-show="aberta === c.slug" class="absolute inset-x-0 top-full max-h-[calc(100dvh-7rem)] overflow-y-auto border-y border-base-300 bg-base-100 shadow-lg">
          <div class="conteudo flex gap-8 py-8 lg:gap-12">
            <ul class="w-44 shrink-0 font-semibold">
              <li><NuxtLink :to="{ path: '/buscar', query: { categoria: c.slug } }" class="flex min-h-9 items-center underline-offset-4 hover:underline">Ver tudo em {{ c.nome }}</NuxtLink></li>
              <li><NuxtLink :to="{ path: '/buscar', query: { categoria: c.slug, promocao: '1' } }" class="flex min-h-9 items-center text-error underline-offset-4 hover:underline">Promoções</NuxtLink></li>
            </ul>
            <ul class="min-w-0 flex-1 columns-2 gap-8 lg:columns-3">
              <li v-for="s in c.subs" :key="s.sub" class="break-inside-avoid"><NuxtLink :to="{ path: '/buscar', query: { categoria: c.slug, sub: s.sub } }" class="flex min-h-9 items-center underline-offset-4 hover:underline">{{ s.nome }}</NuxtLink></li>
            </ul>
            <!-- As fotos repetem os links ao lado: ficam fora do teclado e do leitor de tela. -->
            <div class="flex shrink-0 gap-3 max-lg:hidden" aria-hidden="true">
              <NuxtLink v-for="s in c.subs.filter(s => s.foto).slice(0, 2)" :key="s.sub" :to="{ path: '/buscar', query: { categoria: c.slug, sub: s.sub } }" tabindex="-1" class="group w-40">
                <img :src="urlImagem(s.foto, 400)" alt="" loading="lazy" class="aspect-3/4 w-full rounded-box bg-base-200 object-cover">
                <span class="mt-2 block text-sm font-medium group-hover:underline">{{ s.nome }}</span>
              </NuxtLink>
            </div>
          </div>
        </div>
      </li>
      <li><NuxtLink to="/lojas" :class="[item, fundo(naPagina('/lojas'))]" :aria-current="naPagina('/lojas') ? 'page' : undefined" @focus="abrir('')">Lojas</NuxtLink></li>
      <li><NuxtLink to="/buscar?promocao=1" class="text-error" :class="[item, fundo(emPromocoes)]" :aria-current="emPromocoes ? 'page' : undefined" @focus="abrir('')">Promoções<span class="ml-1.5 size-2 rounded-full bg-error" aria-hidden="true" /></NuxtLink></li>
    </ul>
  </nav>
</template>
