-- +goose Up
-- Quem aceitou qual versão dos termos de uso, e quando. Some com a conta.
CREATE TABLE aceites_dos_termos (
    usuario_id uuid REFERENCES usuarios (id) ON DELETE CASCADE,
    cliente_id uuid REFERENCES clientes (id) ON DELETE CASCADE,
    -- A data da versão, como em internal/termos.
    versao     date NOT NULL,
    aceito_em  timestamptz NOT NULL DEFAULT now(),
    CHECK (num_nonnulls(usuario_id, cliente_id) = 1),
    UNIQUE (usuario_id, versao),
    UNIQUE (cliente_id, versao)
);

-- +goose Down
DROP TABLE aceites_dos_termos;
