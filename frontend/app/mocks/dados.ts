// Dados fictícios do protótipo de telas. Serão trocados pela API.

export interface Dados {
  categorias: Categoria[]
  tags: string[]
  segmentos: string[]
  recursos: Recurso[]
  planos: Plano[]
  empresas: Empresa[]
  lojas: Loja[]
  produtos: Produto[]
  avaliacoes: Avaliacao[]
  denuncias: Denuncia[]
  campanhas: CampanhaSite[]
  cupons: CupomSite[]
  auditoria: Registro[]
  notificacoes: Notificacao[]
  chamados: Chamado[]
  comunicados: { id: string, titulo: string, texto: string, quando: string }[]
  administradores: Administrador[]
  clientes: ContaCliente[]
  sessoes: Sessao[]
  configuracoes: Configuracoes
}

type Resumo = [
  lojaId: string, subcategoriaId: string, nome: string, preco: number | null,
  peca: Peca, cor: string, tags: string[], variacoes: Record<string, string[]>, publicado?: boolean,
]

const resumos: Resumo[] = [
  ['atelie-aurora', 'vestidos', 'Vestido midi de linho', 18990, 'vestido', '#c8553d', ['linho', 'verão'], { Tamanho: ['P', 'M', 'G'] }],
  ['atelie-aurora', 'saias', 'Saia evasê jeans', 12990, 'saia', '#3f6296', ['jeans'], { Tamanho: ['36', '38', '40', '42'] }],
  ['atelie-aurora', 'blusas', 'Camisa de viscose', 11990, 'camisa', '#7a9e7e', ['trabalho'], { Tamanho: ['P', 'M', 'G'], Cor: ['Verde', 'Branca'] }],
  ['atelie-aurora', 'bolsas', 'Bolsa estruturada', 15990, 'bolsa', '#8a5a44', ['couro sintético'], { Cor: ['Caramelo', 'Preta'] }],
  ['atelie-aurora', 'vestidos', 'Vestido de festa longo', null, 'vestido', '#5b2a86', ['festa'], { Tamanho: ['P', 'M'] }],
  ['atelie-aurora', 'blusas', 'Camiseta canelada', 5990, 'camiseta', '#d98fa5', ['básico'], { Tamanho: ['P', 'M', 'G'] }, false],
  ['trilho-street', 'camisetas', 'Camiseta oversized', 8990, 'camiseta', '#e0a526', ['streetwear', 'algodão'], { Tamanho: ['M', 'G', 'GG'], Cor: ['Mostarda', 'Preta', 'Branca'] }],
  ['trilho-street', 'calcas', 'Calça cargo', 17990, 'calca', '#5f6b4e', ['streetwear'], { Tamanho: ['38', '40', '42', '44'] }],
  ['trilho-street', 'casacos', 'Jaqueta corta-vento', 21990, 'jaqueta', '#2f7f86', ['inverno'], { Tamanho: ['M', 'G', 'GG'] }],
  ['trilho-street', 'camisetas', 'Camiseta estampada', 7990, 'camiseta', '#b8433f', ['streetwear'], { Tamanho: ['P', 'M', 'G'] }],
  ['primeiro-passo', 'infantil-meninas', 'Vestido infantil', 7490, 'vestido', '#e58a3c', ['verão'], { Idade: ['2', '4', '6', '8'] }],
  ['primeiro-passo', 'infantil-meninos', 'Short de moletom', 4990, 'short', '#4a6fa5', ['básico', 'algodão'], { Idade: ['4', '6', '8', '10'] }],
  ['primeiro-passo', 'infantil-meninos', 'Camiseta infantil', 3990, 'camiseta', '#57a773', ['algodão'], { Idade: ['2', '4', '6'] }],
  ['alfaia', 'calcas', 'Calça de alfaiataria', 22990, 'calca', '#4b4e6d', ['trabalho'], { Tamanho: ['38', '40', '42', '44'] }],
  ['alfaia', 'camisas', 'Camisa social', 16990, 'camisa', '#8fb3d9', ['trabalho', 'algodão'], { Tamanho: ['P', 'M', 'G', 'GG'], Cor: ['Azul', 'Branca'] }],
  ['alfaia', 'casacos', 'Blazer de lã fria', 45990, 'jaqueta', '#6b4f3f', ['trabalho', 'festa'], { Tamanho: ['48', '50', '52'] }],
]

