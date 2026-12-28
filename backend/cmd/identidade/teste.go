package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"

	"konkilojaslocais/backend/internal/config"
	"konkilojaslocais/backend/internal/contas"
	"konkilojaslocais/backend/internal/imagens"
	"konkilojaslocais/backend/internal/zitadel"
)

const senhaDeTeste = "Konki-dev-2026"

// Ids fixos: recriar só o banco, ou só o Zitadel, não separa as contas.
var pessoas = []struct {
	id, nome, email string
	admin, modera   bool
}{
	{"01900000-0000-7000-8000-000000000001", "Rita Campos", "rita@exemplo.com", true, false},
	{"01900000-0000-7000-8000-000000000002", "Helena Prado", "helena@exemplo.com", true, false},
	{"01900000-0000-7000-8000-000000000003", "Otávio Reis", "otavio@exemplo.com", false, false},
	{"01900000-0000-7000-8000-000000000004", "Davi Rocha", "davi@exemplo.com", false, false},
	{"01900000-0000-7000-8000-000000000005", "Noa Martins", "noa@exemplo.com", false, true},
}

// As lojas têm o mesmo slug das fictícias do protótipo, que ainda preenchem as telas.
const lojasDeTeste = `
	INSERT INTO planos (nome, limite_produtos, limite_usuarios, limite_promocoes, limite_cupons, limite_campanhas, limite_colecoes, limite_banners, preco_centavos, periodo_meses) VALUES
		('Arara', 5, 2, 1, 0, 1, 2, 0, 4990, 1), ('Vitrine', 50, 5, 5, 5, 5, 10, 3, 9990, 1), ('Galeria', 300, 15, 30, 30, 30, 50, 6, 24990, 1)
	ON CONFLICT DO NOTHING;

	WITH c (nome, slug, ordem, subcategorias) AS (VALUES
		('Feminino', 'feminino', 1, ARRAY['Vestidos', 'Blusas', 'Saias']),
		('Masculino', 'masculino', 2, ARRAY['Camisetas', 'Camisas']),
		('Infantil', 'infantil', 3, ARRAY['Meninas', 'Meninos']),
		('Acessórios', 'acessorios', 4, ARRAY['Bolsas'])
	), novas AS (
		INSERT INTO categorias (nome, slug, ordem)
		SELECT nome, slug, ordem FROM c WHERE NOT EXISTS (SELECT 1 FROM categorias)
		RETURNING id, slug
	)
	INSERT INTO subcategorias (categoria_id, nome, slug, ordem)
	SELECT novas.id, s.nome, lower(s.nome), s.ordem
	FROM novas JOIN c USING (slug), unnest(c.subcategorias) WITH ORDINALITY s (nome, ordem);

	UPDATE configuracoes SET cidade = 'Vila Serena', uf = 'SP' WHERE cidade = '';

	INSERT INTO empresas (id, nome, owner_id) VALUES
		('01900000-0000-7000-8000-0000000000e1', 'Grupo Horizonte', '01900000-0000-7000-8000-000000000002'),
		('01900000-0000-7000-8000-0000000000e2', 'Alfaia Confecções', '01900000-0000-7000-8000-000000000003')
	ON CONFLICT DO NOTHING;

	INSERT INTO lojas (id, empresa_id, nome, slug, whatsapp) VALUES
		('01900000-0000-7000-8000-0000000000a1', '01900000-0000-7000-8000-0000000000e1', 'Ateliê Aurora', 'atelie-aurora', '5500900000001'),
		('01900000-0000-7000-8000-0000000000a2', '01900000-0000-7000-8000-0000000000e1', 'Trilho Street', 'trilho-street', '5500900000002'),
		('01900000-0000-7000-8000-0000000000a3', '01900000-0000-7000-8000-0000000000e1', 'Primeiro Passo', 'primeiro-passo', '5500900000003'),
		('01900000-0000-7000-8000-0000000000a4', '01900000-0000-7000-8000-0000000000e2', 'Alfaia', 'alfaia', '5500900000004')
	ON CONFLICT DO NOTHING;

	INSERT INTO licencas (loja_id, plano_id, preco_centavos, periodo_meses, inicio, fim)
	SELECT l.id, p.id, p.preco_centavos, p.periodo_meses, current_date - 30, current_date + 335
	FROM lojas l JOIN planos p ON p.nome = CASE WHEN l.slug IN ('trilho-street', 'alfaia') THEN 'Vitrine' ELSE 'Arara' END
	WHERE l.slug IN ('atelie-aurora', 'trilho-street', 'primeiro-passo', 'alfaia')
	  AND NOT EXISTS (SELECT 1 FROM licencas x WHERE x.loja_id = l.id);

	INSERT INTO loja_usuarios (loja_id, usuario_id, cargo, permissoes) VALUES
		('01900000-0000-7000-8000-0000000000a2', '01900000-0000-7000-8000-000000000004', 'Editor de catálogo', '{produtos.editar,produtos.publicar}')
	ON CONFLICT DO NOTHING;`

func dadosDeTeste(ctx context.Context, db *pgxpool.Pool, z *zitadel.Cliente) error {
	// As senhas são públicas, então isto nunca pode rodar fora da máquina de quem desenvolve.
	if u, err := url.Parse(z.Issuer); err != nil || u.Hostname() != "localhost" {
		return errors.New("dados de teste só com o Zitadel em localhost")
	}
	for _, p := range pessoas {
		if _, err := db.Exec(ctx, `
			INSERT INTO usuarios (id, nome, email, admin_plataforma, moderador, primeiro_acesso_em) VALUES ($1, $2, $3, $4, $5, now())
			ON CONFLICT DO NOTHING`, p.id, p.nome, p.email, p.admin, p.modera); err != nil {
			return err
		}
		identidade, err := z.Criar(ctx, p.id, p.nome, p.email, senhaDeTeste)
		if err != nil {
			return err
		}
		if err := contas.Novas(db).Vincular(ctx, p.id, identidade); err != nil {
			return err
		}
	}
	// O cliente só passa a existir no nosso banco quando entra no site.
	deClientes := *z
	deClientes.OrgID = orgClientes
	if _, err := deClientes.Criar(ctx, "01900000-0000-7000-8000-0000000000c1", "Carla Dias", "carla@exemplo.com", senhaDeTeste); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, lojasDeTeste); err != nil {
		return err
	}
	arm, err := config.LoadArmazem()
	if err != nil {
		return err
	}
	armazem, err := imagens.NovoS3(arm.URL, arm.Chave, arm.Segredo, arm.Balde)
	if err != nil {
		return err
	}
	if err := produtosDeTeste(ctx, db, imagens.Novas(armazem)); err != nil {
		return err
	}
	fmt.Println("Contas de teste, todas com a senha", senhaDeTeste)
	fmt.Println("  rita@exemplo.com    administra a plataforma")
	fmt.Println("  helena@exemplo.com  administra a plataforma e é dona de três lojas")
	fmt.Println("  otavio@exemplo.com  é dono da Alfaia")
	fmt.Println("  davi@exemplo.com    é da equipe da Trilho Street")
	fmt.Println("  noa@exemplo.com     modera a plataforma")
	fmt.Println("  carla@exemplo.com   é cliente")
	return nil
}
