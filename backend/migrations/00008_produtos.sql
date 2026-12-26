-- +goose Up
ALTER TABLE produtos
    ADD COLUMN marca text NOT NULL DEFAULT '',
    ADD COLUMN referencia text NOT NULL DEFAULT '',
    ADD COLUMN disponivel boolean NOT NULL DEFAULT true,
    -- Informativo: [{"nome": "Tecido", "valor": "100% algodão"}]
    ADD COLUMN caracteristicas jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(caracteristicas) = 'array'),
    -- Nome, marca e referência em minúsculas e sem acento, gravados pela API.
    ADD COLUMN busca text NOT NULL DEFAULT '',
    -- Última vez que foi para a vitrine. Continua depois de sair dela.
    ADD COLUMN publicado_em timestamptz;
UPDATE produtos SET publicado_em = atualizado_em WHERE publicado;
CREATE INDEX produtos_loja_criado_em ON produtos (loja_id, criado_em DESC);

-- As lojas digitam as tags que quiserem. A chave, sem acento, junta as grafias: "verao" e "Verão" são uma só.
-- produtos.tags guarda as chaves, e o nome exibido fica aqui.
CREATE TABLE tags (
    chave     text PRIMARY KEY CHECK (chave ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    nome      text NOT NULL CHECK (nome <> ''),
    -- Escolhida pela plataforma: a grafia dela não muda pelo que as lojas digitam.
    sugerida  boolean NOT NULL DEFAULT false,
    criado_em timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE tags;
DROP INDEX produtos_loja_criado_em;
ALTER TABLE produtos DROP COLUMN marca, DROP COLUMN referencia, DROP COLUMN disponivel,
    DROP COLUMN caracteristicas, DROP COLUMN busca, DROP COLUMN publicado_em;