const marcas: Record<string, string[]> = {
  'atelie-aurora': ['Aurora', 'Linho & Cia'], 'trilho-street': ['Trilho', 'Asfalto'], 'primeiro-passo': ['Pingo'], alfaia: ['Alfaia', 'Corte Fino'],
  brisa: ['Brisa'],
}

/** Todas as combinações das variações, cada uma com o próprio código. */
export function criarSkus(referencia: string, variacoes: Variacao[], atuais: Sku[] = []): Sku[] {
  if (!variacoes.length) return []
  const combinacoes = variacoes.reduce<string[][]>((l, v) => l.flatMap(c => v.valores.map(o => [...c, o])), [[]])
  return combinacoes.map(opcoes => atuais.find(s => s.opcoes.join('|') === opcoes.join('|')) ?? {
    opcoes, codigo: [referencia, ...opcoes.map(o => criarSlug(o).slice(0, 3).toUpperCase())].join('-'), disponivel: true,
  })
}

export function semMetricas(): Metricas {
  return { visitas: 0, whatsapp: 0, links: 0, compartilhamentos: 0 }
}

/** Data de hoje mais n dias, em AAAA-MM-DD. */
export function emDias(n: number) {
  return new Date(Date.now() + n * 86_400_000).toISOString().slice(0, 10)
}

export function novaLoja(campos: Pick<Loja, 'id' | 'empresaId' | 'nome' | 'cidade' | 'uf'> & Partial<Loja>): Loja {
  return {
    slug: campos.id, razaoSocial: '', cnpj: '', descricao: '', segmento: '', whatsapp: '', telefone: '', instagram: '', site: '',
    endereco: '', regiao: '', distanciaKm: 5, cor: '#5b7a99', fotos: [], situacao: 'ativa', exibir: true, destaque: false, criadaHaDias: 0,
    publico: { precos: true, endereco: true, telefone: true, whatsapp: true, instagram: true, site: true },
    metricas: semMetricas(), licenca: novaLicenca('arara', 30), equipe: [], colecoes: [], banners: [], campanhas: [], promocoes: [], cupons: [], ...campos,
  }
}
export function novaLicenca(planoId: string, diasRestantes: number, diasTolerancia = 7): Licenca {
  return { planoId, diasRestantes, diasTolerancia, suspensa: false, limites: {}, recursos: {} }
}
const pessoa = (id: string, nome: string, cargo: string, permissoes: Permissao[]): Membro => ({
  id, nome, cargo, permissoes, email: `${criarSlug(nome.split(' ')[0]!)}@exemplo.com`, bloqueado: false, convitePendente: false,
})

const todosRecursos = ['skus', 'importacao', 'colecoes', 'banners', 'campanhas', 'promocoes', 'cupons', 'estatisticas']

