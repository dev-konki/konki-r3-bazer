// Package server define as rotas HTTP da API.
package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/avisos"
	"konkilojaslocais/backend/internal/banners"
	"konkilojaslocais/backend/internal/campanhas"
	"konkilojaslocais/backend/internal/catalogo"
	"konkilojaslocais/backend/internal/clientes"
	"konkilojaslocais/backend/internal/colecoes"
	"konkilojaslocais/backend/internal/configuracoes"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/cupons"
	"konkilojaslocais/backend/internal/descontos"
	"konkilojaslocais/backend/internal/empresas"
	"konkilojaslocais/backend/internal/estatisticas"
	"konkilojaslocais/backend/internal/faturas"
	"konkilojaslocais/backend/internal/imagens"
	"konkilojaslocais/backend/internal/licencas"
	"konkilojaslocais/backend/internal/moderacao"
	"konkilojaslocais/backend/internal/pagamentos"
	"konkilojaslocais/backend/internal/planos"
	"konkilojaslocais/backend/internal/produtos"
	"konkilojaslocais/backend/internal/promocoes"
	"konkilojaslocais/backend/internal/registros"
	"konkilojaslocais/backend/internal/vitrine"
)

// Pinger é atendido por *pgxpool.Pool.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Verificador confere um token de acesso e devolve de quem ele é.
type Verificador interface {
	Verificar(ctx context.Context, token string) (contas.Identidade, error)
}

// Convidador cria a conta no provedor de login e envia o e-mail para a pessoa criar a senha.
type Convidador interface {
	Convidar(ctx context.Context, id, nome, email string) (contas.Identidade, error)
}

type Servidor struct {
	DB            Pinger
	Contas        *contas.Contas
	Catalogo      *catalogo.Catalogo
	Planos        *planos.Planos
	Empresas      *empresas.Empresas
	Estatisticas  *estatisticas.Estatisticas
	Licencas      *licencas.Licencas
	Faturas       *faturas.Faturas
	Pagamentos    *pagamentos.Pagamentos
	Imagens       *imagens.Imagens
	Produtos      *produtos.Produtos
	Vitrine       *vitrine.Vitrine
	Promocoes     *promocoes.Promocoes
	Descontos     *descontos.Descontos
	Cupons        *cupons.Cupons
	Campanhas     *campanhas.Campanhas
	Banners       *banners.Banners
	Colecoes      *colecoes.Colecoes
	Avisos        *avisos.Avisos
	Clientes      *clientes.Clientes
	Configuracoes *configuracoes.Configuracoes
	Auditoria     *auditoria.Consulta
	Registros     *registros.Registros
	Moderacao     *moderacao.Moderacao
	Tokens        Verificador
	Convidador    Convidador
	Excluidor     contas.Excluidor
	ChaveDoSite   string // vazia, ninguém grava registros de acesso
}

