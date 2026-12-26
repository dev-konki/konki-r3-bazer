<script setup lang="ts">
defineProps<{ cupons: (Cupom | CupomSite)[] }>()
const { avisar } = useAviso()
const { dados, descreverAlcance } = useDados()
async function copiar(codigo: string) {
  try {
    await navigator.clipboard.writeText(codigo)
    avisar(`Cupom ${codigo} copiado`)
  }
  catch { avisar(`Anote o código: ${codigo}`) }
}
</script>

<template>
  <section v-if="cupons.length">
    <h2 class="text-2xl">Cupons</h2>
    <p class="text-nevoa">Apresente o código à loja ao combinar a compra.</p>
    <ul class="mt-3 grid gap-3 md:grid-cols-2">
      <li v-for="c in cupons" :key="c.id" class="flex items-center justify-between gap-4 rounded-lg border-2 border-dashed border-tinta bg-white px-5 py-4">
        <div>
          <p class="font-titulo text-xl font-semibold">{{ c.codigo }}</p>
          <p class="font-medium">{{ descreverDesconto(c.desconto) }}</p>
          <p v-if="'lojas' in c" class="text-sm">Cupom da {{ dados.configuracoes.nome }}</p>
          <p class="text-sm text-nevoa">{{ condicoesCupom(c, descreverAlcance(c)) }}</p>
        </div>
        <button type="button" class="botao-leve" :aria-label="`Copiar o cupom ${c.codigo}`" @click="copiar(c.codigo)">Copiar</button>
      </li>
    </ul>
  </section>
</template>
