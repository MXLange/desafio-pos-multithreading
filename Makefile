CEP ?=

build:
	@echo "\033[1;34m########################### BUILD ###########################\033[0m"
	go build -o cep main.go

run:
	@echo "\033[1;32m########################### RUN ###########################\033[0m"
	@echo "\033[1;32m Esse é o teste de execução normal, a api que retornar primeiro vence.\033[0m"
	./cep -cep $(CEP)

timeout:
	@echo "\033[1;33m########################### TIMEOUT ###########################\033[0m"
	@echo "\033[1;33m Esse é o teste de timeout vamos rodar com 1ms, para que não de tempo de resposta.\033[0m"
	./cep -cep $(CEP) -timeout 1ms

error:
	@echo "\033[1;31m########################### ERROR ###########################\033[0m"
	@echo "\033[1;31m Esse é o teste de erro, vamos simular um erro na execução das duas chamadas.\033[0m"
	./cep -cep $(CEP) -error true

viaCepError:
	@echo "\033[1;35m########################### VIA CEP ERROR ###########################\033[0m"
	@echo "\033[1;35m Esse é o teste de erro na API Via CEP, o retorno deve ser da API Brasil.\033[0m"
	./cep -cep $(CEP) -viaCepError true

brasilApiError:
	@echo "\033[1;36m########################### BRASIL API ERROR ###########################\033[0m"
	@echo "\033[1;36m Esse é o teste de erro na API Brasil, o retorno deve ser da API Via CEP.\033[0m"
	./cep -cep $(CEP) -brasilApiError true

all: build run timeout error viaCepError brasilApiError clean

clean:
	@echo "\033[1;90m########################### CLEAN ###########################\033[0m"
	rm -f cep