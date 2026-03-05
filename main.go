package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"time"
)

var (
	cep 	   = flag.String("cep", "", "CEP para consulta")
	timeout = flag.Duration("timeout", 1*time.Second, "Timeout para as requisições (ex: 1s, 500ms)")
	runWithError = flag.Bool("error", false, "Simular erro nas 2 apis para testar o cenário de falha")
	viaCepError = flag.Bool("viaCepError", false, "Simular erro na API ViaCep")
	brasilApiError = flag.Bool("brasilApiError", false, "Simular erro na API BrasilAPI")
)

func main() {

	flag.Parse()

	if *cep == "" {
		fmt.Println("Por favor, forneça um CEP usando a flag -cep")
		return
	}


	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	getCepInfo(ctx, *cep)
}


func getCepInfo(ctx context.Context, cep string) {

	c := make(chan string)
	ec := make(chan error)

	go fetchFromViaCep(ctx, c, ec, cep)
	go fetchFromBrasilApi(ctx, c, ec, cep)

	errCount := 0
	for {
		select {
		case res := <-c:
			fmt.Printf("Received response: %s\n", res)
			return
		case err := <-ec:
			fmt.Printf("Received error: %s\n", err)
			errCount++
			if errCount == 2 {
				fmt.Println("Both APIs failed to respond successfully.")
				return
			}
		case <-ctx.Done():
			fmt.Println("Request timed out.")
			return
		}
	}

}


func fetchFromBrasilApi(ctx context.Context, c chan<- string, ec chan<- error, cep string) {
	fmt.Printf("Fetching from BrasilAPI for CEP: %s\n", cep)
	url := "https://brasilapi.com.br/api/cep/v1/" + cep
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if *brasilApiError || *runWithError {
		err = fmt.Errorf("Simulated error for BrasilAPI")
	}
	if err != nil {
		ec <- fmt.Errorf("Error creating request for BrasilAPI: %w", err)
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		ec <- fmt.Errorf("Error making request to BrasilAPI: %w", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		ec <- fmt.Errorf("Received non-2xx status code from BrasilAPI: %d", resp.StatusCode)
		return
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		ec <- fmt.Errorf("Error reading response from BrasilAPI: %w", err)
		return
	}

	b = append([]byte("BrasilAPI: "), b...)

	c <- string(b)
}

func fetchFromViaCep(ctx context.Context, c chan<- string, ec chan<- error, cep string) {
	fmt.Printf("Fetching from ViaCep for CEP: %s\n", cep)
	url := "http://viacep.com.br/ws/" + cep + "/json/"
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if *viaCepError || *runWithError {
		err = fmt.Errorf("Simulated error for ViaCep")
	}
	if err != nil {
		ec <- fmt.Errorf("Error creating request for ViaCep: %w", err)
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		ec <- fmt.Errorf("Error making request to ViaCep: %w", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		ec <- fmt.Errorf("Received non-2xx status code from ViaCep: %d", resp.StatusCode)
		return
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		ec <- fmt.Errorf("Error reading response from ViaCep: %w", err)
		return
	}

	b = append([]byte("ViaCep: "), b...)	

	c <- string(b)
}
