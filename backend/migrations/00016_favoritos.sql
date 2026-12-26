-- +goose Up
CREATE TABLE favoritos_produtos (
    cliente_id uuid NOT NULL REFERENCES clientes (id) ON DELETE CASCADE,
    produto_id uuid NOT NULL REFERENCES produtos (id) ON DELETE CASCADE,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (cliente_id, produto_id)
);
CREATE INDEX favoritos_produtos_produto_id ON favoritos_produtos (produto_id);

CREATE TABLE favoritos_lojas (
    cliente_id uuid NOT NULL REFERENCES clientes (id) ON DELETE CASCADE,
    loja_id    uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (cliente_id, loja_id)
);
CREATE INDEX favoritos_lojas_loja_id ON favoritos_lojas (loja_id);

-- +goose Down
DROP TABLE favoritos_lojas;
DROP TABLE favoritos_produtos;
