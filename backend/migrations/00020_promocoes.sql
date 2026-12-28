-- +goose Up
-- Quantas promoções a loja pode ter ao mesmo tempo, sem contar as encerradas. Zero: o plano não as inclui.
ALTER TABLE planos ADD COLUMN limite_promocoes integer NOT NULL DEFAULT 0 CHECK (limite_promocoes >= 0);
-- Falso deixa o produto fora de toda promoção, inclusive as da loja toda.
ALTER TABLE produtos ADD COLUMN aceita_promocao boolean NOT NULL DEFAULT true;

CREATE TABLE promocoes (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    loja_id       uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    nome          text NOT NULL CHECK (nome <> ''),
    tipo          text NOT NULL CHECK (tipo IN ('percentual', 'valor')),
    -- Porcentagem inteira, ou centavos.
    quanto        bigint NOT NULL CHECK (quanto > 0 AND (tipo = 'valor' OR quanto < 100)),
    alcance       text NOT NULL CHECK (alcance IN ('loja', 'categorias', 'produtos')),
    -- Os dois dias estão incluídos.
    inicio        date NOT NULL,
    fim           date NOT NULL CHECK (fim >= inicio),
    ativa         boolean NOT NULL DEFAULT true,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX promocoes_loja_id ON promocoes (loja_id, fim);
CREATE TRIGGER promocoes_atualizado_em BEFORE UPDATE ON promocoes FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();

-- Só a tabela do alcance escolhido é usada. Uma categoria vale com as subcategorias que vier a ter.
CREATE TABLE promocao_categorias (
    promocao_id  uuid NOT NULL REFERENCES promocoes (id) ON DELETE CASCADE,
    categoria_id uuid NOT NULL REFERENCES categorias (id) ON DELETE CASCADE,
    PRIMARY KEY (promocao_id, categoria_id)
);
CREATE INDEX promocao_categorias_categoria_id ON promocao_categorias (categoria_id);
CREATE TABLE promocao_subcategorias (
    promocao_id     uuid NOT NULL REFERENCES promocoes (id) ON DELETE CASCADE,
    subcategoria_id uuid NOT NULL REFERENCES subcategorias (id) ON DELETE CASCADE,
    PRIMARY KEY (promocao_id, subcategoria_id)
);
CREATE INDEX promocao_subcategorias_subcategoria_id ON promocao_subcategorias (subcategoria_id);
CREATE TABLE promocao_produtos (
    promocao_id uuid NOT NULL REFERENCES promocoes (id) ON DELETE CASCADE,
    produto_id  uuid NOT NULL REFERENCES produtos (id) ON DELETE CASCADE,
    PRIMARY KEY (promocao_id, produto_id)
);
CREATE INDEX promocao_produtos_produto_id ON promocao_produtos (produto_id);

-- Nulo quando não sobra preço ou quando, arredondado, ele não muda: nos dois casos o produto fica de fora.
-- +goose StatementBegin
CREATE FUNCTION preco_com_desconto(preco bigint, tipo text, quanto bigint) RETURNS bigint LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE WHEN x > 0 AND x < preco THEN x END
    FROM (SELECT CASE tipo WHEN 'percentual' THEN round(preco * (100 - quanto) / 100.0)::bigint ELSE preco - quanto END AS x) y
$$;
-- +goose StatementEnd

-- Os produtos que cada promoção alcança, valendo ou não, com o preço que teriam.
CREATE VIEW produtos_da_promocao AS
SELECT r.id AS promocao_id, p.id AS produto_id, p.aceita_promocao,
    preco_com_desconto(p.preco_centavos, r.tipo, r.quanto) AS preco_centavos
FROM promocoes r
JOIN produtos p ON p.loja_id = r.loja_id
WHERE r.alcance = 'loja'
   OR (r.alcance = 'produtos' AND EXISTS (
        SELECT 1 FROM promocao_produtos x WHERE x.promocao_id = r.id AND x.produto_id = p.id))
   OR (r.alcance = 'categorias' AND (
        EXISTS (SELECT 1 FROM promocao_subcategorias x WHERE x.promocao_id = r.id AND x.subcategoria_id = p.subcategoria_id)
        OR EXISTS (SELECT 1 FROM promocao_categorias x JOIN subcategorias s ON s.categoria_id = x.categoria_id
            WHERE x.promocao_id = r.id AND s.id = p.subcategoria_id)));

-- O preço de hoje dos produtos em promoção, um por produto. Havendo mais de uma, fica o menor: elas não se somam.
-- Começa e termina sozinho, pela data. Sem promoções no plano, nada vale, e nada é apagado.
CREATE VIEW precos_em_promocao AS
SELECT DISTINCT ON (x.produto_id) x.produto_id, x.preco_centavos, r.fim
FROM produtos_da_promocao x
JOIN promocoes r ON r.id = x.promocao_id
WHERE r.ativa AND x.aceita_promocao AND x.preco_centavos IS NOT NULL
  AND (now() AT TIME ZONE 'America/Sao_Paulo')::date BETWEEN r.inicio AND r.fim
  AND (SELECT pl.limite_promocoes FROM licencas li JOIN planos pl ON pl.id = li.plano_id
       WHERE li.loja_id = r.loja_id AND (now() AT TIME ZONE 'America/Sao_Paulo')::date BETWEEN li.inicio AND li.fim + li.dias_tolerancia
       ORDER BY li.inicio DESC LIMIT 1) > 0
ORDER BY x.produto_id, x.preco_centavos, r.fim DESC;

-- +goose Down
DROP VIEW precos_em_promocao;
DROP VIEW produtos_da_promocao;
DROP FUNCTION preco_com_desconto;
DROP TABLE promocao_produtos;
DROP TABLE promocao_subcategorias;
DROP TABLE promocao_categorias;
DROP TABLE promocoes;
ALTER TABLE produtos DROP COLUMN aceita_promocao;
ALTER TABLE planos DROP COLUMN limite_promocoes;
