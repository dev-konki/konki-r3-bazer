-- +goose Up
-- Quantos banners a loja pode ter, contando os escondidos. Zero: o plano não os inclui.
ALTER TABLE planos ADD COLUMN limite_banners integer NOT NULL DEFAULT 0 CHECK (limite_banners >= 0);
-- Marcado pela loja: o cartão do produto mostra "Lançamento".
ALTER TABLE produtos ADD COLUMN lancamento boolean NOT NULL DEFAULT false;

-- Avisos no topo da página da loja, sem período nem produtos.
CREATE TABLE banners (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    loja_id       uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    titulo        text NOT NULL CHECK (titulo <> ''),
    texto         text NOT NULL,
    -- Chave da imagem no armazém. Nula sem imagem.
    imagem        text,
    ativo         boolean NOT NULL DEFAULT true,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX banners_loja_id ON banners (loja_id);
CREATE TRIGGER banners_atualizado_em BEFORE UPDATE ON banners FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();

-- Nulo sem licença. Zero se o plano não inclui banners.
CREATE FUNCTION limite_de_banners(loja uuid) RETURNS integer LANGUAGE sql STABLE RETURN (
    SELECT pl.limite_banners FROM licencas li JOIN planos pl ON pl.id = li.plano_id
    WHERE li.loja_id = loja AND (now() AT TIME ZONE 'America/Sao_Paulo')::date BETWEEN li.inicio AND li.fim + li.dias_tolerancia
    ORDER BY li.inicio DESC LIMIT 1);

-- +goose Down
DROP FUNCTION limite_de_banners;
DROP TABLE banners;
ALTER TABLE produtos DROP COLUMN lancamento;
ALTER TABLE planos DROP COLUMN limite_banners;
