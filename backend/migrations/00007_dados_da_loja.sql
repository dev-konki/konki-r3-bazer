-- +goose Up
ALTER TABLE lojas
    ADD COLUMN razao_social text NOT NULL DEFAULT '',
    -- Sem pontuação. Desde julho de 2026 pode ter letras.
    ADD COLUMN cnpj text NOT NULL DEFAULT '' CHECK (cnpj ~ '^([0-9A-Z]{12}[0-9]{2})?$'),
    ADD COLUMN segmento text NOT NULL DEFAULT '',
    ADD COLUMN cor text NOT NULL DEFAULT '#5b7a99' CHECK (cor ~ '^#[0-9a-f]{6}$'),
    ADD COLUMN telefone text NOT NULL DEFAULT '',
    -- Só o nome do perfil, sem @.
    ADD COLUMN instagram text NOT NULL DEFAULT '' CHECK (instagram ~ '^[a-z0-9._]*$'),
    -- Vira link na página: só http e https.
    ADD COLUMN site text NOT NULL DEFAULT '' CHECK (site = '' OR site ~ '^https?://'),
    ADD COLUMN bairro text NOT NULL DEFAULT '',
    -- Escolha da loja. "ativa" é da plataforma.
    ADD COLUMN exibir boolean NOT NULL DEFAULT true,
    -- O que a loja prefere não mostrar aos clientes.
    ADD COLUMN ocultos text[] NOT NULL DEFAULT '{}' CHECK (
        ocultos <@ ARRAY['precos', 'whatsapp', 'telefone', 'instagram', 'site', 'endereco']
    );

-- A lista de colunas de uma view é fixada na criação: sem recriar, as novas ficariam de fora.
DROP VIEW lojas_visiveis;
-- Lojas com licença vigente ou em tolerância.
CREATE VIEW lojas_licenciadas AS
SELECT DISTINCT loja_id
FROM licencas
WHERE (now() AT TIME ZONE 'America/Sao_Paulo')::date BETWEEN inicio AND fim + dias_tolerancia;
-- Lojas que o cliente pode ver.
CREATE VIEW lojas_visiveis AS
SELECT l.*
FROM lojas l
WHERE l.ativa AND l.exibir
  AND EXISTS (SELECT 1 FROM lojas_licenciadas x WHERE x.loja_id = l.id);

-- +goose Down
DROP VIEW lojas_visiveis;
DROP VIEW lojas_licenciadas;
ALTER TABLE lojas
    DROP COLUMN razao_social, DROP COLUMN cnpj, DROP COLUMN segmento, DROP COLUMN cor, DROP COLUMN telefone,
    DROP COLUMN instagram, DROP COLUMN site, DROP COLUMN bairro, DROP COLUMN exibir, DROP COLUMN ocultos;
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
