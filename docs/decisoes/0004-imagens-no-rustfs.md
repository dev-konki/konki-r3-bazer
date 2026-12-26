# 0004: Imagens no RustFS

- **Data:** 2026-12-26
- **Situação:** aceita e implementada em `backend/internal/imagens`

## Contexto

As lojas enviam fotos dos produtos e o logotipo. Esses arquivos não devem ficar no PostgreSQL nem no disco da API, que precisa poder ser recriada ou multiplicada sem perder nada.

## Decisão

- **As imagens ficam no RustFS**, hospedado por nós. Ele é de código aberto (Apache 2.0) e usa o protocolo S3.
- **O código só usa o protocolo S3**, com um cliente comum, sem recursos exclusivos do RustFS. Trocar por outro serviço S3 é copiar os arquivos e mudar a configuração.
- **O banco guarda só a chave do arquivo**, como já prevê `produto_imagens.arquivo`, nunca o endereço completo.
- **O RustFS não fica exposto à internet**, nem o painel de administração dele. O envio passa pela API, que confere o acesso à loja, o tipo e o tamanho.
- **A API gera a imagem de novo**, em JPEG, com o lado maior de 400, 900 e 1600 pixels. O logotipo só tem a de 400. Isso deixa as páginas leves e descarta conteúdo indevido e dados como a localização da foto.
- **Cada arquivo tem um nome novo e nunca é alterado**, para o navegador poder guardá-lo por muito tempo.

## Consequências

- É mais um serviço para manter, com cópia de segurança própria: a do PostgreSQL não inclui as fotos.
- O RustFS é novo: a versão 1.0 é de setembro de 2026, e houve falhas de segurança ao longo do ano. Usar uma versão estável fixada (hoje a 1.1.0, que corrige as falhas divulgadas em 21/12/2026), conferir os avisos de segurança antes da publicação e mantê-lo atualizado.
- São aceitos JPG, PNG e WebP de até 10 MB. O original não é guardado.
- Fundos transparentes ficam brancos, e fotos com cores além do padrão da web podem perder um pouco de intensidade.
- Quem tem o endereço de uma imagem continua a vê-la mesmo com a loja escondida. Os endereços não podem ser adivinhados.
