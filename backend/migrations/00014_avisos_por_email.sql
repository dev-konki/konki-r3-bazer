-- +goose Up
-- O que cada pessoa já recebeu, para não receber de novo. A chave diz o assunto e o momento,
-- como "licenca:<id>:<fim>:7". Um prazo novo muda a chave e volta a avisar.
CREATE TABLE avisos_por_email (
    loja_id    uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    usuario_id uuid NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    chave      text NOT NULL CHECK (chave <> ''),
    enviado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (loja_id, usuario_id, chave)
);

-- +goose Down
DROP TABLE avisos_por_email;
