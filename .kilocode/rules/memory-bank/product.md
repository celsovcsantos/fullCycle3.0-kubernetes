# Produto: GoServer

## Visão Geral

O GoServer é um servidor web minimalista desenvolvido em Go. Sua função é responder a requisições HTTP com mensagens personalizadas.
- Na rota `/`, ele exibe uma saudação que utiliza as variáveis de ambiente `NAME` e `AGE`.
- Na rota `/configmap`, ele exibe conteúdo lido a partir de um volume de `ConfigMap` montado no sistema de arquivos do container.

## Problema que Resolve

Este projeto serve como um exemplo prático para demonstrar os seguintes conceitos:
- Desenvolvimento de um serviço web em Go que interage com o ambiente do container.
- Leitura de variáveis de ambiente para configuração dinâmica.
- Leitura de `ConfigMaps` do Kubernetes como arquivos no sistema de arquivos.
- Containerização de uma aplicação Go utilizando Docker.
- Implantação e gerenciamento da aplicação em um cluster Kubernetes, incluindo configuração e exposição de serviços.

## Como Funciona

1.  **Servidor HTTP**: O arquivo `server.go` inicia um servidor HTTP que escuta em uma porta definida pela variável de ambiente `PORT` (padrão: 8000).
2.  **Handlers**:
    *   A rota `/` é tratada pela função `Hello`, que retorna uma mensagem HTML personalizada com o nome e a idade obtidos das variáveis de ambiente `NAME` e `AGE`.
    *   A rota `/configmap` é tratada pela função `ConfigMap`, que lê e exibe o conteúdo do arquivo `/go/myfamily/family.txt`, injetado via `ConfigMap`.
3.  **Container**: O `Dockerfile` define os passos para construir uma imagem Docker da aplicação. Ele compila o código-fonte e define o executável `server` como o comando de inicialização.
4.  **Orquestração**: A pasta `k8s` contém os manifestos do Kubernetes:
    *   `configmap-env.yaml` e `configmap-family.yaml`: Definem os `ConfigMaps` para as variáveis de ambiente e para o volume de dados.
    *   `deployment.yaml`: Gerencia a implantação dos Pods, injeta as variáveis de ambiente usando `envFrom` e monta o `ConfigMap` `configmap-family` como um volume.
    *   `service.yaml`: Expõe o `Deployment` como um serviço de rede interno (`ClusterIP`), mapeando a porta 80 do serviço para a porta do container.