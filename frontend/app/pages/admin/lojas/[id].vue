<script setup lang="ts">
definePageMeta({ layout: 'painel' })
const rota = useRoute()
const { dados, loja: achar, empresa, plano, uso, limite, temRecurso, lojaVisivel } = useDados()
const { acessoA } = useAcesso()
const { mudarSituacao, mudarPlano, renovar, registrar } = useAcoes()
const { avisar } = useAviso()
const achada = achar(String((rota.params as Record<string, string>).id))
if (!achada) throw createError({ statusCode: 404, message: 'Loja não encontrada', fatal: true })
const loja = achada
useHead({ title: loja.nome })
const historico = computed(() => dados.value.auditoria.filter(r => r.lojaId === loja.id))
const acoes = computed(() => ({
  pendente: [['Aprovar', 'ativa'], ['Reprovar', 'reprovada']], ativa: [['Suspender', 'suspensa'], ['Bloquear', 'bloqueada']],
  suspensa: [['Reativar', 'ativa'], ['Bloquear', 'bloqueada']], bloqueada: [['Desbloquear', 'ativa']], reprovada: [['Aprovar', 'ativa']],
} as Record<SituacaoLoja, [string, SituacaoLoja][]>)[loja.situacao])
const val = (e: Event) => (e.target as HTMLInputElement).value

function mudarLimite(l: Limite, e: Event) {
  const antes = limite(loja, l)
  const n = Number(val(e))
  if (val(e) === '' || !Number.isInteger(n) || n < 0) {
    const { [l]: _, ...resto } = loja.licenca.limites
    loja.licenca.limites = resto
  }
  else loja.licenca.limites[l] = n
  if (antes !== limite(loja, l)) registrar(`Mudou o limite: ${nomesLimites[l]}`, loja.nome, { lojaId: loja.id, de: String(antes), para: String(limite(loja, l)) })
}
const excecao = (id: string) => loja.licenca.recursos[id] === undefined ? '' : loja.licenca.recursos[id] ? 'sim' : 'nao'
function mudarRecurso(r: Recurso, e: Event) {
  const antes = temRecurso(loja, r.id)
  const { [r.id]: _, ...resto } = loja.licenca.recursos
  loja.licenca.recursos = val(e) ? { ...resto, [r.id]: val(e) === 'sim' } : resto
  registrar(`Mudou a funcionalidade: ${r.nome}`, loja.nome, { lojaId: loja.id, de: antes ? 'liberada' : 'bloqueada', para: temRecurso(loja, r.id) ? 'liberada' : 'bloqueada' })
}
function suspenderLicenca() {
  loja.licenca.suspensa = !loja.licenca.suspensa
  registrar(loja.licenca.suspensa ? 'Suspendeu a licença' : 'Reativou a licença', loja.nome, { lojaId: loja.id })
  avisar(loja.licenca.suspensa ? 'Licença suspensa. A loja saiu da vitrine.' : 'Licença reativada')
}
function mudarDias(campo: 'diasRestantes' | 'diasTolerancia', e: Event) {
  const n = Number(val(e))
  if (!Number.isInteger(n) || (campo === 'diasTolerancia' && n < 0)) return
  registrar(campo === 'diasRestantes' ? 'Mudou a validade em dias' : 'Mudou a tolerância em dias', loja.nome, { lojaId: loja.id, de: String(loja.licenca[campo]), para: String(n) })
  loja.licenca[campo] = n
}
</script>

