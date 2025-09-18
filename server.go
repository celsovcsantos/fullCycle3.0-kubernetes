package main

// Este programa Go implementa um servidor HTTP simples.
// Ele escuta na porta 8000 e responde a todas as requisições
// na rota raiz ("/") com uma mensagem de saudação personalizada,
// utilizando variáveis de ambiente para o nome e a idade.

import (
	"fmt" // Pacote para formatação de E/S, usado para imprimir a resposta HTTP
	"log"
	"net/http" // Pacote para implementar funcionalidades de servidor e cliente HTTP
	"os"       // Pacote para interagir com o sistema operacional, usado para obter variáveis de ambiente
)

// main é a função de entrada do programa.
// Ela configura um servidor HTTP para escutar na porta 8000
// e mapeia a rota raiz ("/") para a função Hello.
func main() {
	// Registra o manipulador (handler) para a rota raiz.
	// Todas as requisições para "/" serão processadas pela função Hello.
	http.HandleFunc("/configmap", ConfigMap)
	http.HandleFunc("/", Hello)

	// Inicia o servidor HTTP na porta 8000.
	// O segundo argumento (nil) indica que o manipulador padrão (DefaultServeMux) será usado.
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = ":8000" // Porta padrão se a variável de ambiente PORT não for definida
	}
	fmt.Println("Servidor iniciado na porta " + porta)
	err := http.ListenAndServe(porta, nil)
	if err != nil {
		fmt.Printf("Erro ao iniciar o servidor: %v\n", err)
	}
}

// Hello é o manipulador de requisições HTTP para a rota raiz.
// Ele escreve uma resposta HTML simples no ResponseWriter.
// A mensagem de saudação é personalizada com base nas variáveis de ambiente "NAME" e "AGE".
func Hello(w http.ResponseWriter, r *http.Request) {
	// Obtém o valor da variável de ambiente "NAME".
	// Se a variável não estiver definida, uma string vazia será usada.
	name := os.Getenv("NAME")
	if name == "" {
		name = "Mundo" // Valor padrão se NAME não for definido
	}

	// Obtém o valor da variável de ambiente "AGE".
	// Se a variável não estiver definida, uma string vazia será usada.
	age := os.Getenv("AGE")
	if age == "" {
		age = "desconhecida" // Valor padrão se AGE não for definido
	}

	// Define o tipo de conteúdo da resposta como HTML.
	w.Header().Set("Content-Type", "text/html")

	// Escreve a resposta HTML formatada no ResponseWriter.
	// A mensagem inclui o nome e a idade obtidos das variáveis de ambiente.
	fmt.Fprintf(w, "<h1>Hello %s!!!</h1><h2>Age: %s</h2>", name, age)
}

func ConfigMap(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile("/go/myfamily/family.txt")
	if err != nil {
		log.Fatalf("Erro ao ler o arquivo", err)
		return
	}
	fmt.Fprintf(w, "My family: %s", string(data))
}
