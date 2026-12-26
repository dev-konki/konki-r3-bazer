-- +goose Up
-- Liga a pessoa à conta dela em um provedor de login OpenID Connect. O padrão identifica
-- uma conta pelo par emissor ("iss") e sujeito ("sub"). O id de usuarios é só nosso.
-- Trocar de provedor é acrescentar linhas aqui: as antigas podem conviver com as novas.
CREATE TABLE identidades (
    emissor    text NOT NULL CHECK (emissor <> ''),
    sujeito    text NOT NULL CHECK (sujeito <> ''),
    usuario_id uuid NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (emissor, sujeito),
    UNIQUE (usuario_id, emissor)
);

-- +goose Down
DROP TABLE identidades;
