-- +goose Up
-- Quantos cupons próprios a loja pode ter, sem contar os encerrados. Zero: o plano não inclui cupons, nem os da plataforma.
ALTER TABLE planos ADD COLUMN limite_cupons integer NOT NULL DEFAULT 0 CHECK (limite_cupons >= 0);
-- Falso faz o produto recusar todo cupom. Não afeta as promoções.
ALTER TABLE produtos ADD COLUMN aceita_cupom boolean NOT NULL DEFAULT true;

CREATE TABLE cupons (
    id                uuid PRIMARY KEY DEFAULT uuidv7(),
    -- Nula nos cupons da plataforma, que valem nas lojas que aceitarem.
    loja_id           uuid REFERENCES lojas (id) ON DELETE CASCADE,
    codigo            text NOT NULL CHECK (codigo ~ '^[A-Z0-9]{3,20}$'),
    tipo              text NOT NULL CHECK (tipo IN ('percentual', 'valor')),
    -- Porcentagem inteira, ou centavos.
    quanto            bigint NOT NULL CHECK (quanto > 0 AND (tipo = 'valor' OR quanto < 100)),
    alcance           text NOT NULL CHECK (alcance IN ('loja', 'categorias', 'produtos')),
    minimo_centavos   bigint CHECK (minimo_centavos > 0),
    limite_usos       integer CHECK (limite_usos > 0),
    limite_por_pessoa integer CHECK (limite_por_pessoa > 0),
    publico           boolean NOT NULL,
    com_promocao      boolean NOT NULL,
    -- Os dois dias estão incluídos.
    inicio            date NOT NULL,
    fim               date NOT NULL CHECK (fim >= inicio),
    ativa             boolean NOT NULL DEFAULT true,
    -- Da última mudança que pede uma nova resposta das lojas. Só nos da plataforma.
    condicoes_em      timestamptz NOT NULL DEFAULT now(),
    criado_em         timestamptz NOT NULL DEFAULT now(),
    atualizado_em     timestamptz NOT NULL DEFAULT now(),
    -- O desconto em reais nunca passa do valor da compra.
    CHECK (tipo = 'percentual' OR COALESCE(minimo_centavos, 0) > quanto),
    CHECK (loja_id IS NOT NULL OR alcance <> 'produtos'),
    UNIQUE NULLS NOT DISTINCT (loja_id, codigo)
);
CREATE INDEX cupons_codigo ON cupons (codigo);
CREATE TRIGGER cupons_atualizado_em BEFORE UPDATE ON cupons FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();

-- Como nas promoções: só a tabela do alcance escolhido é usada.
CREATE TABLE cupom_categorias (
    cupom_id     uuid NOT NULL REFERENCES cupons (id) ON DELETE CASCADE,
    categoria_id uuid NOT NULL REFERENCES categorias (id) ON DELETE CASCADE,
    PRIMARY KEY (cupom_id, categoria_id)
);
CREATE INDEX cupom_categorias_categoria_id ON cupom_categorias (categoria_id);
CREATE TABLE cupom_subcategorias (
    cupom_id        uuid NOT NULL REFERENCES cupons (id) ON DELETE CASCADE,
    subcategoria_id uuid NOT NULL REFERENCES subcategorias (id) ON DELETE CASCADE,
    PRIMARY KEY (cupom_id, subcategoria_id)
);
CREATE INDEX cupom_subcategorias_subcategoria_id ON cupom_subcategorias (subcategoria_id);
CREATE TABLE cupom_produtos (
    cupom_id   uuid NOT NULL REFERENCES cupons (id) ON DELETE CASCADE,
    produto_id uuid NOT NULL REFERENCES produtos (id) ON DELETE CASCADE,
    PRIMARY KEY (cupom_id, produto_id)
);
CREATE INDEX cupom_produtos_produto_id ON cupom_produtos (produto_id);

-- A resposta de cada loja a um cupom da plataforma. Sem linha, ela ainda não respondeu.
CREATE TABLE cupom_lojas (
    cupom_id      uuid NOT NULL REFERENCES cupons (id) ON DELETE CASCADE,
    loja_id       uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    aceita        boolean NOT NULL,
    respondido_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (cupom_id, loja_id)
);
CREATE INDEX cupom_lojas_loja_id ON cupom_lojas (loja_id);

