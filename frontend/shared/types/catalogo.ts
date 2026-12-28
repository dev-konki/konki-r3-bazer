export type Peca = 'camiseta' | 'camisa' | 'vestido' | 'saia' | 'calca' | 'short' | 'jaqueta' | 'bolsa'

export interface Subcategoria {
  id: string
  nome: string
}

export interface Categoria {
  id: string
  nome: string
  /** Desligada, some das opções das lojas e do cliente. */
  ativa: boolean
  subcategorias: Subcategoria[]
}

/** Como a administração vê a categoria, já vinda da API. */
export interface CategoriaGerida extends Categoria {
  subcategorias: (Subcategoria & { produtos: number })[]
}

export interface Variacao {
  nome: string
  valores: string[]
}

export interface Foto {
  id: string
  /** Imagem enviada. Sem ela, o protótipo mostra um desenho. */
  url?: string
  vista: 'frente' | 'cabide' | 'detalhe'
  /** Valor da variação a que a foto pertence, como "Preta". */
  opcao?: string
  tamanhoKb: number
}

export interface Sku {
  /** Valores na ordem das variações do produto. */
  opcoes: string[]
  codigo: string
  disponivel: boolean
}

export type Disponibilidade = 'disponivel' | 'indisponivel' | 'consulta' | 'oculto'
export type Moderacao = 'aprovado' | 'pendente' | 'reprovado'

export interface Metricas {
  visitas: number
  whatsapp: number
  links: number
  compartilhamentos: number
}

export interface Produto {
  id: string
  lojaId: string
  subcategoriaId: string
  nome: string
  slug: string
  descricao: string
  marca: string
  referencia: string
  /** Nulo quando a loja prefere informar o preço no contato. */
  precoCentavos: number | null
  tags: string[]
  caracteristicas: { nome: string, valor: string }[]
  variacoes: Variacao[]
  skus: Sku[]
  fotos: Foto[]
  publicado: boolean
  disponibilidade: Disponibilidade
  moderacao: Moderacao
  destaque: boolean
  destaquePlataforma: boolean
  lancamento: boolean
  /** Falso deixa o produto fora de toda promoção. Não afeta cupons. */
  aceitaPromocao: boolean
  /** Falso faz o produto recusar todo cupom. Não afeta promoções. */
  aceitaCupom: boolean
  /** Posição no catálogo da loja. */
  ordem: number
  criadoHaDias: number
  metricas: Metricas
  /** Só no protótipo: desenho usado no lugar da foto. */
  peca: Peca
  cor: string
}

export type Limite = 'produtos' | 'usuarios' | 'imagens' | 'armazenamentoMb' | 'lojas' | 'categorias' | 'importacao' | 'colecoes' | 'campanhas' | 'promocoes' | 'cupons'

export interface Plano {
  id: string
  nome: string
  ativo: boolean
  precoCentavos: number
  periodo: 'mês' | 'trimestre' | 'ano'
  limites: Record<Limite, number>
  recursos: string[]
}

/** Plano já vindo da API. Os outros limites e as funcionalidades ainda são do protótipo. */
export interface PlanoGerido {
  id: string
  nome: string
  /** Só os publicados contam. */
  limiteProdutos: number
  /** Sem contar o dono. */
  limiteUsuarios: number
  /** Sem contar as encerradas. Zero: o plano não inclui promoções. */
  limitePromocoes: number
  /** Só os próprios contam. Zero: o plano não inclui cupons, nem os da plataforma. */
  limiteCupons: number
  /** Só as próprias. Zero: o plano não as inclui. */
  limiteCampanhas: number
  /** Contando as escondidas. Zero: o plano não as inclui. */
  limiteColecoes: number
  /** Contando os escondidos. Zero: o plano não os inclui. */
  limiteBanners: number
  precoCentavos: number
  periodoMeses: 1 | 3 | 12
  ativo: boolean
  lojas: number
}

/** Licença já vinda da API. Datas como 2026-12-31, com o fim incluído. */
export interface LicencaGerida {
  id: string
  planoId: string
  plano: string
  /** Contratado, mesmo que o plano mude. */
  precoCentavos: number
  periodoMeses: PlanoGerido['periodoMeses']
  inicio: string
  fim: string
  diasTolerancia: number
  limiteProdutos: number
  limiteUsuarios: number
  limitePromocoes: number
  limiteCupons: number
  /** Só as próprias. Zero: o plano não as inclui. */
  limiteCampanhas: number
  /** Contando as escondidas. Zero: o plano não as inclui. */
  limiteColecoes: number
  /** Contando os escondidos. Zero: o plano não os inclui. */
  limiteBanners: number
  /** Até o fim. Negativo depois dele. */
  diasRestantes: number
  situacao: 'futura' | 'vigente' | 'tolerancia' | 'encerrada'
  ultima: boolean
  podeDesfazer: boolean
}

