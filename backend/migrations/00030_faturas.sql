-- +goose Up
-- O que cada loja tem a pagar pela licença. O valor e o período são os do plano no dia da emissão.
-- A licença só nasce com o pagamento. "Atrasada" não é gravada: é a aberta com vencimento passado.
CREATE TABLE faturas (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    numero         bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
    loja_id        uuid NOT NULL REFERENCES lojas (id),
    plano_id       uuid NOT NULL REFERENCES planos (id),
    valor_centavos bigint NOT NULL CHECK (valor_centavos > 0),
    periodo_meses  integer NOT NULL CHECK (periodo_meses IN (1, 3, 12)),
    vencimento     date NOT NULL,
    situacao       text NOT NULL DEFAULT 'aberta' CHECK (situacao IN ('aberta', 'paga', 'cancelada')),
    pago_em        date,
    forma          text CHECK (forma IN ('pix', 'boleto', 'transferencia', 'cartao', 'dinheiro', 'outra')),
    observacao     text NOT NULL DEFAULT '', -- só a plataforma vê
    -- A licença que ela renova e o fim que tinha. Impede emitir sozinha, de novo, uma que foi cancelada.
    renova_id      uuid REFERENCES licencas (id) ON DELETE SET NULL,
    renova_fim     date,
    -- A licença que o pagamento criou.
    licenca_id     uuid UNIQUE REFERENCES licencas (id) ON DELETE SET NULL,
    criado_em      timestamptz NOT NULL DEFAULT now(),
    atualizado_em  timestamptz NOT NULL DEFAULT now(),
    CHECK ((situacao = 'paga') = (pago_em IS NOT NULL) AND (situacao = 'paga') = (forma IS NOT NULL))
);
-- Uma de cada vez: pagar duas criaria duas licenças seguidas.
CREATE UNIQUE INDEX faturas_uma_aberta ON faturas (loja_id) WHERE situacao = 'aberta';
CREATE INDEX faturas_loja_id ON faturas (loja_id, numero DESC);
CREATE INDEX faturas_plano_id ON faturas (plano_id);
CREATE INDEX faturas_renova_id ON faturas (renova_id);
CREATE TRIGGER atualizado_em BEFORE UPDATE ON faturas FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();

ALTER TABLE configuracoes
    ADD COLUMN dias_fatura integer NOT NULL DEFAULT 15 CHECK (dias_fatura BETWEEN 1 AND 20),
    ADD COLUMN como_pagar  text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE configuracoes DROP COLUMN dias_fatura, DROP COLUMN como_pagar;
DROP TABLE faturas;