CREATE TABLE cupom_usos (
    id                uuid PRIMARY KEY DEFAULT uuidv7(),
    cupom_id          uuid NOT NULL REFERENCES cupons (id) ON DELETE CASCADE,
    loja_id           uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    valor_centavos    bigint NOT NULL CHECK (valor_centavos > 0),
    desconto_centavos bigint NOT NULL CHECK (desconto_centavos >= 0),
    -- Dado pessoal: só nos cupons com limite por pessoa, e apagado quando o cupom vence. Só números, com DDD.
    telefone          text,
    criado_em         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX cupom_usos_cupom_id ON cupom_usos (cupom_id, loja_id);
CREATE INDEX cupom_usos_loja_id ON cupom_usos (loja_id);

-- Nulo sem licença. Zero se o plano não inclui cupons.
CREATE FUNCTION limite_de_cupons(loja uuid) RETURNS integer LANGUAGE sql STABLE RETURN (
    SELECT pl.limite_cupons FROM licencas li JOIN planos pl ON pl.id = li.plano_id
    WHERE li.loja_id = loja AND (now() AT TIME ZONE 'America/Sao_Paulo')::date BETWEEN li.inicio AND li.fim + li.dias_tolerancia
    ORDER BY li.inicio DESC LIMIT 1);

-- Os usos somam todas as lojas.
CREATE FUNCTION situacao_do_cupom(c cupons) RETURNS text LANGUAGE sql STABLE RETURN (
    CASE
        WHEN c.fim < (now() AT TIME ZONE 'America/Sao_Paulo')::date THEN 'encerrado'
        WHEN NOT c.ativa THEN 'pausado'
        WHEN c.limite_usos <= (SELECT count(*) FROM cupom_usos u WHERE u.cupom_id = c.id) THEN 'esgotado'
        WHEN c.inicio > (now() AT TIME ZONE 'America/Sao_Paulo')::date THEN 'agendado'
        ELSE 'valendo'
    END);

-- Os cupons de cada loja: os dela e os da plataforma que ela aceita, valendo ou não.
CREATE VIEW cupons_das_lojas AS
SELECT id AS cupom_id, loja_id FROM cupons WHERE loja_id IS NOT NULL
UNION ALL
SELECT cupom_id, loja_id FROM cupom_lojas WHERE aceita;

CREATE VIEW cupons_valendo AS
SELECT x.cupom_id, x.loja_id FROM cupons_das_lojas x JOIN cupons c ON c.id = x.cupom_id
WHERE situacao_do_cupom(c) = 'valendo' AND limite_de_cupons(x.loja_id) > 0;

-- Os produtos que cada cupom alcança em cada loja, sem olhar a promoção.
CREATE VIEW produtos_do_cupom AS
SELECT c.id AS cupom_id, p.id AS produto_id, p.loja_id, p.aceita_cupom
FROM cupons c
JOIN cupons_das_lojas x ON x.cupom_id = c.id
JOIN produtos p ON p.loja_id = x.loja_id
WHERE c.alcance = 'loja'
   OR (c.alcance = 'produtos' AND EXISTS (
        SELECT 1 FROM cupom_produtos y WHERE y.cupom_id = c.id AND y.produto_id = p.id))
   OR (c.alcance = 'categorias' AND (
        EXISTS (SELECT 1 FROM cupom_subcategorias y WHERE y.cupom_id = c.id AND y.subcategoria_id = p.subcategoria_id)
        OR EXISTS (SELECT 1 FROM cupom_categorias y JOIN subcategorias s ON s.categoria_id = y.categoria_id
            WHERE y.cupom_id = c.id AND s.id = p.subcategoria_id)));

-- +goose Down
DROP VIEW produtos_do_cupom;
DROP VIEW cupons_valendo;
DROP VIEW cupons_das_lojas;
DROP FUNCTION situacao_do_cupom;
DROP FUNCTION limite_de_cupons;
DROP TABLE cupom_usos;
DROP TABLE cupom_lojas;
DROP TABLE cupom_produtos;
DROP TABLE cupom_subcategorias;
DROP TABLE cupom_categorias;
DROP TABLE cupons;
ALTER TABLE produtos DROP COLUMN aceita_cupom;
ALTER TABLE planos DROP COLUMN limite_cupons;
