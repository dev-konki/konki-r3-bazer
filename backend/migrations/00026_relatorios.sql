-- +goose Up
-- Os relatórios da plataforma somam todas as lojas em um período.
CREATE INDEX acessos_por_dia_dia ON acessos_por_dia (dia);

-- +goose Down
DROP INDEX acessos_por_dia_dia;
