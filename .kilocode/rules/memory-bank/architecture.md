# Arquitetura: GoServer

## Visão Geral

A arquitetura do GoServer é projetada para ser simples e demonstrativa, focando na clareza e na facilidade de entendimento dos processos de containerização e orquestração.

## Componentes

1.  **Aplicação (GoServer)**
    *   **Localização**: [`server.go`](./server.go:1)
    *   **Descrição**: Um servidor HTTP monolítico escrito em Go. Ele expõe uma porta configurável (padrão: 8000) e possui dois endpoints:
        *   `/`: Responde com uma saudação personalizada usando as variáveis de ambiente `NAME` e `AGE`.
        *   `/configmap`: Exibe o conteúdo de um arquivo injetado via `ConfigMap`.

2.  **Container (Docker)**
    *   **Localização**: [`Dockerfile`](./Dockerfile:1)
    *   **Descrição**: A imagem Docker é construída a partir de uma imagem base oficial do Go. O processo de build compila o código-fonte em um executável estático chamado `server`.

3.  **Orquestração (Kubernetes)**
    *   **Localização**: [`k8s/`](./k8s)
    *   **Descrição**: Os manifestos do Kubernetes definem os recursos para implantar e gerenciar a aplicação.
    *   **Recursos Principais**:
        *   [`k8s/configmap-env.yaml`](./k8s/configmap-env.yaml:1): Define um `ConfigMap` para fornecer variáveis de ambiente (`NAME`, `AGE`, `PORT`) ao container.
        *   [`k8s/configmap-family.yaml`](./k8s/configmap-family.yaml:1): Define um `ConfigMap` cujos dados são montados como um volume de arquivo dentro do container.
        *   [`k8s/deployment.yaml`](./k8s/deployment.yaml:1): Gerencia a implantação dos Pods. Ele utiliza `envFrom` para injetar as variáveis de ambiente do `configmap-env` e monta o `configmap-family` como um volume no caminho `/go/myfamily`. A imagem usada é `celsovcsantos/hello-go:v5.3`.
        *   [`k8s/service.yaml`](./k8s/service.yaml:1): Expõe o `Deployment` como um serviço de rede (`ClusterIP`), permitindo a comunicação interna no cluster.

## Fluxo de Requisição

1.  Uma requisição chega ao `Service` do Kubernetes na porta 80.
2.  O `Service` a encaminha para um dos Pods gerenciados pelo `Deployment`, na porta do container (ex: 8000).
3.  Dentro do Pod, o GoServer recebe a requisição:
    *   **Para a rota `/`**: A função `Hello` lê as variáveis de ambiente `NAME` e `AGE` e retorna uma resposta HTML personalizada.
    *   **Para a rota `/configmap`**: A função `ConfigMap` lê o arquivo `/go/myfamily/family.txt` (montado a partir do `ConfigMap`) e retorna seu conteúdo como resposta.