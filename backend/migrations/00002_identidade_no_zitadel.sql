-- +goose Up
-- O Zitadel guarda a senha. O id daqui é também o id da pessoa lá.
ALTER TABLE usuarios DROP COLUMN senha_hash;
-- Nulo enquanto o convite não for aceito.
ALTER TABLE usuarios ADD COLUMN primeiro_acesso_em timestamptz;

ALTER TABLE loja_usuarios ADD COLUMN bloqueado boolean NOT NULL DEFAULT false;
ALTER TABLE loja_usuarios DROP CONSTRAINT loja_usuarios_permissoes_check;
ALTER TABLE loja_usuarios ADD CONSTRAINT loja_usuarios_permissoes_check CHECK (
    permissoes <@ ARRAY[
        'produtos.editar', 'produtos.publicar', 'loja.editar',
        'descontos.gerenciar', 'equipe.gerenciar', 'relatorios.ver'
    ]
);

-- +goose Down
UPDATE loja_usuarios SET permissoes = array_remove(array_remove(permissoes, 'descontos.gerenciar'), 'relatorios.ver');
ALTER TABLE loja_usuarios DROP CONSTRAINT loja_usuarios_permissoes_check;
ALTER TABLE loja_usuarios ADD CONSTRAINT loja_usuarios_permissoes_check CHECK (
    permissoes <@ ARRAY['produtos.editar', 'produtos.publicar', 'loja.editar', 'equipe.gerenciar']
);
ALTER TABLE loja_usuarios DROP COLUMN bloqueado;
ALTER TABLE usuarios DROP COLUMN primeiro_acesso_em;
ALTER TABLE usuarios ADD COLUMN senha_hash text NOT NULL DEFAULT '';
ALTER TABLE usuarios ALTER COLUMN senha_hash DROP DEFAULT;