/** O preço só vem para quem edita a loja. */
export type LicencaEmUso = Omit<LicencaGerida, 'precoCentavos'> & { precoCentavos?: number }

export interface UsoDaLoja {
  id: string
  slug: string
  nome: string
  cor: string
  /** Chave da imagem, ou vazio. */
  logo: string
  cidade: string
  uf: string
  ativa: boolean
  /** Escolha da própria loja. */
  exibir: boolean
  naVitrine: boolean
  publicados: number
  /** Sem contar o dono. */
  usuarios: number
  /** Sem contar as encerradas. */
  promocoes: number
  /** Só os próprios, sem contar os encerrados. */
  cupons: number
  /** Só as próprias, sem contar as encerradas. */
  campanhas: number
  /** Contando as escondidas. */
  colecoes: number
  /** Contando os escondidos. */
  banners: number
  atual: LicencaEmUso | null
  proxima: LicencaEmUso | null
}

export interface LicencaDaLoja {
  lojaId: string
  loja: string
  ativa: boolean
  /** A última que começou, mesmo vencida. */
  atual: LicencaGerida | null
  proxima: LicencaGerida | null
}

export interface Recurso {
  id: string
  nome: string
  descricao: string
  estado: 'ativo' | 'experimental' | 'desligado' | 'descontinuado'
}

export interface Licenca {
  planoId: string
  /** Negativo depois do vencimento. */
  diasRestantes: number
  diasTolerancia: number
  suspensa: boolean
  /** Exceções da loja, por cima do que o plano define. */
  limites: Partial<Record<Limite, number>>
  recursos: Record<string, boolean>
}

export type Permissao = 'produtos.editar' | 'produtos.publicar' | 'loja.editar' | 'descontos.gerenciar' | 'equipe.gerenciar' | 'relatorios.ver'

export interface Membro {
  id: string
  nome: string
  email: string
  cargo: string
  permissoes: Permissao[]
  bloqueado: boolean
  convitePendente: boolean
}

export interface Colecao {
  id: string
  nome: string
  descricao: string
  produtos: string[]
  publica: boolean
}

export interface Banner {
  id: string
  titulo: string
  texto: string
  ativo: boolean
}

export type SituacaoLoja = 'pendente' | 'ativa' | 'suspensa' | 'bloqueada' | 'reprovada'
export type CampoPublico = 'precos' | 'endereco' | 'telefone' | 'whatsapp' | 'instagram' | 'site'

export interface Loja {
  id: string
  empresaId: string
  nome: string
  slug: string
  razaoSocial: string
  cnpj: string
  descricao: string
  segmento: string
  whatsapp: string
  telefone: string
  instagram: string
  site: string
  endereco: string
  regiao: string
  cidade: string
  uf: string
  /** Fictícia. Será calculada a partir da localização do cliente. */
  distanciaKm: number
  cor: string
  logo?: string
  fotos: string[]
  situacao: SituacaoLoja
  exibir: boolean
  publico: Record<CampoPublico, boolean>
  destaque: boolean
  criadaHaDias: number
  metricas: Metricas
  licenca: Licenca
  equipe: Membro[]
  colecoes: Colecao[]
  banners: Banner[]
  campanhas: Campanha[]
  promocoes: Promocao[]
  cupons: Cupom[]
}

export interface Empresa {
  id: string
  nome: string
  dono: string
  email: string
}

export interface Avaliacao {
  id: string
  lojaId: string
  autor: string
  nota: number
  texto: string
  quando: string
  visivel: boolean
}

export interface Denuncia {
  id: string
  tipo: 'produto' | 'loja'
  alvoId: string
  motivo: string
  texto: string
  quando: string
  situacao: 'aberta' | 'procedente' | 'descartada'
}

/** Campanha de uma loja, divulgada na página dela. Fica em `Loja.campanhas`. */
export interface Campanha {
  id: string
  titulo: string
  texto: string
  /** Datas no formato AAAA-MM-DD. */
  inicio: string
  fim: string
  ativa: boolean
  /** Escolhidos sempre pelas lojas, nunca pela plataforma. */
  produtos: string[]
}

export interface Desconto {
  tipo: 'percentual' | 'valor'
  /** Porcentagem inteira, ou centavos. */
  quanto: number
}

export interface RegraDesconto {
  id: string
  desconto: Desconto
  /** Em que produtos vale. Só a lista correspondente é considerada. */
  alcance: 'loja' | 'categorias' | 'produtos'
  /** Categorias inteiras, com as subcategorias que vierem a ter. */
  categorias: string[]
  subcategorias: string[]
  produtos: string[]
  /** Datas no formato AAAA-MM-DD. */
  inicio: string
  fim: string
  ativa: boolean
}

