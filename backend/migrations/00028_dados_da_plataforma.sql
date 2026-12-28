-- +goose Up
-- Tolerância das próximas licenças, e os dados da empresa que opera o site. Vazios até serem informados.
ALTER TABLE configuracoes
    ADD COLUMN dias_tolerancia   integer NOT NULL DEFAULT 7 CHECK (dias_tolerancia BETWEEN 0 AND 30),
    ADD COLUMN razao_social      text NOT NULL DEFAULT '',
    ADD COLUMN cnpj              text NOT NULL DEFAULT '',
    ADD COLUMN endereco          text NOT NULL DEFAULT '',
    ADD COLUMN telefone          text NOT NULL DEFAULT '',
    ADD COLUMN email_atendimento text NOT NULL DEFAULT '',
    ADD COLUMN email_denuncias   text NOT NULL DEFAULT '',
    ADD COLUMN email_privacidade text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE configuracoes
    DROP COLUMN dias_tolerancia, DROP COLUMN razao_social, DROP COLUMN cnpj, DROP COLUMN endereco, DROP COLUMN telefone,
    DROP COLUMN email_atendimento, DROP COLUMN email_denuncias, DROP COLUMN email_privacidade;
