<script setup lang="ts">
/** Um caso em uma lista. Quem trabalha na loja sabe que ele existe, mas não o abre. */
defineProps<{ caso: CasoNaLista }>()
</script>

<template>
  <li class="cartao flex flex-wrap items-start justify-between gap-x-6 gap-y-3 p-5" :class="caso.situacao !== 'encerrado' && (caso.urgente || caso.atrasado) && 'border-l-4 border-l-error'">
    <div class="min-w-0 flex-1 basis-60">
      <p class="text-sm text-base-content/70">Nº {{ caso.numero }} · {{ caso.alvo === 'loja' ? 'Loja' : `Produto da ${caso.loja}` }}</p>
      <h2 class="text-lg break-words">
        <template v-if="caso.daMinhaLoja">{{ caso.produto || caso.loja }}</template>
        <NuxtLink v-else :to="`/moderacao/casos/${caso.id}`" class="link">{{ caso.produto || caso.loja }}</NuxtLink>
      </h2>
      <p>{{ motivosModeracao[caso.motivo] }}<template v-if="caso.quantasDenuncias"> · {{ contar(caso.quantasDenuncias, 'denúncia', 'denúncias') }}</template></p>
      <p class="mt-1 text-sm text-base-content/70">{{ situacaoDoCaso(caso) }}</p>
      <p v-if="caso.situacao !== 'encerrado'" class="mt-1 text-sm" :class="caso.atrasado && 'font-semibold text-error'">
        <strong v-if="caso.urgente" class="text-error">Urgente. </strong>{{ prazoDoCaso(caso) }}<template v-if="caso.contestado"> · A loja contestou</template>
      </p>
    </div>
    <p v-if="caso.daMinhaLoja" class="max-w-48 text-sm text-base-content/70">É da sua loja: outra pessoa precisa tratar.</p>
    <slot v-else />
  </li>
</template>