/** Muda o preço mostrado na vitrine enquanto durar. */
export interface Promocao extends RegraDesconto {
  nome: string
}

/** O cliente apresenta o código, e a loja confere e registra o uso. */
export interface Cupom extends RegraDesconto {
  codigo: string
  minimoCentavos: number | null
  limiteUsos: number | null
  limitePorPessoa: number | null
  /** Usos por telefone. Só é guardado quando há limite por pessoa. */
  usosPorTelefone: Record<string, number>
  usos: number
  /** Aparece na página da loja. Senão, só funciona para quem digitar o código. */
  publico: boolean
  /** Soma com o preço de promoção. */
  comPromocao: boolean
}

export interface Registro {
  id: string
  quando: string
  quem: string
  acao: string
  alvo: string
  lojaId?: string
  de?: string
  para?: string
}

export interface Notificacao {
  id: string
  /** Id da loja, ou "admin". */
  destino: string
  titulo: string
  texto: string
  quando: string
  lida: boolean
}

export interface Chamado {
  id: string
  lojaId: string
  tipo: 'Dúvida' | 'Problema técnico' | 'Mudança de plano'
  assunto: string
  situacao: 'aberto' | 'resolvido'
  mensagens: { de: string, texto: string, quando: string }[]
}

export interface Administrador {
  id: string
  nome: string
  email: string
  papel: 'Administrador' | 'Moderação' | 'Suporte'
  bloqueado: boolean
}

export interface ContaCliente {
  id: string
  nome: string
  email: string
  cidade: string
  bloqueado: boolean
}

export interface Sessao {
  id: string
  usuario: string
  aparelho: string
  quando: string
}

export interface RegrasDoSite {
  diasPublicacao: number
  diasTolerancia: number
  cidade: string
  uf: string
}

/** Quem opera o site. Vazio enquanto a plataforma não informa. */
export interface EmpresaDoSite {
  razaoSocial: string
  cnpj: string
  endereco: string
  telefone: string
  emailAtendimento: string
  emailDenuncias: string
  emailPrivacidade: string
}

/** O que qualquer visitante vê da plataforma. */
export type Plataforma = EmpresaDoSite & Omit<RegrasDoSite, 'diasPublicacao'>

/** O que a loja preenche no cadastro de um produto. */
export interface CamposProduto {
  nome: string
  descricao: string
  marca: string
  referencia: string
  subcategoriaId: string
  /** Nulo quando a loja prefere informar o preço no contato. */
  precoCentavos: number | null
  disponivel: boolean
  /** Falso deixa o produto fora de toda promoção. */
  aceitaPromocao: boolean
  /** Falso recusa todo cupom, também os da plataforma. */
  aceitaCupom: boolean
  /** Mostra "Lançamento" no cartão, até a loja desmarcar. */
  lancamento: boolean
  tags: string[]
  caracteristicas: { nome: string, valor: string }[]
  variacoes: Variacao[]
}
export interface FotoGerida {
  id: string
  /** Chave da imagem guardada. */
  arquivo: string
  /** Opção da variação que a foto mostra, ou vazio. Só nos produtos. */
  opcao?: string
}
export interface SituacaoVitrine {
  publicado: boolean
  /** Nulo no rascunho, negativo com o prazo encerrado, zero no último dia. */
  diasRestantes: number | null
  podeRenovar: boolean
  /** Pela moderação. A loja não o publica de novo até ser liberado. */
  retirado: boolean
}
export interface ResultadoPublicacao {
  publicados: number
  renovados: number
  semFoto: number
  semVaga: number
  cedo: number
  retirados: number
}
/** Produto como a loja o vê, já vindo da API. */
export interface ProdutoGerido extends CamposProduto, SituacaoVitrine {
  id: string
  slug: string
  /** A primeira é a principal. */
  fotos: FotoGerida[]
}
export interface PaginaProdutos {
  /** Com os filtros. */
  total: number
  porPagina: number
  /** Da loja toda, sem os filtros. */
  publicados: number
  /** Nulo sem licença. */
  limite: number | null
  vencendo: number
  produtos: (Pick<ProdutoGerido, 'id' | 'nome' | 'referencia' | 'precoCentavos' | 'disponivel'> & SituacaoVitrine & {
    subcategoria: string
    /** Chave da principal, ou vazio. */
    foto: string
  })[]
}

/** Tag como a plataforma a vê. */
export interface TagGerida {
  chave: string
  nome: string
  sugerida: boolean
  produtos: number
}

/** O que fica na vitrine quando a próxima licença começar. */
export interface RevisaoVitrine {
  necessaria: boolean
  licencaId: string
  plano: string
  inicio: string
  limite: number
  escolheu: boolean
  produtos: { id: string, nome: string, foto: string, publicadoEm: string, fica: boolean }[]
}
