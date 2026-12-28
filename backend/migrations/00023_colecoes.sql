-- +goose Up
-- Quantas coleções a loja pode ter, contando as escondidas. Zero: o plano não as inclui.
ALTER TABLE planos ADD COLUMN limite_colecoes integer NOT NULL DEFAULT 0 CHECK (limite_colecoes >= 0);

-- Grupos de produtos sem período, montados pela loja.
CREATE TABLE colecoes (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    loja_id       uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    nome          text NOT NULL CHECK (nome <> ''),
    -- Fim do endereço da página. Não muda depois de criada.
    slug          text NOT NULL CHECK (slug <> ''),
    descricao     text NOT NULL,
    -- Falso a esconde da vitrine, também para quem tem o link.
    publica       boolean NOT NULL DEFAULT true,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now(),
    UNIQUE (loja_id, slug)
);
CREATE TRIGGER colecoes_atualizado_em BEFORE UPDATE ON colecoes FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();

CREATE TABLE colecao_produtos (
    colecao_id uuid NOT NULL REFERENCES colecoes (id) ON DELETE CASCADE,
    produto_id uuid NOT NULL REFERENCES produtos (id) ON DELETE CASCADE,
    PRIMARY KEY (colecao_id, produto_id)
);
CREATE INDEX colecao_produtos_produto_id ON colecao_produtos (produto_id);

-- Nulo sem licença. Zero se o plano não inclui coleções.
CREATE FUNCTION limite_de_colecoes(loja uuid) RETURNS integer LANGUAGE sql STABLE RETURN (
    SELECT pl.limite_colecoes FROM licencas li JOIN planos pl ON pl.id = li.plano_id
    WHERE li.loja_id = loja AND (now() AT TIME ZONE 'America/Sao_Paulo')::date BETWEEN li.inicio AND li.fim + li.dias_tolerancia
    ORDER BY li.inicio DESC LIMIT 1);

-- +goose Down
DROP FUNCTION limite_de_colecoes;
DROP TABLE colecao_produtos;
DROP TABLE colecoes;
ALTER TABLE planos DROP COLUMN limite_colecoes;
