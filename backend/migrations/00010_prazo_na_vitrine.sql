-- +goose Up
-- Regras ajustadas pela plataforma. Uma linha só.
CREATE TABLE configuracoes (
    unica           boolean PRIMARY KEY DEFAULT true CHECK (unica),
    dias_publicacao integer NOT NULL DEFAULT 60 CHECK (dias_publicacao BETWEEN 15 AND 365)
);
INSERT INTO configuracoes DEFAULT VALUES;

-- Último dia na vitrine. Nulo no rascunho e no que a loja tirou. No passado, o prazo encerrou:
-- o produto sai sozinho, sem nenhuma tarefa agendada.
ALTER TABLE produtos ADD COLUMN publicado_ate date;
UPDATE produtos SET publicado_ate = (now() AT TIME ZONE 'America/Sao_Paulo')::date + 60 WHERE publicado;
ALTER TABLE produtos DROP COLUMN publicado;
CREATE INDEX produtos_loja_publicado_ate ON produtos (loja_id, publicado_ate) WHERE publicado_ate IS NOT NULL;

-- +goose Down
ALTER TABLE produtos ADD COLUMN publicado boolean NOT NULL DEFAULT false;
UPDATE produtos SET publicado = true WHERE publicado_ate >= (now() AT TIME ZONE 'America/Sao_Paulo')::date;
ALTER TABLE produtos DROP COLUMN publicado_ate;
CREATE INDEX produtos_loja_publicados ON produtos (loja_id) WHERE publicado;
DROP TABLE configuracoes;
