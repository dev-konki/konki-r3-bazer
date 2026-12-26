<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Auditoria' })
const { dados } = useDados()
const { registrar } = useAcoes()
const { avisar } = useAviso()
const busca = ref('')
const lojaId = ref('')
const registros = computed(() => dados.value.auditoria.filter(r => (!lojaId.value || r.lojaId === lojaId.value)
  && semAcento([r.quem, r.acao, r.alvo, r.de, r.para].join(' ')).includes(semAcento(busca.value.trim()))))
function encerrar(s: Sessao) {
  dados.value.sessoes = dados.value.sessoes.filter(x => x.id !== s.id)
  registrar('Encerrou a sessão', s.usuario)
  avisar(`Sessão de ${s.usuario} encerrada`)
}
</script>

<template>
  <div>
    <h1 class="text-3xl">Auditoria</h1>
    <p class="mt-1 text-nevoa">Quem fez, quando, o valor anterior e o novo. O que você muda no protótipo aparece aqui.</p>
    <div class="mt-6 grid gap-3 sm:grid-cols-[1fr_14rem]">
      <input v-model="busca" type="search" class="campo" placeholder="Pessoa, ação ou valor" aria-label="Buscar na auditoria">
      <select v-model="lojaId" class="campo" aria-label="Loja"><option value="">Todas as lojas</option><option v-for="l in dados.lojas" :key="l.id" :value="l.id">{{ l.nome }}</option></select>
    </div>
    <ListaAuditoria :registros="registros" class="mt-4" />
    <h2 class="mt-10 text-xl">Acessos e sessões abertas</h2>
    <ul class="cartao mt-3 divide-y divide-linha">
      <li v-for="s in dados.sessoes" :key="s.id" class="flex items-center justify-between gap-4 px-5 py-3">
        <div><p class="font-medium">{{ s.usuario }}</p><p class="text-sm text-nevoa">{{ s.aparelho }}. Último acesso: {{ s.quando.toLowerCase() }}</p></div>
        <span v-if="s.quando === 'Agora'" class="text-sm">Esta sessão</span>
        <button v-else class="botao-leve" :aria-label="`Encerrar a sessão de ${s.usuario}`" @click="encerrar(s)">Encerrar</button>
      </li>
    </ul>
  </div>
</template>
