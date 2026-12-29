package main

import (
	"bytes"
	"context"
	_ "embed"
	"net/http"

	"konkilojaslocais/backend/internal/zitadel"
)

// O nome como aparece no cabeçalho do site: Bricolage Grotesque, peso 700. O original é o logo.svg; daqui sai
// o PNG, 4 vezes maior, porque o Gmail e outros leitores de e-mail não mostram SVG.
//
//go:embed logo.png
var logo []byte

// As cores são as de frontend/app/assets/css/main.css. O site não tem tema escuro.
var cores = zitadel.M{
	"primaryColor": "#1a1a1a", "backgroundColor": "#ffffff", "fontColor": "#1a1a1a", "warnColor": "#c4161c",
	"primaryColorDark": "#1a1a1a", "backgroundColorDark": "#ffffff", "fontColorDark": "#1a1a1a", "warnColorDark": "#c4161c",
	"themeMode": "THEME_MODE_LIGHT", "disableWatermark": true, "hideLoginNameSuffix": true,
}

// Os textos do Zitadel em português que citam o nome dele ou confundem quem usa a Konki, onde se entra pelo e-mail.
var textos = zitadel.M{
	"common": zitadel.M{"title": "Entrar na Konki"},
	"loginname": zitadel.M{
		"title": "Entrar na Konki", "description": "Use o e-mail da sua conta.", "register": "Criar conta",
		"labels": zitadel.M{"loginname": "E-mail", "username": "E-mail", "usernameOrEmail": "E-mail"},
	},
	"password": zitadel.M{"verify": zitadel.M{
		"description": "Digite a sua senha.", "resetPassword": "Esqueci a senha",
		"info": zitadel.M{"passwordResetSent": "Enviamos um e-mail para você criar outra senha."},
	}},
	"register": zitadel.M{"title": "Criar conta", "description": "Crie sua conta na Konki.", "selectMethod": "Como você quer entrar nas próximas vezes?"},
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
		if err := z.EnviarArquivo(ctx, "/assets/v1/instance/policy/label/logo", "logo.png", "image/png", logo); err != nil {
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