export const dadosIniciais: Dados = {
  categorias: [
    { id: 'feminino', nome: 'Feminino', ativa: true, subcategorias: [
      { id: 'vestidos', nome: 'Vestidos' }, { id: 'saias', nome: 'Saias' }, { id: 'blusas', nome: 'Blusas e camisas' },
    ] },
    { id: 'masculino', nome: 'Masculino', ativa: true, subcategorias: [
      { id: 'camisetas', nome: 'Camisetas' }, { id: 'camisas', nome: 'Camisas' }, { id: 'calcas', nome: 'Calças' }, { id: 'casacos', nome: 'Casacos' },
    ] },
    { id: 'infantil', nome: 'Infantil', ativa: true, subcategorias: [
      { id: 'infantil-meninas', nome: 'Meninas' }, { id: 'infantil-meninos', nome: 'Meninos' },
    ] },
    { id: 'acessorios', nome: 'Acessórios', ativa: true, subcategorias: [{ id: 'bolsas', nome: 'Bolsas' }] },
  ],
  tags: ['algodão', 'básico', 'festa', 'inverno', 'jeans', 'linho', 'streetwear', 'trabalho', 'verão'],
  segmentos: ['Moda feminina', 'Moda masculina', 'Moda infantil', 'Streetwear', 'Moda praia'],
  recursos: [
    { id: 'skus', nome: 'SKUs por variação', descricao: 'Código e disponibilidade para cada combinação de cor e tamanho.', estado: 'ativo' },
    { id: 'importacao', nome: 'Importação e exportação', descricao: 'Cadastro e atualização de produtos por CSV.', estado: 'ativo' },
    { id: 'colecoes', nome: 'Coleções', descricao: 'Grupos de produtos com link próprio.', estado: 'ativo' },
    { id: 'banners', nome: 'Banners da loja', descricao: 'Avisos e lançamentos no topo da página da loja.', estado: 'ativo' },
    { id: 'campanhas', nome: 'Campanhas da loja', descricao: 'Campanhas próprias, na página da loja e por link. Participar das campanhas do site é livre.', estado: 'ativo' },
    { id: 'promocoes', nome: 'Promoções', descricao: 'Preço com desconto na vitrine, por período.', estado: 'ativo' },
    { id: 'cupons', nome: 'Cupons de desconto', descricao: 'Códigos que o cliente apresenta à loja.', estado: 'ativo' },
    { id: 'estatisticas', nome: 'Estatísticas', descricao: 'Visitas, cliques e produtos mais vistos.', estado: 'ativo' },
    { id: 'provador', nome: 'Provador virtual', descricao: 'Teste com poucas lojas, liberado uma a uma.', estado: 'experimental' },
  ],
  planos: [
    { id: 'arara', nome: 'Arara', ativo: true, periodo: 'mês', precoCentavos: 4990, recursos: ['skus', 'colecoes', 'campanhas', 'promocoes'],
      limites: { produtos: 5, usuarios: 2, imagens: 4, armazenamentoMb: 100, lojas: 3, categorias: 0, importacao: 0, colecoes: 2, campanhas: 1, promocoes: 1, cupons: 0 } },
    { id: 'vitrine', nome: 'Vitrine', ativo: true, periodo: 'mês', precoCentavos: 9990, recursos: todosRecursos,
      limites: { produtos: 50, usuarios: 5, imagens: 8, armazenamentoMb: 1000, lojas: 5, categorias: 5, importacao: 100, colecoes: 10, campanhas: 5, promocoes: 5, cupons: 5 } },
    { id: 'galeria', nome: 'Galeria', ativo: true, periodo: 'mês', precoCentavos: 24990, recursos: todosRecursos,
      limites: { produtos: 300, usuarios: 15, imagens: 12, armazenamentoMb: 5000, lojas: 20, categorias: 20, importacao: 1000, colecoes: 50, campanhas: 30, promocoes: 30, cupons: 30 } },
  ],
  empresas: [
    { id: 'e1', nome: 'Grupo Horizonte', dono: 'Helena Prado', email: 'helena@exemplo.com' },
    { id: 'e2', nome: 'Alfaia Confecções', dono: 'Otávio Reis', email: 'otavio@exemplo.com' },
    { id: 'e3', nome: 'Brisa Moda Praia', dono: 'Lia Duarte', email: 'lia@exemplo.com' },
  ],
  lojas: [
    novaLoja({
      id: 'atelie-aurora', empresaId: 'e1', nome: 'Ateliê Aurora', slug: 'atelie-aurora', cor: '#c8553d', segmento: 'Moda feminina',
      descricao: 'Moda feminina em tecidos leves, com ajustes feitos na própria loja.', destaque: true, criadaHaDias: 210,
      whatsapp: '5500900000001', telefone: '(00) 3000-0001', instagram: 'atelieaurora.exemplo', site: 'https://aurora.example',
      endereco: 'Rua das Palmeiras, 120', regiao: 'Centro', cidade: 'Vila Serena', uf: 'SP', distanciaKm: 1.2,
      metricas: { visitas: 1840, whatsapp: 212, links: 96, compartilhamentos: 41 },
      licenca: novaLicenca('arara', 24),
      promocoes: [{ id: 'pr2', nome: 'Fim de ano', desconto: { tipo: 'valor', quanto: 3000 }, alcance: 'produtos', categorias: [], subcategorias: [], produtos: ['p1'], inicio: emDias(-4), fim: emDias(8), ativa: true }],
      equipe: [
        pessoa('m1', 'Bianca Lopes', 'Administrador da loja', perfisEquipe['Administrador da loja']!),
        pessoa('m2', 'Caio Mendes', 'Vendedor', ['produtos.editar']),
      ],
      colecoes: [{ id: 'verao', nome: 'Verão leve', descricao: 'Linho e viscose para os dias quentes.', produtos: ['p1', 'p3'], publica: true }],
    }),
    novaLoja({
      id: 'trilho-street', empresaId: 'e1', nome: 'Trilho Street', slug: 'trilho-street', cor: '#2f7f86', segmento: 'Streetwear',
      descricao: 'Streetwear de marcas independentes da região.', destaque: true, criadaHaDias: 95,
      whatsapp: '5500900000002', telefone: '(00) 3000-0002', instagram: 'trilhostreet.exemplo',
      endereco: 'Av. Central, 845', regiao: 'Centro', cidade: 'Vila Serena', uf: 'SP', distanciaKm: 2.8,
      metricas: { visitas: 2630, whatsapp: 318, links: 154, compartilhamentos: 87 },
      licenca: novaLicenca('vitrine', -3),
      equipe: [
        pessoa('m3', 'Davi Rocha', 'Editor de catálogo', perfisEquipe['Editor de catálogo']!),
        pessoa('m4', 'Nina Farias', 'Visualizador de relatórios', perfisEquipe['Visualizador de relatórios']!),
      ],
      colecoes: [{ id: 'inverno', nome: 'Rua no frio', descricao: 'Camadas para sair à noite.', produtos: ['p8', 'p9'], publica: true }],
      banners: [{ id: 'b1', titulo: 'Chegou a jaqueta corta-vento', texto: 'Três tamanhos, para provar na loja.', ativo: true }],
      campanhas: [{ id: 'semana-rua', titulo: 'Semana da rua', texto: 'Camiseta e cargo para montar o look inteiro.', inicio: emDias(-2), fim: emDias(12), ativa: true, produtos: ['p7', 'p8'] }],
      promocoes: [{ id: 'pr1', nome: 'Troca de estação', desconto: { tipo: 'percentual', quanto: 20 }, alcance: 'produtos', categorias: [], subcategorias: [], produtos: ['p9', 'p10'], inicio: emDias(-3), fim: emDias(10), ativa: true }],
      cupons: [
        { id: 'cp1', codigo: 'RUA10', desconto: { tipo: 'percentual', quanto: 10 }, alcance: 'loja', categorias: [], subcategorias: [], produtos: [], inicio: emDias(-20), fim: emDias(25), ativa: true, minimoCentavos: 10000, limiteUsos: 50, usos: 18, limitePorPessoa: 1, usosPorTelefone: {}, publico: true, comPromocao: false },
        { id: 'cp2', codigo: 'VOLTA30', desconto: { tipo: 'valor', quanto: 3000 }, alcance: 'loja', categorias: [], subcategorias: [], produtos: [], inicio: emDias(-5), fim: emDias(40), ativa: true, minimoCentavos: 15000, limiteUsos: 20, usos: 4, limitePorPessoa: null, usosPorTelefone: {}, publico: false, comPromocao: true },
      ],
    }),
    novaLoja({
      id: 'primeiro-passo', empresaId: 'e1', nome: 'Primeiro Passo', slug: 'primeiro-passo', cor: '#e58a3c', segmento: 'Moda infantil',
      descricao: 'Roupas infantis confortáveis, do bebê aos 10 anos.', criadaHaDias: 40,
      whatsapp: '5500900000003', endereco: 'Rua do Mercado, 33', regiao: 'Porto Velho', cidade: 'Porto Claro', uf: 'SP', distanciaKm: 14.5,
      metricas: { visitas: 720, whatsapp: 64, links: 12, compartilhamentos: 9 },
      licenca: novaLicenca('arara', 58),
      promocoes: [{ id: 'pr3', nome: 'Semana dos meninos', desconto: { tipo: 'percentual', quanto: 10 }, alcance: 'categorias', categorias: [], subcategorias: ['infantil-meninos'], produtos: [], inicio: emDias(-1), fim: emDias(6), ativa: true }],
    }),
    novaLoja({
      id: 'alfaia', empresaId: 'e2', nome: 'Alfaia', slug: 'alfaia', cor: '#4b4e6d', segmento: 'Moda masculina',
      razaoSocial: 'Alfaia Confecções Ltda.', descricao: 'Alfaiataria masculina pronta e sob medida.', criadaHaDias: 160,
      whatsapp: '5500900000004', telefone: '(00) 3000-0004', site: 'https://alfaia.example',
      endereco: 'Praça da Matriz, 7', regiao: 'Matriz', cidade: 'Porto Claro', uf: 'SP', distanciaKm: 12.1,
      metricas: { visitas: 1310, whatsapp: 143, links: 71, compartilhamentos: 22 },
      licenca: novaLicenca('vitrine', 140),
    }),
    novaLoja({
      id: 'brisa', empresaId: 'e3', nome: 'Brisa', cor: '#3f8fb0', segmento: 'Moda praia', situacao: 'pendente',
      descricao: 'Peças leves para praia e piscina.', whatsapp: '5500900000005', endereco: 'Rua da Orla, 5', regiao: 'Orla',
      cidade: 'Porto Claro', uf: 'SP', distanciaKm: 16, criadaHaDias: 2,
    }),
  ],
  produtos: resumos.map(([lojaId, subcategoriaId, nome, precoCentavos, peca, cor, tags, opcoes, publicado = true], i) => {
    const variacoes = Object.entries(opcoes).map(([n, valores]) => ({ nome: n, valores }))
    const referencia = `${lojaId.slice(0, 3).toUpperCase()}${String(i + 1).padStart(3, '0')}`
    const cores = variacoes.find(v => v.nome === 'Cor')?.valores ?? []
    const visitas = 60 + (i * 137) % 480
    return {
      id: `p${i + 1}`, lojaId, subcategoriaId, nome, precoCentavos, peca, cor, tags, publicado, variacoes, referencia,
      slug: criarSlug(nome),
      descricao: 'Texto de exemplo. Aqui a loja descreve o tecido, o caimento e os cuidados com a peça.',
      marca: marcas[lojaId]![i % marcas[lojaId]!.length]!,
      caracteristicas: [{ nome: 'Lavagem', valor: 'À mão ou ciclo delicado' }, { nome: 'Origem', valor: 'Feito no Brasil' }],
      skus: criarSkus(referencia, variacoes).map((s, n) => ({ ...s, disponivel: n !== 2 })),
      fotos: (['frente', 'cabide', 'detalhe'] as const).map((vista, n) => ({
        id: `f${i + 1}-${n}`, vista, opcao: cores[n], tamanhoKb: 380 + n * 90,
      })),
      disponibilidade: precoCentavos === null ? 'consulta' : i === 9 ? 'indisponivel' : 'disponivel',
      moderacao: i === 11 ? 'pendente' : 'aprovado',
      destaque: i % 4 === 0, destaquePlataforma: [0, 7, 8, 14].includes(i), lancamento: i === 8, aceitaPromocao: i !== 7, aceitaCupom: i !== 9,
      ordem: i, criadoHaDias: (i * 11) % 60,
      metricas: { visitas, whatsapp: Math.round(visitas * 0.12), links: Math.round(visitas * 0.04), compartilhamentos: (i * 7) % 23 },
    }
  }),
  avaliacoes: [
    { id: 'a1', lojaId: 'atelie-aurora', autor: 'Marina', nota: 5, texto: 'Fizeram a barra do vestido na hora.', quando: 'há 4 dias', visivel: true },
    { id: 'a2', lojaId: 'atelie-aurora', autor: 'Joana', nota: 4, texto: 'Peças bonitas, loja pequena. Vale ligar antes.', quando: 'há 12 dias', visivel: true },
    { id: 'a3', lojaId: 'trilho-street', autor: 'Igor', nota: 5, texto: 'Responderam rápido e separaram o tamanho para mim.', quando: 'há 6 dias', visivel: true },
  ],
  denuncias: [
    { id: 'd1', tipo: 'produto', alvoId: 'p10', motivo: 'Preço diferente na loja', texto: 'Na loja estava mais caro.', quando: 'há 1 dia', situacao: 'aberta' },
    { id: 'd2', tipo: 'loja', alvoId: 'primeiro-passo', motivo: 'Endereço ou contato errado', texto: 'O número da rua mudou.', quando: 'há 3 dias', situacao: 'aberta' },
  ],
  campanhas: [
    { id: 'festas', titulo: 'Roupa para as festas', texto: 'Peças das lojas da região para o fim de ano.', espaco: 'inicio-topo', inicio: emDias(-10), fim: emDias(20), ativa: true, maximoPorLoja: 4, produtos: ['p5', 'p1', 'p15', 'p16'] },
    { id: 'algodao', titulo: 'Tudo em algodão', texto: 'Camisetas, camisas e shorts para o dia a dia.', espaco: 'inicio-meio', inicio: emDias(-5), fim: emDias(40), ativa: true, maximoPorLoja: 3, produtos: ['p7', 'p13', 'p15'] },
  ],
  cupons: [
    { id: 'cs1', codigo: 'KONKI5', desconto: { tipo: 'percentual', quanto: 5 }, alcance: 'loja', categorias: [], subcategorias: [], produtos: [], inicio: emDias(-6), fim: emDias(30), ativa: true, minimoCentavos: null, limiteUsos: 500, usos: 9, limitePorPessoa: 1, usosPorTelefone: {}, publico: true, comPromocao: true, lojas: ['alfaia'], usosPorLoja: { alfaia: 9 } },
  ],
  auditoria: [
    { id: 'r1', quando: 'há 2 dias', quem: 'Rita Campos', acao: 'Cadastrou a loja', alvo: 'Brisa', lojaId: 'brisa' },
    { id: 'r2', quando: 'há 5 dias', quem: 'Rita Campos', acao: 'Mudou o plano', alvo: 'Trilho Street', lojaId: 'trilho-street', de: 'Arara', para: 'Vitrine' },
    { id: 'r3', quando: 'há 8 dias', quem: 'Helena Prado', acao: 'Mudou o preço', alvo: 'Saia evasê jeans', lojaId: 'atelie-aurora', de: 'R$ 139,90', para: 'R$ 129,90' },
  ],
  notificacoes: [
    { id: 'n1', destino: 'atelie-aurora', titulo: 'Comunicado da plataforma', texto: 'Agora dá para criar coleções com link próprio.', quando: 'há 3 dias', lida: false },
    { id: 'n2', destino: 'admin', titulo: 'Loja aguardando aprovação', texto: 'Brisa foi cadastrada e precisa de revisão.', quando: 'há 2 dias', lida: false },
  ],
  chamados: [
    { id: 'c1', lojaId: 'atelie-aurora', tipo: 'Dúvida', assunto: 'Como trocar a foto principal?', situacao: 'aberto', mensagens: [
      { de: 'Bianca Lopes', texto: 'A foto que aparece na vitrine não é a que eu queria.', quando: 'há 1 dia' },
    ] },
  ],
  comunicados: [{ id: 'co1', titulo: 'Coleções liberadas', texto: 'Agora dá para criar coleções com link próprio.', quando: 'há 3 dias' }],
  administradores: [
    { id: 'ad1', nome: 'Rita Campos', email: 'rita@exemplo.com', papel: 'Administrador', bloqueado: false },
    { id: 'ad2', nome: 'Tomás Vieira', email: 'tomas@exemplo.com', papel: 'Suporte', bloqueado: false },
  ],
  clientes: [
    { id: 'co1', nome: 'Marina Alves', email: 'marina@exemplo.com', cidade: 'Vila Serena', bloqueado: false },
    { id: 'co2', nome: 'Igor Nunes', email: 'igor@exemplo.com', cidade: 'Vila Serena', bloqueado: false },
    { id: 'co3', nome: 'Joana Melo', email: 'joana@exemplo.com', cidade: 'Porto Claro', bloqueado: false },
  ],
  sessoes: [
    { id: 's1', usuario: 'Rita Campos', aparelho: 'Computador, Firefox', quando: 'Agora' },
    { id: 's2', usuario: 'Helena Prado', aparelho: 'Celular, Chrome', quando: 'há 1 hora' },
    { id: 's3', usuario: 'Bianca Lopes', aparelho: 'Computador, Chrome', quando: 'há 1 dia' },
  ],
  configuracoes: {
    nome: 'Konki', corPrincipal: '#2b3fd1', emailRemetente: 'avisos@konki.example', emailSuporte: 'suporte@konki.example',
    termos: 'Texto de exemplo. A plataforma mostra os produtos; a compra é combinada direto com a loja, que responde pelos preços e pela disponibilidade.',
    privacidade: 'Texto de exemplo. Aqui explicaremos quais dados guardamos, por quanto tempo e como pedir a exclusão.',
    diasTolerancia: 7, diasNovidade: 15, aprovarProdutos: false, avaliacoes: true, contaCliente: true,
    avisoVencimento: true, avisoLimite: true, avisoReprovacao: true, avisoPlano: true,
  },
}
