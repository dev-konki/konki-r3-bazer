<script setup lang="ts">
useHead({ title: 'Lojas' })
const { lojasVisiveis } = useDados()
const { eu } = useConsumidor()
const f = reactive({ q: '', segmento: '', cidade: eu.value.cidade, regiao: '', perto: false })
const unicos = (l: string[]) => [...new Set(l.filter(Boolean))].sort((a, b) => a.localeCompare(b))
const segmentos = computed(() => unicos(lojasVisiveis.value.map(l => l.segmento)))
const cidades = computed(() => unicos(lojasVisiveis.value.map(l => l.cidade)))
const regioes = computed(() => unicos(lojasVisiveis.value.filter(l => !f.cidade || l.cidade === f.cidade).map(l => l.regiao)))
const lojas = computed(() => {
  const lista = lojasVisiveis.value.filter(l =>
    semAcento(`${l.nome} ${l.descricao}`).includes(semAcento(f.q.trim()))
    && (!f.segmento || l.segmento === f.segmento) && (!f.cidade || l.cidade === f.cidade) && (!f.regiao || l.regiao === f.regiao))
  return f.perto ? [...lista].sort((a, b) => a.distanciaKm - b.distanciaKm) : lista
})
</script>

<template>
  <div class="conteudo pt-8">
    <h1 class="text-3xl">Lojas</h1>
    <div class="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      <label class="text-sm font-medium">Nome <input v-model="f.q" type="search" class="campo mt-1"></label>
      <label class="text-sm font-medium">Segmento
        <select v-model="f.segmento" class="campo mt-1"><option value="">Todos</option><option v-for="s in segmentos" :key="s">{{ s }}</option></select>
      </label>
      <label class="text-sm font-medium">Cidade
        <select v-model="f.cidade" class="campo mt-1" @change="f.regiao = ''"><option value="">Todas</option><option v-for="c in cidades" :key="c">{{ c }}</option></select>
      </label>
      <label class="text-sm font-medium">Região
        <select v-model="f.regiao" class="campo mt-1"><option value="">Todas</option><option v-for="r in regioes" :key="r">{{ r }}</option></select>
      </label>
    </div>
    <div class="mt-3 flex flex-wrap items-center gap-x-6">
      <label class="flex min-h-11 items-center gap-3"><input v-model="f.perto" type="checkbox" class="size-4 accent-anil"> Mais próximas primeiro</label>
      <p v-if="f.perto" class="text-sm text-nevoa">Distâncias de exemplo. O protótipo não usa a sua localização.</p>
    </div>
    <div v-if="lojas.length" class="mt-4 grid gap-4 md:grid-cols-2">
      <LojaCartao v-for="l in lojas" :key="l.id" :loja="l" :distancia="f.perto" />
    </div>
    <p v-else class="cartao mt-4 p-8">Nenhuma loja com esses filtros. Tente outra cidade ou segmento.</p>
  </div>
</template>
