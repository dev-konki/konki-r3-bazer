package zitadel

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// bancoDeEventos cria um banco só com a tabela de eventos, como no Zitadel 4.23.
func bancoDeEventos(t *testing.T) *pgxpool.Pool {
	t.Helper()
	base := os.Getenv("DATABASE_URL")
	if base == "" {
		t.Skip("DATABASE_URL não definida: rode com `task check`")
	}
	abrir := func(endereco string) *pgxpool.Pool {
		db, err := pgxpool.New(t.Context(), endereco)
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	principal := abrir(base)
	nome := "teste_" + strings.ToLower(rand.Text())
	if _, err := principal.Exec(t.Context(), "CREATE DATABASE "+nome); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + nome
	db := abrir(u.String())
	t.Cleanup(func() {
		db.Close()
		// O contexto do teste já terminou aqui.
		if _, err := principal.Exec(context.Background(), "DROP DATABASE "+nome); err != nil {
			t.Error(err)
		}
		principal.Close()
	})
	if _, err := db.Exec(t.Context(), `
		CREATE SCHEMA eventstore;
		CREATE TABLE eventstore.events2 (
			instance_id text NOT NULL, aggregate_type text NOT NULL, aggregate_id text NOT NULL, event_type text NOT NULL,
			sequence bigint NOT NULL, payload jsonb, position numeric NOT NULL,
			PRIMARY KEY (instance_id, aggregate_type, aggregate_id, sequence)
		);
		INSERT INTO eventstore.events2 (instance_id, aggregate_type, aggregate_id, event_type, sequence, position, payload) VALUES
		-- Excluída
		('i', 'user', 'ana', 'user.human.added', 1, 1, '{"email":"ana@x.com","userName":"ana@x.com","firstName":"Ana","encodedHash":"HASH-ana"}'),
		('i', 'user', 'ana', 'user.human.email.verified', 2, 2, NULL),
		('i', 'user', 'ana', 'user.human.passwordless.token.added', 3, 3, '{"webAuthNTokenId":"chave-1","challenge":"SEGREDO-ana"}'),
		('i', 'session', 's-ana', 'session.added', 1, 4, '{"user_agent":{"ip":"10.0.0.1"}}'),
		('i', 'session', 's-ana', 'session.user.checked', 2, 5, '{"userID":"ana"}'),
		('i', 'oidc_session', 'o-ana', 'oidc_session.added', 1, 6, '{"userID":"ana","sessionID":"s-ana","userAgent":{"ip":"10.0.0.1"}}'),
		('i', 'user', 'ana', 'user.removed', 4, 7, NULL),
		-- Continua com a conta
		('i', 'user', 'bia', 'user.human.added', 1, 8, '{"email":"bia@x.com"}'),
		('i', 'session', 's-bia', 'session.added', 1, 9, '{"user_agent":{"ip":"10.0.0.2"}}'),
		('i', 'session', 's-bia', 'session.user.checked', 2, 10, '{"userID":"bia"}'),
		-- O mesmo id em outra instância é outra pessoa
		('j', 'user', 'ana', 'user.human.added', 1, 11, '{"email":"outra@x.com"}'),
		('j', 'session', 's-ana', 'session.added', 1, 12, '{"user_agent":{"ip":"10.0.0.4"}}'),
		('j', 'session', 's-ana', 'session.user.checked', 2, 13, '{"userID":"ana"}'),
		-- Excluída e criada de novo com o mesmo id: só o que veio antes é limpo
		('i', 'user', 'caio', 'user.human.added', 1, 14, '{"email":"velho@x.com"}'),
		('i', 'user', 'caio', 'user.removed', 2, 15, NULL),
		('i', 'user', 'caio', 'user.human.added', 3, 16, '{"email":"novo@x.com"}'),
		('i', 'session', 's-caio', 'session.added', 1, 17, '{"user_agent":{"ip":"10.0.0.3"}}'),
		('i', 'session', 's-caio', 'session.user.checked', 2, 18, '{"userID":"caio"}'),
		('i', 'oidc_session', 'o-caio', 'oidc_session.added', 1, 19, '{"userID":"caio","userAgent":{"ip":"10.0.0.3"}}')`); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestLimparExcluidos(t *testing.T) {
	db := bancoDeEventos(t)
	n, err := LimparExcluidos(t.Context(), db)
	if err != nil || n != 5 {
		t.Fatalf("limpou %d eventos, %v; esperado 5", n, err)
	}
	var tudo string
	var linhas int
	if err := db.QueryRow(t.Context(), `SELECT string_agg(COALESCE(payload::text, ''), ' '), count(*) FROM eventstore.events2`).Scan(&tudo, &linhas); err != nil {
		t.Fatal(err)
	}
	for _, x := range []string{"ana@x.com", "Ana", "HASH-ana", "SEGREDO-ana", "10.0.0.1", "velho@x.com"} {
		if strings.Contains(tudo, x) {
			t.Errorf("ficou %q", x)
		}
	}
	for _, x := range []string{"bia@x.com", "10.0.0.2", "outra@x.com", "10.0.0.4", "novo@x.com", "10.0.0.3", "chave-1"} {
		if !strings.Contains(tudo, x) {
			t.Errorf("apagou %q", x)
		}
	}
	// O Zitadel conta os eventos de cada posição: nenhum pode sumir.
	if linhas != 19 {
		t.Errorf("%d eventos, esperado 19", linhas)
	}
	if n, err := LimparExcluidos(t.Context(), db); err != nil || n != 0 {
		t.Errorf("a segunda vez limpou %d, %v", n, err)
	}
}
