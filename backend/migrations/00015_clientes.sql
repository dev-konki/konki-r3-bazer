-- +goose Up
-- Quem usa o site como cliente. Separado de usuarios, que são os lojistas e a plataforma:
-- a mesma pessoa pode ter as duas contas, e uma não dá acesso à outra.
CREATE TABLE clientes (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    nome             text NOT NULL CHECK (nome <> ''),
    email            text NOT NULL CHECK (email <> ''),
    bloqueado        boolean NOT NULL DEFAULT false,
    ultimo_acesso_em timestamptz NOT NULL DEFAULT now(),
    criado_em        timestamptz NOT NULL DEFAULT now(),
    atualizado_em    timestamptz NOT NULL DEFAULT now()
);
CREATE TRIGGER clientes_atualizado_em BEFORE UPDATE ON clientes FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();

-- Como em identidades: liga o cliente à conta dele no provedor de login.
CREATE TABLE identidades_clientes (
    emissor    text NOT NULL CHECK (emissor <> ''),
    sujeito    text NOT NULL CHECK (sujeito <> ''),
    cliente_id uuid NOT NULL REFERENCES clientes (id) ON DELETE CASCADE,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (emissor, sujeito),
    UNIQUE (cliente_id, emissor)
);

-- +goose Down
DROP TABLE identidades_clientes;
DROP TABLE clientes;
