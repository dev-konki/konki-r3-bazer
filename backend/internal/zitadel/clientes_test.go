package zitadel

import "testing"

func TestPerfil(t *testing.T) {
	z, pedidos := falso(t, map[string]resposta{
		"/oidc/v1/userinfo": {200, `{"sub":"1","name":"Ana","email":"ana@x.com","email_verified":true,"urn:zitadel:iam:user:resourceowner:id":"9"}`},
	})
	p, err := z.Perfil(t.Context(), "dela")
	if err != nil || p.Nome != "Ana" || p.Email != "ana@x.com" || !p.Confirmado || p.Organizacao != "9" {
		t.Errorf("perfil = %+v, %v", p, err)
	}
	if a := (*pedidos)[0].cab.Get("Authorization"); a != "Bearer dela" {
		t.Errorf("usou outro token: %s", a)
	}
}

func TestExcluir(t *testing.T) {
	const rota = "/zitadel.user.v2.UserService/DeleteUser"
	for status, falha := range map[int]bool{200: false, 404: false, 403: true, 500: true} {
		z, pedidos := falso(t, map[string]resposta{rota: {status, `{"code":"x","message":"y"}`}})
		if err := z.Excluir(t.Context(), "id-1"); (err != nil) != falha {
			t.Errorf("%d = %v", status, err)
		}
		if (*pedidos)[0].corpo["userId"] != "id-1" {
			t.Errorf("corpo = %v", (*pedidos)[0].corpo)
		}
	}
}
