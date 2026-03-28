# URL SHORTER
Projeto para encurtar URLs em Go 1.25.0 + SQLite3

## Requisitos
### Requisitos funcionais
- O projeto deve criar uma URL e hashear ela em uma URL falsa.
- Ao fazer o redirect, deve enviar o usuário para a URL real.
- Deve ser possível deletar uma URL.
- Deve ser possível atualizar uma URL.
- Deve ser possível buscar todas as URLs.

### Requisitos não-funcionais
- A URL deve ser a menor possível (máx.: 8 caractéres, min.: 4)
- Caso seja muito requisitada, deve criar um cache contendo essa URL.
- Deve suportar grandes cargas de leitura para cada requisição de escrita. 

## Rodando projeto

### Docker

#### build
```bash
docker build -t url_shorter_go . --no-cache
```
#### run
```bash
docker run -p 8080:8080 --env-file .env url_shorter_go
```

### Nativo
```bash
go run main.go
```
