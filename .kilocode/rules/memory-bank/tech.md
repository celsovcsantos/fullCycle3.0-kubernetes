# Tecnologias: GoServer

## Linguagem de Programação

*   **Go**: A aplicação principal do servidor é escrita em Go (`.go`).

## Containerização

*   **Docker**: O projeto utiliza um `Dockerfile` para construir uma imagem de container da aplicação Go. A imagem base é `golang:1.22`.

## Orquestração

*   **Kubernetes**: A pasta `k8s/` contém os manifestos YAML para implantar e gerenciar a aplicação em um cluster Kubernetes. Os recursos utilizados incluem:
    *   `Pod`
    *   `ReplicaSet`
    *   `Deployment`
    *   `Service` (tipo `ClusterIP`)

## Imagem Docker

*   A imagem da aplicação é `celsovcsantos/hello-go:v5.3`, conforme especificado no `deployment.yaml`.