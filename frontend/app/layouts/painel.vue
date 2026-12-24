<script setup lang="ts">
const rota = useRoute()
const { dados, loja: acharLoja } = useDados()

const admin = computed(() => rota.path.startsWith('/admin'))
const loja = computed(() => acharLoja(String(rota.params.loja ?? '')))
const irmas = computed(() => dados.value.lojas.filter(l => l.empresaId === (loja.value?.empresaId ?? 'e1')))
const itens = computed(() => {
  if (admin.value) return [
    { nome: 'Empresas e lojas', para: '/admin' },
    { nome: 'Categorias', para: '/admin/categorias' },
    { nome: 'Licenças', para: '/admin/licencas' },
  ]
  const inicio = [{ nome: 'Minhas lojas', para: '/painel' }]
  if (!loja.value) return inicio
  const base = `/painel/${loja.value.id}`
  return [...inicio,
    { nome: 'Produtos', para: `${base}/produtos` },
    { nome: 'Equipe', para: `${base}/equipe` },
    { nome: 'Dados da loja', para: `${base}/dados` },
  ]
})
const atual = (para: string) => ['/painel', '/admin'].includes(para) ? rota.path === para : rota.path.startsWith(para)
function trocar(e: Event) {
  const secao = rota.path.split('/')[3] ?? 'produtos'
  return navigateTo(`/painel/${(e.target as HTMLSelectElement).value}/${secao}`)
}
</script>

<template>
  <div class="md:grid md:min-h-dvh md:grid-cols-[15rem_1fr]">
    <aside class="border-b border-linha bg-white md:border-r md:border-b-0">
      <div class="p-4 md:p-5">
        <NuxtLink :to="admin ? '/admin' : '/painel'" class="font-titulo text-2xl font-bold tracking-tight">Konki</NuxtLink>
        <p class="text-sm text-nevoa">{{ admin ? 'Administração' : 'Painel do lojista' }}</p>
        <label v-if="loja" class="mt-4 block text-sm font-medium">Loja
          <select class="campo mt-1" :value="loja.id" @change="trocar">
            <option v-for="l in irmas" :key="l.id" :value="l.id">{{ l.nome }}</option>
          </select>
        </label>
      </div>
      <nav aria-label="Painel" class="flex overflow-x-auto px-2 md:flex-col md:px-3">
        <NuxtLink
          v-for="i in itens" :key="i.para" :to="i.para" :aria-current="atual(i.para) ? 'page' : undefined"
          class="flex min-h-11 shrink-0 items-center border-b-2 px-3 whitespace-nowrap md:rounded-md md:border-b-0"
          :class="atual(i.para) ? 'border-anil font-semibold text-anil md:bg-parede' : 'border-transparent hover:bg-parede'"
        >{{ i.nome }}</NuxtLink>
      </nav>
    </aside>
    <main class="min-w-0 px-4 py-8 sm:px-8"><div class="mx-auto max-w-4xl"><slot /></div></main>
  </div>
</template>
