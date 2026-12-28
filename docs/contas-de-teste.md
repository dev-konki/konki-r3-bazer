# Contas de teste

> **Só para desenvolvimento.** Estas senhas são públicas para quem tem o código. Nunca as use em um servidor.

## Sistema

Entre em http://localhost:3000/entrar, como lojista, menos a Carla. A senha de todas é `Konki-dev-2026`.

| E-mail | Pessoa | Acesso |
|---|---|---|
| `rita@exemplo.com` | Rita Campos | Administra a plataforma |
| `helena@exemplo.com` | Helena Prado | Administra a plataforma e é dona de Ateliê Aurora, Trilho Street e Primeiro Passo |
| `otavio@exemplo.com` | Otávio Reis | Dono da Alfaia |
| `davi@exemplo.com` | Davi Rocha | Equipe da Trilho Street: edita e publica produtos |
| `noa@exemplo.com` | Noa Martins | Modera a plataforma, sem administrar |
| `carla@exemplo.com` | Carla Dias | Cliente. Entre como cliente |

Para criá-las, rode `task identidade:teste` com o `task dev` no ar. Contas que já existem não são alteradas.

No primeiro acesso, o site pede o aceite dos termos de uso, menos a quem administra ou só modera a plataforma.

Para testar o cadastro de um cliente, escolha "Entrar como cliente" e crie a conta. O código de confirmação chega ao Mailpit.

Para testar um convite, use a tela **Equipe**. Para convidar quem modera, entre como administrador e use **Moderação › Equipe**. Para convidar quem administra a plataforma, rode `task identidade:admin -- "Nome" email`.

## Serviços

| Serviço | Endereço | Usuário | Senha |
|---|---|---|---|
| Mailpit (e-mails de teste) | http://localhost:8025 | não pede | não pede |
| Zitadel (administração) | http://localhost:8081/ui/console | `zitadel-admin@konki.localhost` | `Konki-dev-2026` |
| PostgreSQL | `localhost:5432`, banco `konki_lojas` | `konki` | `konki` |

Os valores do PostgreSQL vêm do `.env`. O endereço e as portas podem mudar por lá.
