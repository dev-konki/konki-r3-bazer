-- +goose Up
-- A plataforma atende uma única cidade, definida nas configurações. Vazia até ser informada.
ALTER TABLE configuracoes
    ADD COLUMN cidade text NOT NULL DEFAULT '',
    ADD COLUMN uf text NOT NULL DEFAULT '' CHECK (uf ~ '^([A-Z]{2})?$'),
    ADD CHECK ((cidade = '') = (uf = ''));
UPDATE configuracoes SET (cidade, uf) = (SELECT cidade, uf FROM lojas GROUP BY cidade, uf ORDER BY count(*) DESC, min(criado_em) LIMIT 1)
WHERE EXISTS (SELECT 1 FROM lojas);

DROP VIEW lojas_visiveis;
ALTER TABLE lojas DROP COLUMN cidade, DROP COLUMN uf;
CREATE VIEW lojas_visiveis AS
SELECT l.*
FROM lojas l
WHERE l.ativa AND l.exibir
  AND EXISTS (SELECT 1 FROM lojas_licenciadas x WHERE x.loja_id = l.id);

-- +goose Down
DROP VIEW lojas_visiveis;
ALTER TABLE lojas ADD COLUMN cidade text, ADD COLUMN uf text;
UPDATE lojas SET cidade = COALESCE(NULLIF(c.cidade, ''), 'Não informada'), uf = COALESCE(NULLIF(c.uf, ''), 'SP') FROM configuracoes c;
ALTER TABLE lojas
    ALTER COLUMN cidade SET NOT NULL, ADD CHECK (cidade <> ''),
    ALTER COLUMN uf SET NOT NULL, ADD CHECK (uf ~ '^[A-Z]{2}$');
CREATE VIEW lojas_visiveis AS
SELECT l.*
FROM lojas l
WHERE l.ativa AND l.exibir
  AND EXISTS (SELECT 1 FROM lojas_licenciadas x WHERE x.loja_id = l.id);
ALTER TABLE configuracoes DROP COLUMN cidade, DROP COLUMN uf;
