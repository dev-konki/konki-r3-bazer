-- +goose Up
-- Para a tela de auditoria: o histórico de um item, o de um período e o nome de quem já foi excluído.
CREATE INDEX auditoria_alvo_id ON auditoria (alvo_id, id DESC) WHERE alvo_id IS NOT NULL;
CREATE INDEX auditoria_criado_em ON auditoria (criado_em);

-- +goose Down
DROP INDEX auditoria_criado_em;
DROP INDEX auditoria_alvo_id;
