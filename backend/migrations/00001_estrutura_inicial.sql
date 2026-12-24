-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- +goose StatementBegin
CREATE FUNCTION definir_atualizado_em() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.atualizado_em := now();
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- Contas

CREATE TABLE usuarios (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    nome             text NOT NULL CHECK (nome <> ''),
    email            text NOT NULL,
    senha_hash       text NOT NULL,
    admin_plataforma boolean NOT NULL DEFAULT false,
    ativo            boolean NOT NULL DEFAULT true,
    criado_em        timestamptz NOT NULL DEFAULT now(),
    atualizado_em    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX usuarios_email_unico ON usuarios (lower(email));

CREATE TABLE empresas (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    nome          text NOT NULL CHECK (nome <> ''),
    -- Sem pontuação. Aceita o CNPJ alfanumérico.
    cnpj          text UNIQUE CHECK (cnpj ~ '^[0-9A-Z]{12}[0-9]{2}$'),
    owner_id      uuid NOT NULL REFERENCES usuarios (id),
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX empresas_owner_id ON empresas (owner_id);

CREATE TABLE lojas (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    empresa_id    uuid NOT NULL REFERENCES empresas (id),
    nome          text NOT NULL CHECK (nome <> ''),
    slug          text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    descricao     text NOT NULL DEFAULT '',
    logo          text,
    -- Só dígitos, com código do país: 5511999999999
    whatsapp      text NOT NULL CHECK (whatsapp ~ '^[0-9]{10,15}$'),
    endereco      text NOT NULL DEFAULT '',
    cidade        text NOT NULL CHECK (cidade <> ''),
    uf            text NOT NULL CHECK (uf ~ '^[A-Z]{2}$'),
    ativa         boolean NOT NULL DEFAULT true,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX lojas_empresa_id ON lojas (empresa_id);

-- Equipe de cada loja. O dono não entra aqui: ele acessa todas as lojas da empresa.
CREATE TABLE loja_usuarios (
    loja_id       uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    usuario_id    uuid NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    cargo         text NOT NULL DEFAULT 'Vendedor' CHECK (cargo <> ''),
    permissoes    text[] NOT NULL DEFAULT '{}' CHECK (
        permissoes <@ ARRAY['produtos.editar', 'produtos.publicar', 'loja.editar', 'equipe.gerenciar']
    ),
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (loja_id, usuario_id)
);
CREATE INDEX loja_usuarios_usuario_id ON loja_usuarios (usuario_id);

-- Licenças

CREATE TABLE planos (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    nome            text NOT NULL UNIQUE CHECK (nome <> ''),
    limite_produtos integer NOT NULL CHECK (limite_produtos > 0),
    limite_usuarios integer NOT NULL CHECK (limite_usuarios >= 0),
    preco_centavos  bigint NOT NULL CHECK (preco_centavos >= 0),
    ativo           boolean NOT NULL DEFAULT true,
    criado_em       timestamptz NOT NULL DEFAULT now(),
    atualizado_em   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE licencas (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    loja_id         uuid NOT NULL REFERENCES lojas (id),
    plano_id        uuid NOT NULL REFERENCES planos (id),
    inicio          date NOT NULL,
    fim             date NOT NULL,
    dias_tolerancia integer NOT NULL DEFAULT 7 CHECK (dias_tolerancia >= 0),
    criado_em       timestamptz NOT NULL DEFAULT now(),
    atualizado_em   timestamptz NOT NULL DEFAULT now(),
    CHECK (fim >= inicio),
    -- Uma loja não pode ter duas licenças no mesmo período.
    CONSTRAINT licencas_sem_sobreposicao
        EXCLUDE USING gist (loja_id WITH =, daterange(inicio, fim, '[]') WITH &&)
);
CREATE INDEX licencas_plano_id ON licencas (plano_id);

-- Catálogo

CREATE TABLE categorias (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    nome          text NOT NULL CHECK (nome <> ''),
    slug          text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    ordem         integer NOT NULL DEFAULT 0,
    ativa         boolean NOT NULL DEFAULT true,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE subcategorias (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    categoria_id  uuid NOT NULL REFERENCES categorias (id),
    nome          text NOT NULL CHECK (nome <> ''),
    slug          text NOT NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    ordem         integer NOT NULL DEFAULT 0,
    ativa         boolean NOT NULL DEFAULT true,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now(),
    UNIQUE (categoria_id, slug)
);

CREATE TABLE produtos (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    loja_id         uuid NOT NULL REFERENCES lojas (id),
    subcategoria_id uuid NOT NULL REFERENCES subcategorias (id),
    nome            text NOT NULL CHECK (nome <> ''),
    slug            text NOT NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    descricao       text NOT NULL DEFAULT '',
    -- Nulo quando a loja prefere informar o preço no contato.
    preco_centavos  bigint CHECK (preco_centavos >= 0),
    tags            text[] NOT NULL DEFAULT '{}',
    -- Informativo: [{"nome": "Cor", "valores": ["Azul", "Preto"]}]
    variacoes       jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(variacoes) = 'array'),
    publicado       boolean NOT NULL DEFAULT false,
    criado_em       timestamptz NOT NULL DEFAULT now(),
    atualizado_em   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (loja_id, slug)
);
CREATE INDEX produtos_loja_publicados ON produtos (loja_id) WHERE publicado;
CREATE INDEX produtos_subcategoria_id ON produtos (subcategoria_id);
CREATE INDEX produtos_tags ON produtos USING gin (tags);

CREATE TABLE produto_imagens (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    produto_id    uuid NOT NULL REFERENCES produtos (id) ON DELETE CASCADE,
    arquivo       text NOT NULL CHECK (arquivo <> ''),
    ordem         integer NOT NULL DEFAULT 0,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX produto_imagens_produto_id ON produto_imagens (produto_id, ordem);

-- Lojas que o consumidor pode ver: ativas e com licença vigente ou em tolerância.
CREATE VIEW lojas_visiveis AS
SELECT l.*
FROM lojas l
WHERE l.ativa
  AND EXISTS (
    SELECT 1
    FROM licencas li
    WHERE li.loja_id = l.id
      AND (now() AT TIME ZONE 'America/Sao_Paulo')::date
          BETWEEN li.inicio AND li.fim + li.dias_tolerancia
  );

CREATE TRIGGER atualizado_em BEFORE UPDATE ON usuarios FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER atualizado_em BEFORE UPDATE ON empresas FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER atualizado_em BEFORE UPDATE ON lojas FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER atualizado_em BEFORE UPDATE ON loja_usuarios FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER atualizado_em BEFORE UPDATE ON planos FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER atualizado_em BEFORE UPDATE ON licencas FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER atualizado_em BEFORE UPDATE ON categorias FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER atualizado_em BEFORE UPDATE ON subcategorias FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER atualizado_em BEFORE UPDATE ON produtos FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();
CREATE TRIGGER atualizado_em BEFORE UPDATE ON produto_imagens FOR EACH ROW EXECUTE FUNCTION definir_atualizado_em();

-- +goose Down
DROP VIEW lojas_visiveis;
DROP TABLE produto_imagens, produtos, subcategorias, categorias, licencas, planos,
    loja_usuarios, lojas, empresas, usuarios;
DROP FUNCTION definir_atualizado_em();
DROP EXTENSION btree_gist;
