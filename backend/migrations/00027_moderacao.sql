-- +goose Up
-- Trata denúncias e confere produtos. Não administra a plataforma.
ALTER TABLE usuarios ADD COLUMN moderador boolean NOT NULL DEFAULT false;

ALTER TABLE produtos
    -- Tirado pela moderação: a loja não consegue publicar de novo até ela liberar.
    ADD COLUMN retirado boolean NOT NULL DEFAULT false,
    -- Nulo: publicado ou mudado depois da última conferência.
    ADD COLUMN conferido_em timestamptz,
    ADD CONSTRAINT retirado_fora_da_vitrine CHECK (NOT retirado OR publicado_ate IS NULL);

-- Tudo o que se refere à mesma loja ou ao mesmo produto fica em um caso só, enquanto ele estiver aberto.
CREATE TABLE casos (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    -- Para as pessoas citarem.
    numero         bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
    loja_id        uuid NOT NULL REFERENCES lojas (id) ON DELETE CASCADE,
    alvo           text NOT NULL CHECK (alvo IN ('loja', 'produto')),
    -- Nulo se a loja excluiu o produto. O nome continua.
    produto_id     uuid REFERENCES produtos (id) ON DELETE SET NULL,
    produto_nome   text NOT NULL DEFAULT '',
    origem         text NOT NULL CHECK (origem IN ('denuncia', 'conferencia')),
    motivo         text NOT NULL,
    urgente        boolean NOT NULL DEFAULT false,
    -- loja: esperando a correção dela.
    situacao       text NOT NULL DEFAULT 'fila' CHECK (situacao IN ('fila', 'analise', 'loja', 'encerrado')),
    responsavel_id uuid REFERENCES usuarios (id) ON DELETE SET NULL,
    -- Só quem administra a plataforma pode tratar.
    encaminhado    boolean NOT NULL DEFAULT false,
    prazo          date NOT NULL,
    -- A última. Continua se o caso for reaberto.
    decisao        text CHECK (decisao IN ('sem_problema', 'corrigido', 'retirado', 'loja_desativada')),
    -- A loja só vê os casos em que a moderação falou com ela.
    loja_sabe      boolean NOT NULL DEFAULT false,
    contestado     boolean NOT NULL DEFAULT false,
    criado_em      timestamptz NOT NULL DEFAULT now(),
    encerrado_em   timestamptz,
    CHECK ((situacao = 'encerrado') = (encerrado_em IS NOT NULL)),
    CHECK (situacao <> 'encerrado' OR decisao IS NOT NULL),
    CHECK (alvo = 'produto' OR produto_id IS NULL)
);
CREATE UNIQUE INDEX casos_aberto_por_loja ON casos (loja_id) WHERE alvo = 'loja' AND situacao <> 'encerrado';
CREATE UNIQUE INDEX casos_aberto_por_produto ON casos (produto_id) WHERE situacao <> 'encerrado';
CREATE INDEX casos_loja_id ON casos (loja_id);
CREATE INDEX casos_produto_id ON casos (produto_id);
CREATE INDEX casos_responsavel_id ON casos (responsavel_id);
CREATE INDEX casos_situacao_prazo ON casos (situacao, prazo);

CREATE TABLE denuncias (
    id        uuid PRIMARY KEY DEFAULT uuidv7(),
    caso_id   uuid NOT NULL REFERENCES casos (id) ON DELETE CASCADE,
    motivo    text NOT NULL,
    texto     text NOT NULL DEFAULT '',
    -- Só para a resposta. Apagado assim que ela sai.
    email     text NOT NULL DEFAULT '',
    criado_em timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX denuncias_caso_id ON denuncias (caso_id);
CREATE UNIQUE INDEX denuncias_uma_por_email ON denuncias (caso_id, lower(email)) WHERE email <> '';

CREATE TABLE caso_eventos (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    caso_id    uuid NOT NULL REFERENCES casos (id) ON DELETE CASCADE,
    usuario_id uuid REFERENCES usuarios (id) ON DELETE SET NULL,
    tipo       text NOT NULL,
    texto      text NOT NULL DEFAULT '',
    -- Quem recebeu o caso, quando ele foi passado.
    para_id    uuid REFERENCES usuarios (id) ON DELETE SET NULL,
    -- A loja também vê.
    para_loja  boolean NOT NULL DEFAULT false,
    criado_em  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX caso_eventos_caso_id ON caso_eventos (caso_id);
CREATE INDEX caso_eventos_usuario_id ON caso_eventos (usuario_id);
CREATE INDEX caso_eventos_para_id ON caso_eventos (para_id);

-- +goose Down
DROP TABLE caso_eventos, denuncias, casos;
ALTER TABLE produtos DROP CONSTRAINT retirado_fora_da_vitrine, DROP COLUMN retirado, DROP COLUMN conferido_em;
ALTER TABLE usuarios DROP COLUMN moderador;
