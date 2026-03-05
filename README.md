# CEP Race (BrasilAPI vs ViaCEP)

Aplicação em Go que consulta duas APIs de CEP em paralelo e retorna a primeira resposta bem-sucedida:

- `https://brasilapi.com.br/api/cep/v1/{cep}`
- `http://viacep.com.br/ws/{cep}/json/`

Se ambas falharem, exibe erro.  
Se o tempo limite for atingido, exibe timeout.

## Requisitos

- Go `1.26.0` (ou `1.26.x`) instalado
- `make` (opcional, para usar os atalhos do `Makefile`)

Se você usa `asdf`, este projeto já possui `.tool-versions`.  
Basta rodar:

```bash
asdf install
```

Disponível em: https://asdf-vm.com/

## All

```bash
make all
```

Roda todas as execuções planejadas.

## Build

```bash
make build
```

ou

```bash
go build -o cep main.go
```

Gera o binário `./cep`.

## Execução

```bash
make run
```

Por padrão, o `Makefile` usa `CEP=89874000`.  
Para informar outro CEP pelo terminal:

```bash
make run CEP=<seu-cep>
```

Ou diretamente:

```bash
./cep -cep <seu-cep>
```

## Observação importante

O CEP agora é obrigatório via flag `-cep` na aplicação, ou com CEP=<seu-cep> com Makefile.

## Flags disponíveis

- `-timeout` (default: `1s`)
  Define o timeout global das duas requisições.
- `-error` (default: `false`)
  Simula erro nas duas APIs.
- `-viaCepError` (default: `false`)
  Simula erro apenas na ViaCEP.
- `-brasilApiError` (default: `false`)
  Simula erro apenas na BrasilAPI.

Exemplo com timeout customizado:

```bash
./cep -cep <seu-cep> -timeout 500ms
```

## Cenários de teste (Makefile)

```bash
make run CEP=<seu-cep>             # run padrão
make timeout CEP=<seu-cep>         # força timeout com -timeout 1ms
make error CEP=<seu-cep>           # simula erro nas duas APIs
make viaCepError CEP=<seu-cep>     # simula erro na ViaCEP
make brasilApiError CEP=<seu-cep>  # simula erro na BrasilAPI
make all CEP=<seu-cep>             # executa: build, run, timeout, error, viaCepError, brasilApiError
```
