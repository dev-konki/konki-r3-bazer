-- +goose Up
-- Somas por dia do que aconteceu nas páginas da loja. Nada identifica quem visitou.
CREATE TABLE acessos_por_dia (
    loja_id    uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    -- Nulo: a página da própria loja.
    produto_id uuid REFERENCES produtos (id) ON DELETE CASCADE,
    dia        date NOT NULL,
    -- contato: telefone, Instagram, site ou mapa.
    tipo       text NOT NULL CHECK (tipo IN ('visita', 'whatsapp', 'contato', 'compartilhamento')),
    quantos    bigint NOT NULL CHECK (quantos > 0),
    UNIQUE NULLS NOT DISTINCT (loja_id, dia, tipo, produto_id)
);
CREATE INDEX acessos_por_dia_produto_id ON acessos_por_dia (produto_id);

-- +goose Down
DROP TABLE acessos_por_dia;
