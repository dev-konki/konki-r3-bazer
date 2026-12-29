<script setup lang="ts">
/** Os filtros de /buscar: ao lado da lista na tela larga, em uma janela no celular. */
type Chave = 'loja' | 'categoria' | 'sub' | 'bairro' | 'tag' | 'min' | 'max' | 'promocao'
const props = defineProps<{ filtro: Record<Chave, string>, opcoes?: FiltrosPublicos }>()
const emit = defineEmits<{ filtrar: [mudanca: Partial<Record<Chave, string>>] }>()
const valor = (e: Event) => (e.target as HTMLInputElement).value.trim() || undefined
const secoes = computed(() => props.opcoes?.secoes ?? [])
const categorias = computed(() => [...new Map(secoes.value.map(s => [s.categoria, s.nomeCategoria]))])
const subcategorias = computed(() => secoes.value.filter(s => s.categoria === props.filtro.categoria))
const seletores = computed(() => [
  { chave: 'loja', nome: 'Loja', todos: 'Todas', opcoes: props.opcoes?.lojas ?? [] },
  { chave: 'bairro', nome: 'Bairro', todos: 'Todos', opcoes: props.opcoes?.bairros ?? [] },
  { chave: 'tag', nome: 'Tag', todos: 'Todas', opcoes: props.opcoes?.tags ?? [] },
] as const)
</script>

<template>
  <div class="grid content-start gap-4">
    <label class="text-sm font-medium">Categoria
      <select class="select mt-1 w-full" :value="filtro.categoria" @change="emit('filtrar', { categoria: valor($event), sub: undefined })">
        <option value="">Todas</option>
        <option v-for="[slug, nome] in categorias" :key="slug" :value="slug">{{ nome }}</option>
      </select>
    </label>
    <label v-if="subcategorias.length" class="text-sm font-medium">Subcategoria
      <select class="select mt-1 w-full" :value="filtro.sub" @change="emit('filtrar', { sub: valor($event) })">
        <option value="">Todas</option>
        <option v-for="s in subcategorias" :key="s.sub" :value="s.sub">{{ s.nome }}</option>
      </select>
    </label>
    <fieldset class="text-sm font-medium">
      <legend>Preço em reais</legend>
      <div class="mt-1 flex gap-2">
        <input class="input w-full" inputmode="decimal" placeholder="De" aria-label="Preço mínimo" :value="filtro.min" @change="emit('filtrar', { min: valor($event) })">
        <input class="input w-full" inputmode="decimal" placeholder="Até" aria-label="Preço máximo" :value="filtro.max" @change="emit('filtrar', { max: valor($event) })">
      </div>
      <p v-if="filtro.min || filtro.max" class="mt-1 font-normal text-base-content/70">Peças sem preço na página ficam de fora.</p>
    </fieldset>
    <label class="flex min-h-11 items-center gap-3 text-sm font-medium">
      <input type="checkbox" class="checkbox checkbox-primary checkbox-sm" :checked="filtro.promocao === '1'" @change="emit('filtrar', { promocao: ($event.target as HTMLInputElement).checked ? '1' : undefined })"> Só em promoção
    </label>
    <label v-for="s in seletores" :key="s.chave" class="text-sm font-medium">{{ s.nome }}
      <select class="select mt-1 w-full" :value="filtro[s.chave]" @change="emit('filtrar', { [s.chave]: valor($event) })">
        <option value="">{{ s.todos }}</option>
        <option v-for="o in s.opcoes" :key="o.valor" :value="o.valor">{{ o.nome }}</option>
      </select>
    </label>
  </div>
</template>
