<script setup lang="ts">
definePageMeta({ layout: 'painel' })
useHead({ title: 'Configurações' })
const { avisar } = useAviso()
const api = useApi()
const [{ data: regras, error: semRegras, refresh: verRegras }, { data: cobranca, error: semCobranca, refresh: verCobranca }, { data: empresa, error: semEmpresa, refresh: verEmpresa }, { data: pagamento }] = await Promise.all([
  useFetch<RegrasDoSite>('/api/admin/configuracoes'),
  useFetch<CobrancaDoSite>('/api/admin/configuracoes/cobranca'),
  useFetch<EmpresaDoSite>('/api/admin/configuracoes/empresa'),
  useFetch<{ online: PagamentoOnline | null }>('/api/admin/pagamentos'),
])
if (empresa.value) empresa.value.cnpj = formatarCnpj(empresa.value.cnpj)
const ocupado = ref(false)
async function salvar(caminho: string, body: RegrasDoSite | CobrancaDoSite | EmpresaDoSite, refresh: () => Promise<void>, aviso: string) {
  ocupado.value = true
  if (await api(caminho, { method: 'PUT', body }) !== undefined) {
    await Promise.all([refresh(), refreshNuxtData('plataforma')])
    if (empresa.value) empresa.value.cnpj = formatarCnpj(empresa.value.cnpj)
    avisar(aviso)
  }
  ocupado.value = false
}
const tentar = () => Promise.all([verRegras(), verCobranca(), verEmpresa()])
</script>

<template>
  <div>
    <h1 class="text-2xl sm:text-3xl">Configurações</h1>
    <Alerta tipo="erro" v-if="semRegras || semCobranca || semEmpresa || !regras || !cobranca || !empresa" role="alert" class="mt-6">Não deu para carregar. <button class="min-h-11 link link-primary" @click="tentar()">Tentar de novo</button></Alerta>
    <template v-else>
      <form class="cartao mt-6 grid gap-4 p-4 sm:p-5 sm:grid-cols-[1fr_6rem]" @submit.prevent="salvar('/admin/configuracoes', regras, verRegras, 'Regras salvas')">
        <h2 class="text-xl sm:col-span-2">Regras</h2>
        <label class="font-medium">Cidade atendida <input v-model="regras.cidade" required maxlength="100" class="input w-full mt-1"></label>
        <label class="font-medium">UF <input v-model="regras.uf" required maxlength="2" class="input w-full mt-1 uppercase"></label>
        <p class="-mt-2 text-sm text-base-content/70 sm:col-span-2">Vale para todas as lojas. O "Ver no mapa" usa a cidade para achar o endereço.</p>
        <label class="font-medium sm:col-span-2">Dias na vitrine <input v-model.number="regras.diasPublicacao" type="number" min="15" max="365" required class="input w-full mt-1 block w-28!" aria-describedby="ajuda-dias"></label>
        <p id="ajuda-dias" class="-mt-2 text-sm text-base-content/70 sm:col-span-2">No fim do prazo, o produto sai da vitrine, e a loja pode renovar. Uma mudança vale para as próximas publicações e renovações.</p>
        <label class="font-medium sm:col-span-2">Dias de tolerância da licença <input v-model.number="regras.diasTolerancia" type="number" min="0" max="30" required class="input w-full mt-1 block w-28!" aria-describedby="ajuda-tolerancia"></label>
        <p id="ajuda-tolerancia" class="-mt-2 text-sm text-base-content/70 sm:col-span-2">Por quanto tempo a loja fica no ar depois de a licença vencer. Uma mudança vale para as próximas licenças e aparece nos termos de uso. As atuais mudam em cada loja.</p>
        <div><button class="btn btn-primary" :disabled="ocupado">Salvar regras</button></div>
      </form>

      <form class="cartao mt-6 grid gap-4 p-4 sm:p-5" @submit.prevent="salvar('/admin/configuracoes/cobranca', cobranca, verCobranca, 'Cobrança salva')">
        <h2 class="text-xl">Cobrança das licenças</h2>
        <p v-if="pagamento" class="text-sm">Pagamento online: <strong>{{ pagamento.online ? `ligado, pelo ${nomeDoGateway(pagamento.online.gateway)}${pagamento.online.testes ? ', no ambiente de testes' : ''}` : 'desligado' }}</strong>. <span class="text-base-content/70">É ligado na configuração do servidor.</span></p>
        <label class="font-medium">Dias entre a fatura e o fim da licença <input v-model.number="cobranca.diasFatura" type="number" min="1" max="20" required class="input w-full mt-1 block w-28!" aria-describedby="ajuda-fatura"></label>
        <p id="ajuda-fatura" class="-mt-2 text-sm text-base-content/70">A fatura da renovação sai sozinha com essa antecedência, pelo preço do plano no dia, e vence no último dia da licença.</p>
        <label class="font-medium">Como pagar <textarea v-model="cobranca.comoPagar" rows="4" maxlength="1000" class="textarea w-full mt-1" aria-describedby="ajuda-pagar" /></label>
        <p id="ajuda-pagar" class="-mt-2 text-sm text-base-content/70">Para quem paga por fora: a chave Pix ou os dados do depósito, por exemplo. Só as lojas veem, junto da fatura. Com o pagamento online ligado, pode ficar vazio.</p>
        <div><button class="btn btn-primary" :disabled="ocupado">Salvar cobrança</button></div>
      </form>

      <form class="cartao mt-6 grid gap-4 p-4 sm:p-5 sm:grid-cols-2" @submit.prevent="salvar('/admin/configuracoes/empresa', empresa, verEmpresa, 'Empresa e contatos salvos')">
        <h2 class="text-xl sm:col-span-2">Empresa e contatos</h2>
        <p class="-mt-2 text-sm text-base-content/70 sm:col-span-2">Aparecem no rodapé do site, nos termos de uso e na política de privacidade. O que faltar fica entre colchetes nos textos.</p>
        <label class="font-medium sm:col-span-2">Razão social <input v-model="empresa.razaoSocial" maxlength="200" class="input w-full mt-1"></label>
        <label class="font-medium">CNPJ <input v-model="empresa.cnpj" maxlength="20" class="input w-full mt-1"></label>
        <label class="font-medium">Telefone <input v-model="empresa.telefone" type="tel" maxlength="20" class="input w-full mt-1"></label>
        <label class="font-medium sm:col-span-2">Endereço completo <input v-model="empresa.endereco" maxlength="300" class="input w-full mt-1"></label>
        <label class="font-medium sm:col-span-2">E-mail de atendimento <input v-model="empresa.emailAtendimento" type="email" maxlength="200" class="input w-full mt-1" aria-describedby="ajuda-atendimento"></label>
        <p id="ajuda-atendimento" class="-mt-2 text-sm text-base-content/70 sm:col-span-2">Também aparece no painel das lojas e recebe as respostas aos avisos que o sistema envia.</p>
        <label class="font-medium">E-mail para denúncias <input v-model="empresa.emailDenuncias" type="email" maxlength="200" class="input w-full mt-1" aria-describedby="ajuda-emails"></label>
        <label class="font-medium">E-mail para privacidade <input v-model="empresa.emailPrivacidade" type="email" maxlength="200" class="input w-full mt-1" aria-describedby="ajuda-emails"></label>
        <p id="ajuda-emails" class="-mt-2 text-sm text-base-content/70 sm:col-span-2">Deixe vazio para usar o de atendimento.</p>
        <div><button class="btn btn-primary" :disabled="ocupado">Salvar empresa e contatos</button></div>
      </form>
    </template>
  </div>
</template>
