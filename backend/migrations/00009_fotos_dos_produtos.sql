-- +goose Up
-- Opção da variação que a foto mostra, como "Azul". Vazia quando serve para todas.
ALTER TABLE produto_imagens ADD COLUMN opcao text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE produto_imagens DROP COLUMN opcao;
