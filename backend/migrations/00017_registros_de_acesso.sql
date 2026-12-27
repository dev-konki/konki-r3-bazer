-- +goose Up
-- Exigidos pelo Marco Civil da Internet (art. 15): quando e de onde o site foi usado, por 6 meses.
-- Só isso: nem a página, nem quem era. Ninguém os vê pelo sistema.
CREATE TABLE registros_de_acesso (
    quando timestamptz NOT NULL,
    ip     inet NOT NULL,
    -- Separa quem divide o mesmo IP. Nula quando não se sabe.
    porta  integer CHECK (porta BETWEEN 1 AND 65535)
);
CREATE INDEX registros_de_acesso_quando ON registros_de_acesso (quando);

-- +goose Down
DROP TABLE registros_de_acesso;
