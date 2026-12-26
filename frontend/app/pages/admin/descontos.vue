<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Promoções e cupons' })
const { dados, descreverAlcance } = useDados()
const promocoes = computed(() => dados.value.lojas.flatMap(l => l.promocoes.map(r => ({ r, loja: l }))))
const cupons = computed(() => dados.value.lojas.flatMap(l => l.cupons.map(c => ({ c, loja: l }))))
</script>

<template>
  <div>
    <h1 class="text-3xl">Promoções e cupons</h1>
    <p class="mt-1 text-nevoa">Criados pelas lojas, que pagam pelos descontos. Para liberar ou bloquear, use Funcionalidades ou as exceções da loja.</p>
    <section class="mt-8">
      <h2 class="text-xl">Promoções</h2>
      <ul class="cartao mt-3 divide-y divide-linha">
        <li v-for="{ r, loja } in promocoes" :key="r.id" class="flex flex-wrap items-center justify-between gap-x-5 gap-y-1 p-5">
          <div><p class="font-medium">{{ r.nome }}</p><p class="text-sm text-nevoa">{{ loja.nome }} · {{ descreverDesconto(r.desconto) }} · {{ r.alcance === 'produtos' ? contar(r.produtos.length, 'produto', 'produtos') : descreverAlcance(r) }} · {{ formatarData(r.inicio) }} a {{ formatarData(r.fim) }}</p></div>
          <span class="text-sm">{{ situacaoPeriodo(r) }}</span>
        </li>
        <li v-if="!promocoes.length" class="p-5 text-nevoa">Nenhuma promoção.</li>
      </ul>
    </section>
    <section class="mt-8">
      <h2 class="text-xl">Cupons</h2>
      <ul class="cartao mt-3 divide-y divide-linha">
        <li v-for="{ c, loja } in cupons" :key="c.id" class="flex flex-wrap items-center justify-between gap-x-5 gap-y-1 p-5">
          <div><p class="font-medium">{{ c.codigo }}</p><p class="text-sm text-nevoa">{{ loja.nome }} · {{ descreverDesconto(c.desconto) }} · {{ contar(c.usos, 'uso', 'usos') }} · {{ condicoesCupom(c, descreverAlcance(c)) }}</p></div>
          <span class="text-sm">{{ situacaoCupom(c) }}</span>
        </li>
        <li v-if="!cupons.length" class="p-5 text-nevoa">Nenhum cupom.</li>
      </ul>
    </section>
  </div>
</template>
