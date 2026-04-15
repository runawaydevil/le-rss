# Le RSS

O Le RSS é uma ferramenta operacional agregadora de feeds focada nos princípios de extrema densidade de tela, controle puro e resiliência via backend. Sem Javascript reativo injetando dependências inúteis à sua leitura. Escrito em **Go**.

Arquitetura construída sob as métricas do modelo SSR-first: SQLite com restrições *hard* em persistência de dados.

O ambiente inteiro encontra-se encapsulado para rodar diretamente via Docker em qualquer maquina ou VPS. 

---

## Modos de Inicialização Rápidos (Via Docker)

O pacote Docker inclui multi-stage cache pra que o banco de dados (que exige a dependência de Gcc) demore muito pouco nas rebuilds de readequação da UI.

### 1. Inicializando as Configurações

Basta fazer o espelhamento do ambiente original:
```bash
cp .env.example .env
```

Isso garante que portas e volumes do container conversem corretamente usando o modo de produção padronizado (`8080`).

### 2. Rodando o Modo Deploy Fixo (Produção)

Este modo copia localmente e cria volumes selados p/ uso de servidor puro. Comporta-se blindando pastas desnecessárias usando `.dockerignore`.

```bash
docker compose up -d --build
```

- Para **interromper a máquina:**
  ```bash
  docker compose stop
  ```
- Para visualizar falhas e extrações de feeds em **live logs**:
  ```bash
  docker compose logs -f
  ```

### 3. Rodando o Modo de Iteração Local (Desenvolvimento)

Deseja sobrescrever e ler dados do seu workspace dinamicamente em uma porta vazia parelelo à porta ativa? Puxe o arquivo especial `.dev.yml`:

```bash
docker compose -f docker-compose.yml -f docker-compose.dev.yml up --build
```
> Sua instância de desenvolvimento renderizará livremente no `http://localhost:8081`. 

---

## Limpeza da Base (Apagando Feeds Guardados)

No Docker o processo de destruir os containeres com `down` preservará o volume virtual armazenando a base do `lerss.db`, de modo que você nunca perca assinaturas após atualizar o sistema:

```bash
# Deleta containeres obsoletos, mantendo banco salvo.
docker compose down
```

**🧨 CAUTION AREA (Apagar Tudo de um vez)**

A sintaxe que extermina absolutamente as lógicas do disco persistido e limpa o terreno da VPS retornando todos os usuários pro estágio inical Zero é a deleção em flag explícita de `v`olumes:

```bash
docker compose down -v
```

> Isso **não** tem volta.

---

## Integração Futura e Path
A porta principal reage sem resquícios aos ingress controllers modernos como Caddy ou Ngrok sem problemas com o CORS, uma vez que o frontend opera via HTMLs engatilhados internamente.