<template>
  <div>
    <NuxtLink to="/admin/lojas" class="text-anil underline underline-offset-4">Voltar às lojas</NuxtLink>
    <div class="mt-3 flex flex-wrap items-center gap-4">
      <LojaMarca :loja="loja" />
      <div class="flex-1"><h1 class="text-3xl">{{ loja.nome }}</h1><p class="text-nevoa">{{ empresa(loja.empresaId)?.nome }}, de {{ empresa(loja.empresaId)?.dono }}</p></div>
    </div>
    <section class="cartao mt-6 p-5">
      <p class="font-medium">{{ nomesSituacaoLoja[loja.situacao] }}, {{ lojaVisivel(loja) ? 'visível para os consumidores' : 'fora da vitrine' }}. Cadastrada {{ haDias(loja.criadaHaDias) }}.</p>
      <div class="mt-4 flex flex-wrap gap-3">
        <button v-for="[nome, para] in acoes" :key="para" :class="para === 'ativa' ? 'botao' : 'botao-leve'" @click="mudarSituacao(loja, para)">{{ nome }}</button>
        <NuxtLink v-if="acessoA(loja.id)" :to="`/painel/${loja.id}/dados`" class="botao-leve">Editar dados</NuxtLink>
        <NuxtLink v-if="acessoA(loja.id)" :to="`/painel/${loja.id}/produtos`" class="botao-leve">Abrir painel</NuxtLink>
        <NuxtLink v-if="lojaVisivel(loja)" :to="`/lojas/${loja.slug}`" class="botao-leve">Ver catálogo</NuxtLink>
      </div>
    </section>

    <section class="cartao mt-6 p-5">
      <div class="flex flex-wrap items-center justify-between gap-3"><h2 class="text-xl">Licença</h2><SeloLicenca :licenca="loja.licenca" /></div>
      <div class="mt-4 grid gap-4 sm:grid-cols-3">
        <label class="text-sm font-medium">Plano
          <select class="campo mt-1" :value="loja.licenca.planoId" @change="mudarPlano(loja, val($event))"><option v-for="p in dados.planos.filter(p => p.ativo || p.id === loja.licenca.planoId)" :key="p.id" :value="p.id">{{ p.nome }}</option></select>
        </label>
        <label class="text-sm font-medium">Dias até vencer <input type="number" class="campo mt-1" :value="loja.licenca.diasRestantes" @change="mudarDias('diasRestantes', $event)"></label>
        <label class="text-sm font-medium">Dias de tolerância <input type="number" min="0" class="campo mt-1" :value="loja.licenca.diasTolerancia" @change="mudarDias('diasTolerancia', $event)"></label>
      </div>
      <div class="mt-4 flex flex-wrap gap-3">
        <button class="botao-leve" @click="renovar(loja)">Renovar 30 dias</button>
        <button class="botao-leve" @click="suspenderLicenca">{{ loja.licenca.suspensa ? 'Reativar licença' : 'Suspender licença' }}</button>
      </div>
      <div class="mt-6 grid gap-5 sm:grid-cols-3">
        <MedidorUso rotulo="Produtos" :usado="uso(loja).publicados" :limite="uso(loja).limiteProdutos" />
        <MedidorUso rotulo="Usuários" :usado="uso(loja).usuarios" :limite="uso(loja).limiteUsuarios" />
        <MedidorUso rotulo="Armazenamento em MB" :usado="uso(loja).armazenamento" :limite="uso(loja).limiteArmazenamento" />
      </div>
    </section>

    <section class="cartao mt-6 p-5">
      <h2 class="text-xl">Exceções desta loja</h2>
      <p class="text-sm text-nevoa">Vazio segue o plano {{ plano(loja.licenca.planoId)?.nome }}.</p>
      <div class="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <label v-for="(nome, l) in nomesLimites" :key="l" class="flex flex-col justify-end text-sm font-medium">{{ nome }}
          <input type="number" min="0" class="campo mt-1" :value="loja.licenca.limites[l]" :placeholder="String(plano(loja.licenca.planoId)?.limites[l])" @change="mudarLimite(l, $event)">
        </label>
      </div>
      <h3 class="mt-6 text-lg">Funcionalidades</h3>
      <ul class="mt-2 divide-y divide-linha">
        <li v-for="r in dados.recursos" :key="r.id" class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 py-3">
          <div><p class="font-medium">{{ r.nome }}</p><p class="text-sm text-nevoa">{{ temRecurso(loja, r.id) ? 'Liberada agora' : 'Bloqueada agora' }}<template v-if="r.estado !== 'ativo'">, {{ r.estado }} na plataforma</template></p></div>
          <select class="campo w-44!" :value="excecao(r.id)" :aria-label="r.nome" @change="mudarRecurso(r, $event)"><option value="">Seguir o plano</option><option value="sim">Sempre liberar</option><option value="nao">Sempre bloquear</option></select>
        </li>
      </ul>
    </section>

    <section class="cartao mt-6 p-5">
      <h2 class="text-xl">Equipe</h2>
      <ul class="mt-2 divide-y divide-linha"><li v-for="m in loja.equipe" :key="m.id" class="py-3">{{ m.nome }} <span class="text-sm text-nevoa">{{ m.cargo }}, {{ m.email }}</span></li></ul>
      <p v-if="!loja.equipe.length" class="mt-2 text-nevoa">Só o dono usa esta loja.</p>
    </section>
    <section class="mt-8"><h2 class="text-xl">Histórico</h2><ListaAuditoria :registros="historico" class="mt-3" /></section>
  </div>
</template>
