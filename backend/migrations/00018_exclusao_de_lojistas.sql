-- +goose Up
-- O id de quem excluiu a conta continua no histórico, mas não leva mais a ninguém.
ALTER TABLE auditoria DROP CONSTRAINT auditoria_usuario_id_fkey;

-- A troca de dono e o cadastro da empresa guardavam o e-mail do dono. Passam a guardar o id.
UPDATE auditoria a SET dados = jsonb_strip_nulls(jsonb_build_object(
    'de', CASE WHEN a.dados->'de' ? 'dono' THEN (a.dados->'de') - 'dono'
        || jsonb_build_object('donoId', (SELECT id FROM usuarios WHERE lower(email) = lower(a.dados->'de'->>'dono'))) ELSE a.dados->'de' END,
    'para', CASE WHEN a.dados->'para' ? 'dono' THEN (a.dados->'para') - 'dono'
        || jsonb_build_object('donoId', (SELECT id FROM usuarios WHERE lower(email) = lower(a.dados->'para'->>'dono'))) ELSE a.dados->'para' END))
WHERE acao IN ('empresa.criou', 'empresa.trocou_dono');

-- +goose Down
UPDATE auditoria SET usuario_id = NULL WHERE usuario_id NOT IN (SELECT id FROM usuarios);
ALTER TABLE auditoria ADD CONSTRAINT auditoria_usuario_id_fkey FOREIGN KEY (usuario_id) REFERENCES usuarios (id);
