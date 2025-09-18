# Usa a imagem oficial do Go versão 1.15 como base para o build.
# Esta imagem já contém o ambiente Go necessário para compilar a aplicação.
FROM golang:1.22

# Copia todo o conteúdo do diretório atual (onde o Dockerfile está localizado)
# para o diretório de trabalho dentro do container.
# Isso inclui o arquivo server.go e quaisquer outras dependências.
COPY . .

# Compila o código-fonte Go (server.go) em um executável binário chamado 'server'.
# O executável será criado no diretório de trabalho do container.
RUN GO111MODULE=off go build -o server .

# Define o comando que será executado quando o container for iniciado.
# Neste caso, ele executa o binário 'server' que foi compilado anteriormente.
CMD ["./server"]