-- +goose Up
CREATE TABLE loja_imagens (
    id        uuid PRIMARY KEY DEFAULT uuidv7(),
    loja_id   uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    -- Chave no armazém, sem o tamanho.
    arquivo   text NOT NULL CHECK (arquivo <> ''),
    -- A primeira é a capa.
    ordem     integer NOT NULL,
    criado_em timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX loja_imagens_loja_id ON loja_imagens (loja_id, ordem);

-- +goose Down
DROP TABLE loja_imagens;
