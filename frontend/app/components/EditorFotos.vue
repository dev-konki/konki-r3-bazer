<script setup lang="ts">
/** Cada mudança é salva na hora, sem depender do resto do formulário. */
const props = defineProps<{
  caminho: string
  iniciais: FotoGerida[]
  maximo: number
  /** Como se chama a primeira: "principal" ou "capa". */
  primeira: string
  ajuda: string
  deitadas?: boolean
  /** Opções das variações, no produto que as tem. */
  opcoes?: string[]
}>()
const { avisar } = useAviso()
const api = useApi()
const fotos = ref(props.iniciais.map(f => ({ ...f })))
const enviando = ref('')
const ocupado = ref(false)

async function enviar(arquivos: File[]) {
  const cabem = arquivos.slice(0, props.maximo - fotos.value.length)
  ocupado.value = true
  let enviadas = 0
  for (const a of cabem) {
    enviando.value = `Enviando ${enviadas + 1} de ${cabem.length}…`
    const foto = await api<FotoGerida>(`${props.caminho}/fotos`, { method: 'POST', body: a })
    if (!foto) break // o motivo já está na tela
    fotos.value.push(foto)
    enviadas++
  }
  enviando.value = ''
  ocupado.value = false
  if (enviadas < cabem.length) return
  const sobraram = arquivos.length - cabem.length
  avisar(sobraram ? `${contar(sobraram, 'foto não coube', 'fotos não couberam')}: o limite é ${props.maximo}` : contar(enviadas, 'foto salva', 'fotos salvas'))
}
async function arrumar(novas: FotoGerida[]) {
  const antes = fotos.value
  fotos.value = novas
  ocupado.value = true
  if (await api(`${props.caminho}/fotos`, { method: 'PUT', body: { fotos: novas } }) === undefined) fotos.value = antes
  ocupado.value = false
}
function mover(i: number, para: number) {
  const novas = [...fotos.value]
  novas.splice(para, 0, ...novas.splice(i, 1))
  return arrumar(novas)
}
const mudarOpcao = (i: number, e: Event) => arrumar(fotos.value.map((f, j) => j === i ? { ...f, opcao: (e.target as HTMLSelectElement).value } : f))

const tirando = ref<FotoGerida>()
const confirmar = computed({ get: () => !!tirando.value, set: (v) => { if (!v) tirando.value = undefined } })
async function tirar() {
  const { id } = tirando.value!
  ocupado.value = true
  if (await api(`${props.caminho}/fotos/${id}`, { method: 'DELETE' }) !== undefined) {
    fotos.value = fotos.value.filter(f => f.id !== id)
    avisar('Foto removida')
  }
  tirando.value = undefined
  ocupado.value = false
}
</script>

<template>
  <section class="cartao p-5" :aria-busy="ocupado">
    <h2 class="text-lg">Fotos <span class="font-sans text-base font-normal text-nevoa">{{ fotos.length }} de {{ maximo }}</span></h2>
    <p class="text-sm text-nevoa">{{ ajuda }} As mudanças nas fotos são salvas na hora.</p>
    <ul v-if="fotos.length" class="mt-3 grid grid-cols-2 gap-x-3 gap-y-4 sm:grid-cols-[repeat(auto-fill,9rem)] sm:gap-x-4">
      <li v-for="(f, i) in fotos" :key="f.id" class="min-w-0">
        <img :src="urlImagem(f.arquivo, 400)" :alt="`Foto ${i + 1}${f.opcao ? `, ${f.opcao}` : ''}`" class="w-full rounded bg-linha object-cover" :class="deitadas ? 'aspect-4/3' : 'aspect-4/5'">
        <p v-if="i === 0" class="mt-1 text-sm font-medium first-letter:uppercase">{{ primeira }}</p>
        <button v-else type="button" class="mt-1 text-sm text-anil underline underline-offset-4 disabled:opacity-40" :disabled="ocupado" :aria-label="`Tornar a foto ${i + 1} ${primeira}`" @click="mover(i, 0)">Tornar {{ primeira }}</button>
        <select v-if="opcoes?.length" :value="f.opcao" class="campo mt-2 px-2 text-sm" :disabled="ocupado" :aria-label="`Variação da foto ${i + 1}`" @change="mudarOpcao(i, $event)">
          <option value="">Todas</option>
          <option v-for="o in opcoes" :key="o" :value="o">{{ o }}</option>
        </select>
        <div class="flex items-center text-sm text-anil *:min-h-11">
          <button type="button" class="w-9 disabled:opacity-40" :disabled="ocupado || i === 0" :aria-label="`Mover a foto ${i + 1} para antes`" @click="mover(i, i - 1)">←</button>
          <button type="button" class="w-9 disabled:opacity-40" :disabled="ocupado || i === fotos.length - 1" :aria-label="`Mover a foto ${i + 1} para depois`" @click="mover(i, i + 1)">→</button>
          <button type="button" class="ml-auto text-alerta underline underline-offset-4" :disabled="ocupado" :aria-label="`Remover a foto ${i + 1}`" @click="tirando = f">Remover</button>
        </div>
      </li>
    </ul>
    <CampoImagem v-if="fotos.length < maximo" :rotulo="enviando || 'Adicionar fotos'" varias :disabled="ocupado" class="mt-3" @escolhidas="enviar" />
    <Janela v-model="confirmar" titulo="Remover esta foto?">
      <p class="mt-3">Ela é apagada de vez.</p>
      <div class="mt-5 flex gap-3">
        <button type="button" class="botao bg-alerta hover:bg-alerta" :disabled="ocupado" @click="tirar">Remover</button>
        <button type="button" class="botao-leve" @click="confirmar = false">Cancelar</button>
      </div>
    </Janela>
  </section>
</template>
