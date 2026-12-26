package main

import (
	"bytes"
	"context"
	_ "embed"
	"net/http"

	"konkilojaslocais/backend/internal/zitadel"
)

// O nome como aparece no cabeçalho do site: Bricolage Grotesque, peso 700, já em curvas.
//
//go:embed logo.svg
var logo []byte

// As cores são as de frontend/app/assets/css/main.css. O site não tem tema escuro.
var cores = zitadel.M{
	"primaryColor": "#2b3fd1", "backgroundColor": "#ffffff", "fontColor": "#16213a", "warnColor": "#b3261e",
	"primaryColorDark": "#2b3fd1", "backgroundColorDark": "#ffffff", "fontColorDark": "#16213a", "warnColorDark": "#b3261e",
	"themeMode": "THEME_MODE_LIGHT", "disableWatermark": true, "hideLoginNameSuffix": true,
}

// Os textos do Zitadel em português que citam o nome dele.
var textos = zitadel.M{
	"common":   zitadel.M{"title": "Entrar na Konki"},
	"register": zitadel.M{"description": "Crie sua conta na Konki."},
	"device": zitadel.M{"request": zitadel.M{"disclaimer": "Ao clicar em Permitir, você autoriza {appName} e a Konki a usar suas informações " +
		"de acordo com os respectivos termos de uso e políticas de privacidade. Você pode revogar este acesso a qualquer momento."}},
}

// aplicarMarca deixa a tela de login e os e-mails com a aparência da Konki. Só envia o que mudou.
func aplicarMarca(ctx context.Context, z *zitadel.Cliente, orgs ...string) error {
	const regra = "/admin/v1/policies/label"
	var atual struct{ Policy zitadel.M }
	if err := z.REST(ctx, http.MethodGet, regra, nil, &atual); err != nil {
		return err
	}
	mudou := false
	for nome, valor := range cores {
		if atual.Policy[nome] != valor {
			if err := z.REST(ctx, http.MethodPut, regra, cores, nil); err != nil {
				return err
			}
			mudou = true
			break
		}
	}
	publicado := []byte{}
	if endereco, _ := atual.Policy["logoUrl"].(string); endereco != "" {
		var err error
		if publicado, err = z.Baixar(ctx, endereco); err != nil {
			return err
		}
	}
	if !bytes.Equal(publicado, logo) {
		if err := z.EnviarArquivo(ctx, "/assets/v1/instance/policy/label/logo", "logo.svg", "image/svg+xml", logo); err != nil {
			return err
		}
		mudou = true
	}
	if mudou {
		// Até aqui é um rascunho. Isto o publica.
		if err := z.REST(ctx, http.MethodPost, regra+"/_activate", zitadel.M{}, nil); err != nil {
			return err
		}
	}
	// Por organização: a tela de login não herda os textos definidos para todas.
	for _, org := range orgs {
		if err := z.Chamar(ctx, "settings.v2.SettingsService/SetHostedLoginTranslation",
			zitadel.M{"organizationId": org, "locale": "pt", "translations": textos}, nil); err != nil {
			return err
		}
	}
	return nil
}
