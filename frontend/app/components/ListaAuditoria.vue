<script setup lang="ts">
defineProps<{ registros: Registro[] }>()
const { loja } = useDados()
</script>

<template>
  <div>
    <ul v-if="registros.length" class="cartao divide-y divide-linha">
      <li v-for="r in registros" :key="r.id" class="px-5 py-3">
        <p><span class="font-medium">{{ r.acao }}</span>: {{ r.alvo }}<template v-if="r.lojaId && loja(r.lojaId)?.nome !== r.alvo">, {{ loja(r.lojaId)?.nome }}</template></p>
        <p v-if="r.de !== undefined || r.para !== undefined" class="text-sm wrap-anywhere"><template v-if="r.de !== undefined">De <s>{{ r.de }}</s> para </template>{{ r.para }}</p>
        <p class="text-sm text-nevoa">{{ r.quem }}, {{ r.quando }}</p>
      </li>
    </ul>
    <p v-else class="cartao p-6 text-nevoa">Nenhum registro.</p>
  </div>
</template>
