<script setup lang="ts">
useHead({ title: 'Minha conta' })
const { dados, categoriasAtivas, lojasVisiveis, produtosVisiveis } = useDados()
if (!dados.value.configuracoes.contaConsumidor) throw createError({ statusCode: 404, message: 'Página não encontrada', fatal: true })
const { eu } = useConsumidor()
const { avisar } = useAviso()
const cadastro = ref(false)
const form = reactive({ nome: '', email: '' })
const cidades = computed(() => [...new Set(lojasVisiveis.value.map(l => l.cidade))])
const vistos = computed(() => eu.value.vistos.flatMap(id => produtosVisiveis.value.find(p => p.id === id) ?? []))
function entrar() {
  const achado = dados.value.consumidores.find(c => c.email === form.email)
  if (achado?.bloqueado) return avisar('Esta conta está bloqueada. Fale com o suporte.')
  const nome = (cadastro.value ? form.nome : achado?.nome) || form.email.split('@')[0]!
  eu.value.conta = { nome, email: form.email }
  if (!achado) dados.value.consumidores.push({ id: novoId('co'), nome, email: form.email, cidade: eu.value.cidade, bloqueado: false })
}
</script>

<template>
  <div class="conteudo pt-8">
    <form v-if="!eu.conta" class="cartao mx-auto max-w-md space-y-4 p-6" @submit.prevent="entrar">
      <h1 class="text-3xl">{{ cadastro ? 'Criar conta' : 'Entrar' }}</h1>
      <p class="text-nevoa">Com a conta você avalia lojas e guarda suas buscas. Para ver produtos e favoritar, ela não é necessária.</p>
      <label v-if="cadastro" class="block font-medium">Nome <input v-model="form.nome" required autocomplete="name" class="campo mt-1"></label>
      <label class="block font-medium">E-mail <input v-model="form.email" type="email" required autocomplete="email" class="campo mt-1"></label>
      <label class="block font-medium">Senha <input type="password" :autocomplete="cadastro ? 'new-password' : 'current-password'" class="campo mt-1"></label>
      <p class="text-sm text-nevoa">No protótipo a senha é ignorada. Não use uma senha real.</p>
      <button class="botao w-full">{{ cadastro ? 'Criar conta' : 'Entrar' }}</button>
      <div class="flex flex-wrap justify-between gap-x-4 text-anil">
        <button type="button" class="min-h-11 underline underline-offset-4" @click="cadastro = !cadastro">{{ cadastro ? 'Já tenho conta' : 'Criar uma conta' }}</button>
        <NuxtLink v-if="!cadastro" to="/recuperar-senha" class="flex min-h-11 items-center underline underline-offset-4">Esqueci a senha</NuxtLink>
      </div>
    </form>

    <template v-else>
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div><h1 class="text-3xl">Olá, {{ eu.conta.nome.split(' ')[0] }}</h1><p class="text-nevoa">{{ eu.conta.email }}</p></div>
        <button class="botao-leve" @click="eu.conta = null">Sair</button>
      </div>
      <div class="mt-6 grid gap-6 md:grid-cols-2">
        <section class="cartao p-5">
          <h2 class="text-xl">Preferências</h2>
          <label class="mt-3 block font-medium">Minha cidade
            <select v-model="eu.cidade" class="campo mt-1"><option value="">Todas</option><option v-for="c in cidades" :key="c">{{ c }}</option></select>
          </label>
          <fieldset class="mt-4">
            <legend class="font-medium">Categorias de interesse</legend>
            <div class="grid grid-cols-2">
              <label v-for="c in categoriasAtivas" :key="c.id" class="flex min-h-11 items-center gap-3"><input v-model="eu.categorias" type="checkbox" :value="c.id" class="size-4 accent-anil"> {{ c.nome }}</label>
            </div>
          </fieldset>
        </section>
        <section class="cartao p-5">
          <h2 class="text-xl">Buscas salvas</h2>
          <ul v-if="eu.buscas.length" class="mt-2 divide-y divide-linha">
            <li v-for="(b, i) in eu.buscas" :key="i" class="flex min-h-12 items-center justify-between gap-4">
              <NuxtLink :to="{ path: '/buscar', query: b.query }" class="text-anil underline underline-offset-4">{{ b.nome }}</NuxtLink>
              <button class="min-h-11 text-sm underline underline-offset-4" :aria-label="`Apagar a busca ${b.nome}`" @click="eu.buscas.splice(i, 1)">Apagar</button>
            </li>
          </ul>
          <p v-else class="mt-2 text-nevoa">Use "Salvar busca" na página de produtos.</p>
          <NuxtLink to="/favoritos" class="botao-leve mt-5">Ver favoritos</NuxtLink>
        </section>
      </div>
      <section class="mt-10">
        <GradeProdutos v-if="vistos.length" titulo="Vistos por você" :produtos="vistos" />
        <button v-if="vistos.length" class="botao-leve mt-6" @click="eu.vistos = []">Limpar histórico</button>
      </section>
    </template>
  </div>
</template>