func (s *Servidor) Rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health(s.DB))
	mux.HandleFunc("POST /registros", s.gravarRegistros)
	mux.HandleFunc("POST /pagamentos/avisos/{gateway}", s.avisoDePagamento)

	mux.HandleFunc("GET /vitrine/plataforma", publica(s.plataformaNaVitrine))
	mux.HandleFunc("GET /vitrine/inicio", publica(s.inicioDaVitrine))
	mux.HandleFunc("GET /vitrine/produtos", publica(s.buscarNaVitrine))
	mux.HandleFunc("GET /vitrine/filtros", publica(s.filtrosDaVitrine))
	mux.HandleFunc("GET /vitrine/lojas", publica(s.lojasNaVitrine))
	mux.HandleFunc("GET /vitrine/lojas/{loja}", publica(s.lojaNaVitrine))
	mux.HandleFunc("GET /vitrine/lojas/{loja}/produtos", publica(s.produtosNaVitrine))
	mux.HandleFunc("GET /vitrine/lojas/{loja}/produtos/{produto}", publica(s.produtoNaVitrine))
	mux.HandleFunc("GET /vitrine/lojas/{loja}/produtos/{produto}/cupom", publica(s.cupomNaVitrine))
	mux.HandleFunc("GET /vitrine/lojas/{loja}/campanhas/{campanha}", publica(s.campanhaNaVitrine))
	mux.HandleFunc("GET /vitrine/lojas/{loja}/colecoes/{colecao}", publica(s.colecaoNaVitrine))
	mux.HandleFunc("POST /vitrine/lojas/{loja}/acessos", s.contarAcesso)
	mux.HandleFunc("POST /vitrine/denuncias", s.denunciar)
	mux.HandleFunc("GET /vitrine/campanhas", publica(s.campanhasNaVitrine))
	mux.HandleFunc("GET /vitrine/campanhas/{campanha}", publica(s.campanhaNaVitrine))

	mux.HandleFunc("POST /cliente/entrada", s.comToken(s.entrarComoCliente))
	mux.HandleFunc("GET /cliente", s.doCliente(s.verCliente))
	mux.HandleFunc("PUT /cliente/termos", s.doCliente(s.aceitarComoCliente))
	mux.HandleFunc("DELETE /cliente", s.doCliente(s.excluirContaDeCliente))
	mux.HandleFunc("GET /cliente/favoritos", s.doCliente(s.favoritos))
	mux.HandleFunc("GET /cliente/favoritos/chaves", s.doCliente(s.chavesFavoritas))
	mux.HandleFunc("PUT /cliente/favoritos/produtos/{loja}/{produto}", s.doClienteComTermos(s.salvarProduto))
	mux.HandleFunc("DELETE /cliente/favoritos/produtos/{loja}/{produto}", s.doCliente(s.esquecerProduto))
	mux.HandleFunc("PUT /cliente/favoritos/lojas/{loja}", s.doClienteComTermos(s.salvarLoja))
	mux.HandleFunc("DELETE /cliente/favoritos/lojas/{loja}", s.doCliente(s.esquecerLoja))
	mux.HandleFunc("DELETE /admin/clientes/{id}", s.naPlataforma(s.excluirCliente))
	mux.HandleFunc("GET /admin/clientes", s.naPlataforma(s.listarClientes))
	mux.HandleFunc("PATCH /admin/clientes/{id}", s.naPlataforma(s.bloquearCliente))

	mux.HandleFunc("GET /eu", s.autenticado(s.eu))
	mux.HandleFunc("PUT /eu/termos", s.autenticado(s.aceitarComoLojista))
	equipe := func(metodo, resto string, fn comLoja) {
		mux.HandleFunc(metodo+" /lojas/{loja}/equipe"+resto, s.naLoja(contas.GerenciarEquipe, fn))
	}
	equipe("GET", "", s.listarEquipe)
	equipe("POST", "", s.convidar)
	equipe("PATCH", "/{usuario}", s.mudarMembro)
	equipe("DELETE", "/{usuario}", s.removerMembro)
	equipe("POST", "/{usuario}/convite", s.reenviarConvite)

	mux.HandleFunc("GET /admin/categorias", s.naPlataforma(s.listarCategorias))
	mux.HandleFunc("POST /admin/categorias", s.naPlataforma(s.criarCategoria))
	mux.HandleFunc("PUT /admin/categorias/ordem", s.naPlataforma(s.ordenarCategorias))
	mux.HandleFunc("PATCH /admin/categorias/{id}", s.naPlataforma(s.mudarCategoria))
	mux.HandleFunc("DELETE /admin/categorias/{id}", s.naPlataforma(s.excluirCategoria))
	mux.HandleFunc("POST /admin/categorias/{id}/subcategorias", s.naPlataforma(s.criarSubcategoria))
	mux.HandleFunc("PATCH /admin/subcategorias/{id}", s.naPlataforma(s.mudarSubcategoria))
	mux.HandleFunc("DELETE /admin/subcategorias/{id}", s.naPlataforma(s.excluirSubcategoria))

	mux.HandleFunc("GET /admin/planos", s.naPlataforma(s.listarPlanos))
	mux.HandleFunc("POST /admin/planos", s.naPlataforma(s.criarPlano))
	mux.HandleFunc("PATCH /admin/planos/{id}", s.naPlataforma(s.mudarPlano))

	mux.HandleFunc("GET /admin/empresas", s.naPlataforma(s.listarEmpresas))
	mux.HandleFunc("DELETE /admin/empresas/{id}", s.naPlataforma(s.excluirEmpresa))
	mux.HandleFunc("GET /admin/empresas/{id}/copia", s.naPlataforma(s.copiarEmpresa))
	mux.HandleFunc("GET /admin/lojistas", s.naPlataforma(s.listarLojistas))
	mux.HandleFunc("DELETE /admin/lojistas/{id}", s.naPlataforma(s.excluirLojista))
	mux.HandleFunc("PUT /admin/empresas/{id}/dono", s.naPlataforma(s.trocarDono))
	mux.HandleFunc("POST /admin/empresas/{id}/convite", s.naPlataforma(s.reenviarConviteDono))
	mux.HandleFunc("GET /admin/lojas", s.naPlataforma(s.listarLojas))
	mux.HandleFunc("POST /admin/lojas", s.naPlataforma(s.criarLoja))
	mux.HandleFunc("GET /admin/lojas/{id}", s.naPlataforma(s.verLoja))
	mux.HandleFunc("PATCH /admin/lojas/{id}", s.naPlataforma(s.mudarLoja))

	mux.HandleFunc("GET /admin/licencas", s.naPlataforma(s.listarLicencas))
	mux.HandleFunc("PATCH /admin/licencas/{id}", s.naPlataforma(s.mudarLicenca))
	mux.HandleFunc("DELETE /admin/licencas/{id}", s.naPlataforma(s.desfazerLicenca))
	mux.HandleFunc("GET /admin/lojas/{id}/licencas", s.naPlataforma(s.historicoLicencas))
	mux.HandleFunc("POST /admin/lojas/{id}/licencas", s.naPlataforma(s.contratarLicenca))
	mux.HandleFunc("GET /admin/faturas", s.naPlataforma(s.listarFaturas))
	mux.HandleFunc("POST /admin/faturas", s.naPlataforma(s.emitirFatura))
	mux.HandleFunc("PATCH /admin/faturas/{id}", s.naPlataforma(s.mudarFatura))
	mux.HandleFunc("POST /admin/faturas/{id}/pagamento", s.naPlataforma(s.pagarFatura))
	mux.HandleFunc("POST /admin/faturas/{id}/cancelamento", s.naPlataforma(s.cancelarFatura))
	mux.HandleFunc("GET /admin/pagamentos", s.naPlataforma(s.verPagamentoOnline))
	mux.HandleFunc("GET /admin/pagamentos/pendencias", s.naPlataforma(s.listarPendencias))
	mux.HandleFunc("POST /admin/pagamentos/pendencias/{id}/resolucao", s.naPlataforma(s.resolverPendencia))

	mux.HandleFunc("GET /lojas/{loja}/estatisticas", s.naLoja(contas.VerRelatorios, s.verEstatisticas))
	mux.HandleFunc("GET /lojas/{loja}/avisos", s.naLoja("", s.verAvisos))
	mux.HandleFunc("GET /eu/lojas", s.comTermos(s.minhasLojas))
	mux.HandleFunc("GET /lojas/{loja}/licencas", s.naLoja(contas.EditarLoja, s.licencasDaLoja))
	mux.HandleFunc("GET /lojas/{loja}/faturas", s.naLoja(contas.EditarLoja, s.faturasDaLoja))
	mux.HandleFunc("POST /lojas/{loja}/faturas/{id}/pagamento", s.naLoja(contas.EditarLoja, s.abrirPagamento))
	mux.HandleFunc("POST /lojas/{loja}/faturas/{id}/conferencia", s.naLoja(contas.EditarLoja, s.conferirPagamento))
	mux.HandleFunc("GET /lojas/{loja}/dados", s.naLoja(contas.EditarLoja, s.verDados))
	mux.HandleFunc("PUT /lojas/{loja}/dados", s.naLoja(contas.EditarLoja, s.mudarDados))
	mux.HandleFunc("PUT /lojas/{loja}/exibicao", s.naLoja(contas.EditarLoja, s.mudarExibicao))
	mux.HandleFunc("PUT /lojas/{loja}/logo", s.naLoja(contas.EditarLoja, s.enviarLogo))
	mux.HandleFunc("DELETE /lojas/{loja}/logo", s.naLoja(contas.EditarLoja, s.tirarLogo))
	mux.HandleFunc("GET /imagens/{caminho...}", s.verImagem)

	mux.HandleFunc("GET /admin/configuracoes", s.naPlataforma(s.verConfiguracoes))
	mux.HandleFunc("GET /admin/configuracoes/empresa", s.naPlataforma(s.verEmpresaDoSite))
	mux.HandleFunc("PUT /admin/configuracoes/empresa", s.naPlataforma(s.mudarEmpresaDoSite))
	mux.HandleFunc("GET /admin/configuracoes/cobranca", s.naPlataforma(s.verCobranca))
	mux.HandleFunc("PUT /admin/configuracoes/cobranca", s.naPlataforma(s.mudarCobranca))
	mux.HandleFunc("GET /admin/auditoria", s.naPlataforma(s.verAuditoria))
	mux.HandleFunc("GET /admin/relatorios", s.naPlataforma(s.verRelatorios))
	mux.HandleFunc("PUT /admin/configuracoes", s.naPlataforma(s.mudarConfiguracoes))
	mux.HandleFunc("GET /admin/tags", s.naPlataforma(s.listarTags))
	mux.HandleFunc("PUT /admin/tags", s.naPlataforma(s.sugerirTag))
	mux.HandleFunc("DELETE /admin/tags/{chave}", s.naPlataforma(s.esquecerTag))
	mux.HandleFunc("POST /lojas/{loja}/fotos", s.naLoja(contas.EditarLoja, s.enviarFotoDaLoja))
	mux.HandleFunc("PUT /lojas/{loja}/fotos", s.naLoja(contas.EditarLoja, s.ordenarFotosDaLoja))
	mux.HandleFunc("DELETE /lojas/{loja}/fotos/{foto}", s.naLoja(contas.EditarLoja, s.tirarFotoDaLoja))
	mux.HandleFunc("GET /categorias", s.autenticado(s.categoriasParaLojas))
	mux.HandleFunc("GET /lojas/{loja}/tags", s.naLoja(contas.EditarProdutos, s.tagsDaLoja))
	mux.HandleFunc("GET /lojas/{loja}/produtos", s.naLoja(contas.EditarProdutos, s.listarProdutos))
	mux.HandleFunc("POST /lojas/{loja}/produtos", s.naLoja(contas.EditarProdutos, s.criarProduto))
	mux.HandleFunc("GET /lojas/{loja}/produtos/{id}", s.naLoja(contas.EditarProdutos, s.verProduto))
	mux.HandleFunc("PUT /lojas/{loja}/produtos/{id}", s.naLoja(contas.EditarProdutos, s.mudarProduto))
	mux.HandleFunc("DELETE /lojas/{loja}/produtos/{id}", s.naLoja(contas.EditarProdutos, s.excluirProduto))
	mux.HandleFunc("POST /lojas/{loja}/vitrine/publicar", s.naLoja(contas.PublicarProdutos, s.publicarProdutos))
	mux.HandleFunc("GET /lojas/{loja}/vitrine/revisao", s.naLoja(contas.PublicarProdutos, s.verRevisao))
	mux.HandleFunc("PUT /lojas/{loja}/vitrine/revisao", s.naLoja(contas.PublicarProdutos, s.escolherQuemFica))
	mux.HandleFunc("POST /lojas/{loja}/vitrine/tirar", s.naLoja(contas.PublicarProdutos, s.tirarDaVitrine))
	mux.HandleFunc("POST /lojas/{loja}/produtos/{id}/fotos", s.naLoja(contas.EditarProdutos, s.enviarFoto))
	mux.HandleFunc("PUT /lojas/{loja}/produtos/{id}/fotos", s.naLoja(contas.EditarProdutos, s.arrumarFotos))
	mux.HandleFunc("DELETE /lojas/{loja}/produtos/{id}/fotos/{foto}", s.naLoja(contas.EditarProdutos, s.tirarFoto))
	promocoes := func(metodo, resto string, fn comLoja) {
		mux.HandleFunc(metodo+" /lojas/{loja}/promocoes"+resto, s.naLoja(contas.GerenciarDescontos, fn))
	}
	promocoes("GET", "", s.listarPromocoes)
	promocoes("POST", "", s.criarPromocao)
	promocoes("PUT", "/{id}", s.mudarPromocao)
	promocoes("PATCH", "/{id}", s.ligarPromocao)
	promocoes("DELETE", "/{id}", s.excluirPromocao)
	mux.HandleFunc("GET /lojas/{loja}/descontos/categorias", s.naLoja(contas.GerenciarDescontos, s.categoriasParaDesconto))
	mux.HandleFunc("GET /lojas/{loja}/descontos/produtos", s.naLoja(contas.GerenciarDescontos, s.produtosParaDesconto))

	mux.HandleFunc("GET /lojas/{loja}/cupons", s.naLoja("", s.listarCupons))
	mux.HandleFunc("POST /lojas/{loja}/cupons/conferir", s.naLoja("", s.conferirCupom))
	mux.HandleFunc("POST /lojas/{loja}/cupons/usos", s.naLoja("", s.usarCupom))
	mux.HandleFunc("PUT /lojas/{loja}/cupons/{id}/resposta", s.naLoja(contas.GerenciarDescontos, s.responderCupom))
	mux.HandleFunc("GET /admin/cupons", s.naPlataforma(s.cuponsDaPlataforma))
	mux.HandleFunc("GET /admin/descontos", s.naPlataforma(s.descontosDasLojas))
	s.nasDuas(mux, "POST", "/cupons", contas.GerenciarDescontos, s.criarCupom)
	s.nasDuas(mux, "PUT", "/cupons/{id}", contas.GerenciarDescontos, s.mudarCupom)
	s.nasDuas(mux, "PATCH", "/cupons/{id}", contas.GerenciarDescontos, s.ligarCupom)
	s.nasDuas(mux, "DELETE", "/cupons/{id}", contas.GerenciarDescontos, s.excluirCupom)

	mux.HandleFunc("GET /lojas/{loja}/campanhas", s.naLoja(contas.PublicarProdutos, s.listarCampanhas))
	mux.HandleFunc("GET /lojas/{loja}/campanhas/produtos", s.naLoja(contas.PublicarProdutos, s.produtosParaDesconto))
	mux.HandleFunc("PUT /lojas/{loja}/campanhas/{id}/produtos", s.naLoja(contas.PublicarProdutos, s.indicarProdutos))
	mux.HandleFunc("GET /admin/campanhas", s.naPlataforma(s.consultarCampanhas))
	s.nasDuas(mux, "POST", "/campanhas", contas.PublicarProdutos, s.criarCampanha)
	s.nasDuas(mux, "PUT", "/campanhas/{id}", contas.PublicarProdutos, s.mudarCampanha)
	s.nasDuas(mux, "PATCH", "/campanhas/{id}", contas.PublicarProdutos, s.ligarCampanha)
	s.nasDuas(mux, "DELETE", "/campanhas/{id}", contas.PublicarProdutos, s.excluirCampanha)

	colecoes := func(metodo, resto string, fn comLoja) {
		mux.HandleFunc(metodo+" /lojas/{loja}/colecoes"+resto, s.naLoja(contas.EditarProdutos, fn))
	}
	colecoes("GET", "", s.listarColecoes)
	colecoes("GET", "/produtos", s.produtosParaDesconto)
	colecoes("POST", "", s.criarColecao)
	colecoes("PUT", "/{id}", s.mudarColecao)
	colecoes("PATCH", "/{id}", s.mostrarColecao)
	colecoes("DELETE", "/{id}", s.excluirColecao)

	banners := func(metodo, resto string, fn comLoja) {
		mux.HandleFunc(metodo+" /lojas/{loja}/banners"+resto, s.naLoja(contas.EditarLoja, fn))
	}
	banners("GET", "", s.listarBanners)
	banners("POST", "", s.criarBanner)
	banners("PUT", "/{id}", s.mudarBanner)
	banners("PATCH", "/{id}", s.mostrarBanner)
	banners("DELETE", "/{id}", s.excluirBanner)
	banners("PUT", "/{id}/imagem", s.enviarImagemDoBanner)
	banners("DELETE", "/{id}/imagem", s.tirarImagemDoBanner)

	mux.HandleFunc("GET /moderacao/contagens", s.naModeracao(s.contarCasos))
	mux.HandleFunc("GET /moderacao/casos/{id}/colegas", s.naModeracao(s.listarColegas))
	mux.HandleFunc("GET /moderacao/casos", s.naModeracao(s.listarCasos))
	mux.HandleFunc("POST /moderacao/casos", s.naModeracao(s.abrirCaso))
	mux.HandleFunc("GET /moderacao/casos/{id}", s.naModeracao(s.verCaso))
	mux.HandleFunc("POST /moderacao/casos/{id}/acoes", s.naModeracao(s.agirNoCaso))
	mux.HandleFunc("GET /moderacao/produtos", s.naModeracao(s.produtosParaConferir))
	mux.HandleFunc("POST /moderacao/produtos/conferidos", s.naModeracao(s.conferirProdutos))
	mux.HandleFunc("GET /admin/moderadores", s.naPlataforma(s.listarModeradores))
	mux.HandleFunc("POST /admin/moderadores", s.naPlataforma(s.adicionarModerador))
	mux.HandleFunc("DELETE /admin/moderadores/{id}", s.naPlataforma(s.removerModerador))
	mux.HandleFunc("POST /admin/moderadores/{id}/convite", s.naPlataforma(s.reenviarConviteModerador))
	// Cada pessoa vê só o que as permissões dela deixam resolver.
	mux.HandleFunc("GET /lojas/{loja}/moderacao", s.naLoja("", s.casosDaLoja))
	mux.HandleFunc("POST /lojas/{loja}/moderacao/{id}/resposta", s.naLoja("", s.responderCaso))
	return mux
}

func health(db Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			slog.Error("health: banco indisponível", "error", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "error", "database": "down"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "database": "up"})
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("escrever resposta", "error", err)
	}
}
