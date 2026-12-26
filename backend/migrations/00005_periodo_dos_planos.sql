-- +goose Up
-- De quantos em quantos meses o preço do plano é cobrado.
ALTER TABLE planos ADD COLUMN periodo_meses integer NOT NULL DEFAULT 1 CHECK (periodo_meses IN (1, 3, 12));
ALTER TABLE planos ALTER COLUMN periodo_meses DROP DEFAULT;
-- "Vitrine" e "vitrine" são o mesmo nome.
ALTER TABLE planos DROP CONSTRAINT planos_nome_key;
CREATE UNIQUE INDEX planos_nome_unico ON planos (lower(nome));

-- +goose Down
DROP INDEX planos_nome_unico;
ALTER TABLE planos ADD CONSTRAINT planos_nome_key UNIQUE (nome);
ALTER TABLE planos DROP COLUMN periodo_meses;
