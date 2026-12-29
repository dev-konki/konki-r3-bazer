-- +goose Up
-- Cada tentativa de receber uma fatura pela internet. A referência que vai ao gateway é o id daqui.
-- O gateway fica anotado em cada uma: trocar de empresa vale para as novas, e as antigas terminam onde nasceram.
CREATE TABLE cobrancas (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    fatura_id      uuid REFERENCES faturas (id) ON DELETE SET NULL, -- nula se a empresa foi excluída
    gateway        text NOT NULL CHECK (gateway <> ''),
    id_externo     text, -- nulo enquanto o gateway não respondeu
    link           text, -- a página de pagamento, no gateway
    valor_centavos bigint NOT NULL CHECK (valor_centavos > 0),
    -- "cancelar" é a que não vale mais aqui e ainda precisa ser cancelada no gateway.
    situacao       text NOT NULL DEFAULT 'pendente' CHECK (situacao IN ('pendente', 'paga', 'devolvida', 'contestada', 'cancelar', 'cancelada')),
    pago_em        date,
    pago_centavos  bigint,
    -- Foi ela que pagou a fatura e criou a licença.
    quitou         boolean NOT NULL DEFAULT false,
    -- O que precisa de uma decisão da plataforma: dinheiro que entrou sem criar licença, ou que voltou.
    pendencia      text CHECK (pendencia IN ('sem_licenca', 'valor_menor', 'devolvida', 'contestada')),
    ocupada_ate    timestamptz, -- alguém está falando com o gateway sobre ela
    conferida_em   timestamptz,
    criado_em      timestamptz NOT NULL DEFAULT now(),
    atualizado_em  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (gateway, id_externo)
);
-- Duas abertas ao mesmo tempo permitiriam pagar duas vezes.
CREATE UNIQUE INDEX cobrancas_uma_pendente ON cobrancas (fatura_id) WHERE situacao = 'pendente';
CREATE INDEX cobrancas_fatura_id ON cobrancas (fatura_id);
CREATE INDEX cobrancas_a_tratar ON cobrancas (situacao) WHERE situacao IN ('pendente', 'cancelar');
CREATE INDEX cobrancas_pendencia ON cobrancas (criado_em) WHERE pendencia IS NOT NULL;
CREATE TRIGGER atualizado_em BEFORE UPDATE ON cobrancas FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();

-- Paga por fora, cancelada, com outro vencimento ou excluída, a fatura não pode continuar recebendo pelo link antigo.
-- Fica no banco porque a fatura muda por vários caminhos: faturas, licenças e exclusão da empresa.
-- +goose StatementBegin
CREATE FUNCTION soltar_cobranca() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE cobrancas SET situacao = 'cancelar', ocupada_ate = NULL WHERE fatura_id = OLD.id AND situacao = 'pendente';
    RETURN OLD;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER soltar_cobranca AFTER UPDATE ON faturas FOR EACH ROW
    WHEN (OLD.situacao = 'aberta' AND (NEW.situacao <> 'aberta' OR NEW.vencimento <> OLD.vencimento)) EXECUTE FUNCTION soltar_cobranca();
CREATE TRIGGER soltar_cobranca_excluida BEFORE DELETE ON faturas FOR EACH ROW EXECUTE FUNCTION soltar_cobranca();

-- Os avisos recebidos dos gateways, para aplicar cada um uma vez só. Sem o conteúdo, que pode ter dados do pagador.
CREATE TABLE avisos_pagamento (
    gateway       text NOT NULL,
    id            text NOT NULL,
    cobranca      text NOT NULL, -- o id dela no gateway
    paga          boolean NOT NULL, -- o aviso diz que foi paga
    recebido_em   timestamptz NOT NULL DEFAULT now(),
    tentar_em     timestamptz NOT NULL DEFAULT now(),
    tentativas    integer NOT NULL DEFAULT 0,
    processado_em timestamptz,
    PRIMARY KEY (gateway, id)
);
CREATE INDEX avisos_pagamento_a_tratar ON avisos_pagamento (tentar_em) WHERE processado_em IS NULL;

-- +goose Down
DROP TABLE avisos_pagamento;
DROP TRIGGER soltar_cobranca_excluida ON faturas;
DROP TRIGGER soltar_cobranca ON faturas;
DROP FUNCTION soltar_cobranca();
DROP TABLE cobrancas;
