-- +goose Up
-- Preço e período do plano no dia da contratação. Mudar o plano não muda o que já foi
-- contratado: o preço novo entra na licença seguinte, na renovação.
ALTER TABLE licencas ADD COLUMN preco_centavos bigint CHECK (preco_centavos >= 0);
ALTER TABLE licencas ADD COLUMN periodo_meses integer CHECK (periodo_meses IN (1, 3, 12));
UPDATE licencas li SET preco_centavos = p.preco_centavos, periodo_meses = p.periodo_meses
FROM planos p WHERE p.id = li.plano_id;
ALTER TABLE licencas ALTER COLUMN preco_centavos SET NOT NULL, ALTER COLUMN periodo_meses SET NOT NULL;

-- +goose Down
ALTER TABLE licencas DROP COLUMN preco_centavos, DROP COLUMN periodo_meses;
