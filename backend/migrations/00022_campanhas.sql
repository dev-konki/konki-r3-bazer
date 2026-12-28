-- +goose Up
-- Quantas campanhas próprias a loja pode ter, sem contar as encerradas. Zero: o plano não as inclui. Participar das do site é livre.
ALTER TABLE planos ADD COLUMN limite_campanhas integer NOT NULL DEFAULT 0 CHECK (limite_campanhas >= 0);

CREATE TABLE campanhas (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    -- Nula nas campanhas do site, lançadas pela plataforma.
    loja_id         uuid REFERENCES lojas (id) ON DELETE CASCADE,
    titulo          text NOT NULL CHECK (titulo <> ''),
    -- Fim do endereço da página. Não muda depois do começo.
    slug            text NOT NULL CHECK (slug <> ''),
    texto           text NOT NULL,
    -- Só nas do site: onde aparece e quantos produtos cada loja pode indicar.
    espaco          text CHECK (espaco IN ('inicio-topo', 'inicio-meio', 'busca')),
    maximo_por_loja integer CHECK (maximo_por_loja > 0),
    -- Os dois dias estão incluídos.
    inicio          date NOT NULL,
    fim             date NOT NULL CHECK (fim >= inicio),
    ativa           boolean NOT NULL DEFAULT true,
    criado_em       timestamptz NOT NULL DEFAULT now(),
    atualizado_em   timestamptz NOT NULL DEFAULT now(),
    CHECK ((loja_id IS NULL) = (espaco IS NOT NULL)),
    CHECK ((loja_id IS NULL) = (maximo_por_loja IS NOT NULL)),
    UNIQUE NULLS NOT DISTINCT (loja_id, slug)
);
CREATE TRIGGER campanhas_atualizado_em BEFORE UPDATE ON campanhas FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();

-- Escolhidos sempre pelas lojas, nunca pela plataforma.
CREATE TABLE campanha_produtos (
    campanha_id uuid NOT NULL REFERENCES campanhas (id) ON DELETE CASCADE,
    produto_id  uuid NOT NULL REFERENCES produtos (id) ON DELETE CASCADE,
    PRIMARY KEY (campanha_id, produto_id)
);
CREATE INDEX campanha_produtos_produto_id ON campanha_produtos (produto_id);

-- Lojas que disseram não a uma campanha do site. Sem produtos e sem linha aqui, a loja ainda não respondeu.
CREATE TABLE campanha_recusas (
    campanha_id uuid NOT NULL REFERENCES campanhas (id) ON DELETE CASCADE,
    loja_id     uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    criado_em   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (campanha_id, loja_id)
);
CREATE INDEX campanha_recusas_loja_id ON campanha_recusas (loja_id);

-- Nulo sem licença. Zero se o plano não inclui campanhas próprias.
CREATE FUNCTION limite_de_campanhas(loja uuid) RETURNS integer LANGUAGE sql STABLE RETURN (
    SELECT pl.limite_campanhas FROM licencas li JOIN planos pl ON pl.id = li.plano_id
    WHERE li.loja_id = loja AND (now() AT TIME ZONE 'America/Sao_Paulo')::date BETWEEN li.inicio AND li.fim + li.dias_tolerancia
    ORDER BY li.inicio DESC LIMIT 1);

-- As de hoje. Quem mostra ainda confere se há produtos na vitrine.
CREATE VIEW campanhas_no_ar AS
SELECT id, loja_id, titulo, slug, texto, espaco, fim FROM campanhas
WHERE ativa AND (now() AT TIME ZONE 'America/Sao_Paulo')::date BETWEEN inicio AND fim
  AND (loja_id IS NULL OR limite_de_campanhas(loja_id) > 0);

-- +goose Down
DROP VIEW campanhas_no_ar;
DROP FUNCTION limite_de_campanhas;
DROP TABLE campanha_recusas;
DROP TABLE campanha_produtos;
DROP TABLE campanhas;
ALTER TABLE planos DROP COLUMN limite_campanhas;
