
## Validação local e hooks

Execute `./scripts/validate-local.sh` antes de enviar alterações. O hook `pre-commit` executa essa validação e o hook `commit-msg` exige `feat: Short description`, `fix: Short description` ou `ci: Short description`. Instale os hooks com `git config core.hooksPath .githooks`. Este projeto não possui exigência de cobertura configurada além dos comandos existentes. A ausência de CI de testes é intencional; qualquer deploy permanece exclusivo da branch `main` quando configurado.
