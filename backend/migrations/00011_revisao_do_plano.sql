-- +goose Up
-- Quando os publicados foram ajustados ao limite desta licença. Acontece uma vez, ao começar.
ALTER TABLE licencas ADD COLUMN revisada_em timestamptz;
UPDATE licencas SET revisada_em = now() WHERE inicio <= (now() AT TIME ZONE 'America/Sao_Paulo')::date;
CREATE INDEX licencas_sem_revisao ON licencas (inicio) WHERE revisada_em IS NULL;

-- Licença em que a loja escolheu manter o produto na vitrine.
ALTER TABLE produtos ADD COLUMN manter_na_licenca uuid REFERENCES licencas (id) ON DELETE SET NULL;
CREATE INDEX produtos_manter_na_licenca ON produtos (manter_na_licenca) WHERE manter_na_licenca IS NOT NULL;

-- +goose Down
ALTER TABLE produtos DROP COLUMN manter_na_licenca;
ALTER TABLE licencas DROP COLUMN revisada_em;
