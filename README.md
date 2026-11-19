# Organizer

O Organizer monitora novos arquivos em `~/Downloads` e usa o nome do arquivo para escolher o destino. Ele não organiza arquivos que já estavam lá quando o monitoramento começou.

| Arquivos | Destino padrão |
| --- | --- |
| ZIP, 7z, RAR, TAR e compactados como `.tar.gz` | `~/Downloads/Compactados` |
| AppImages | `~/Downloads/AppImages` |
| Scripts `.sh`, `.bash` e `.zsh` | `~/Downloads/Scripts` |
| DOC, DOCX e ODT | `~/Documentos/Docs` |
| XLS, XLSX, CSV e ODS | `~/Documentos/sheets` |
| PDF | `~/Documentos/pdf` |
| Arquivos de ambiente | Ficam onde estão; com `organize_env: true`, vão para `~/Downloads/Env` |

Imagens, vídeos, músicas e apresentações mantêm os destinos anteriores. Ao mudar `watch_dir`, os destinos padrão de compactados, AppImages, scripts e arquivos de ambiente acompanham a pasta monitorada. A comparação de extensões ignora maiúsculas e minúsculas. Se houver duas regras aplicáveis, como `tar.gz` e `gz`, vale a mais específica.

Veja [config.example.yaml](config.example.yaml) para personalizar as regras. Destinos definidos no seu YAML substituem só as extensões que você declarou. Se a configuração antiga ainda tiver `default_destination: ~/Downloads/others`, apague essa linha ou troque o valor por `""` para deixar arquivos desconhecidos no lugar.

Arquivos como `.env`, `.env.local` e `project.env` só são movidos com `organize_env: true`. A operação usa apenas o nome e exige um diretório de destino privado, no mesmo sistema de arquivos; o Organizer não abre nem copia o conteúdo desses arquivos.

Para instalar o binário localmente, rode `make install`. Use `organizer init` para criar os diretórios e `organizer watch` para iniciar o monitoramento.

## Validação local e hooks

Execute `./scripts/validate-local.sh` antes de enviar alterações. O hook `pre-commit` executa essa validação e o hook `commit-msg` exige `feat: Short description`, `fix: Short description` ou `ci: Short description`. Instale os hooks com `git config core.hooksPath .githooks`. Este projeto não possui exigência de cobertura configurada além dos comandos existentes. A ausência de CI de testes é intencional; qualquer deploy permanece exclusivo da branch `main` quando configurado.
