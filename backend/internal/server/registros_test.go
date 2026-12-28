package server

import (
	"net/http/httptest"
	"strings"
	"testing"

	"konkilojaslocais/backend/internal/auditoria"
	"konkilojaslocais/backend/internal/registros"
)

func (c *cenario) registrar(chave, corpo string, quer int) {
	c.t.Helper()
	req := httptest.NewRequest("POST", "/registros", strings.NewReader(corpo))
	req.Header.Set("X-Chave-Do-Site", chave)
	// Estar logado não substitui a chave.
	req.Header.Set("Authorization", "Bearer "+dona)
	rec := httptest.NewRecorder()
	c.api.ServeHTTP(rec, req)
	if rec.Code != quer {
		c.t.Errorf("registros com a chave %q = %d, esperado %d: %s", chave, rec.Code, quer, rec.Body)
	}
}

func TestRegistrosDeAcesso(t *testing.T) {
	c := novoCenario(t)
	const um = `[{"quando":"2026-12-27T10:00:00Z","ip":"203.0.113.7","porta":50123}]`
	c.registrar("", um, 403)
	c.registrar("errada", um, 403)
	c.registrar(chaveDoSite, `{`, 422)
	if n := c.contar(`SELECT count(*) FROM registros_de_acesso`); n != 0 {
		t.Fatalf("%d registros sem permissão", n)
	}

	c.registrar(chaveDoSite, `[]`, 204)
	c.registrar(chaveDoSite, um, 204)
	// O que vem errado não impede o resto.
	c.registrar(chaveDoSite, `[
		{"quando":"2026-12-27T10:01:00Z","ip":"::ffff:203.0.113.8","porta":0},
		{"quando":"2026-12-27T10:01:00Z","ip":"nada","porta":1},
		{"ip":"203.0.113.9","porta":1},
		{"quando":"2026-12-27T10:01:00Z","ip":"2001:db8::1","porta":70000}]`, 204)
	if n := c.contar(`SELECT count(*) FROM registros_de_acesso`); n != 3 {
		t.Errorf("%d registros, esperado 3", n)
	}
	if n := c.contar(`SELECT count(*) FROM registros_de_acesso WHERE (ip, porta) = ('203.0.113.7', 50123) AND quando = '2026-12-27T10:00:00Z'`); n != 1 {
		t.Error("o primeiro não foi gravado como veio")
	}
	if n := c.contar(`SELECT count(*) FROM registros_de_acesso WHERE ip IN ('203.0.113.8', '2001:db8::1') AND porta IS NULL`); n != 2 {
		t.Error("IPv4 em forma de IPv6 ou porta desconhecida")
	}
}

func TestSemChaveNinguemRegistra(t *testing.T) {
	c := cenario{t: t, api: (&Servidor{}).Rotas()}
	c.registrar("", `[]`, 403)
}

func TestApagarRegistrosAntigos(t *testing.T) {
	c := novoCenario(t)
	if _, err := c.db.Exec(t.Context(), `INSERT INTO registros_de_acesso (quando, ip) VALUES
		(now() - interval '6 months 1 hour', '203.0.113.1'), (now() - interval '6 months' + interval '1 hour', '203.0.113.2'), (now(), '203.0.113.3')`); err != nil {
		t.Fatal(err)
	}
	if n, err := registros.Novos(c.db).ApagarAntigos(t.Context()); err != nil || n != 1 {
		t.Errorf("apagou %d, %v; esperado 1", n, err)
	}
	if n := c.contar(`SELECT count(*) FROM registros_de_acesso WHERE ip = '203.0.113.1'`); n != 0 {
		t.Error("ficou o antigo")
	}
}

func TestApagarHistoricoAntigo(t *testing.T) {
	c := novoCenario(t)
	c.executar(`INSERT INTO auditoria (acao, criado_em) VALUES
		('antiga', now() - interval '2 years 1 hour'), ('no.prazo', now() - interval '2 years' + interval '1 hour'), ('nova', now())`)
	if n, err := auditoria.ApagarAntigos(t.Context(), c.db); err != nil || n != 1 {
		t.Errorf("apagou %d, %v; esperado 1", n, err)
	}
	if n := c.contar(`SELECT count(*) FROM auditoria WHERE acao = 'antiga'`); n != 0 {
		t.Error("ficou a antiga")
	}
}
