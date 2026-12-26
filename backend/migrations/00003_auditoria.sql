-- +goose Up
-- Quem fez o quê. Só recebe inserções, na mesma transação da alteração.
CREATE TABLE auditoria (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    -- Nulo quando a ação partiu do próprio sistema.
    usuario_id uuid REFERENCES usuarios (id),
    loja_id    uuid REFERENCES lojas (id),
    -- Como 'equipe.convidou'
    acao       text NOT NULL CHECK (acao <> ''),
    alvo_id    uuid,
    -- {"de": {...}, "para": {...}}
    dados      jsonb NOT NULL DEFAULT '{}',
    criado_em  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX auditoria_loja_id ON auditoria (loja_id, criado_em DESC);

-- +goose Down
DROP TABLE auditoria;
