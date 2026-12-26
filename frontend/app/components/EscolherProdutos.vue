<script setup lang="ts">
const escolhidos = defineModel<string[]>({ required: true })
const props = defineProps<{ produtos: Produto[], maximo?: number }>()
const busca = ref('')
const lista = computed(() => props.produtos.filter(p => semAcento(p.nome).includes(semAcento(busca.value.trim()))))
</script>

<template>
  <fieldset>
    <legend class="font-medium">Produtos <span class="font-normal text-nevoa">({{ escolhidos.length }}<template v-if="maximo"> de {{ maximo }}</template>)</span></legend>
    <input v-model="busca" type="search" class="campo mt-1" placeholder="Buscar pelo nome" aria-label="Buscar produto para incluir">
    <div class="mt-2 max-h-60 overflow-y-auto rounded-md border border-linha">
      <label v-for="p in lista" :key="p.id" class="flex min-h-11 items-center gap-3 px-3 hover:bg-parede">
        <input v-model="escolhidos" type="checkbox" :value="p.id" :disabled="!!maximo && escolhidos.length >= maximo && !escolhidos.includes(p.id)" class="size-4 accent-anil">
        {{ p.nome }}
      </label>
      <p v-if="!lista.length" class="p-3 text-nevoa">Nenhum produto encontrado.</p>
    </div>
  </fieldset>
</template>
