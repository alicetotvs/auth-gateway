# auth-gateway
An authentication gateway that acts as a reverse proxy, injecting valid authentication credentials into incoming client requests before forwarding them to internal services and relaying their responses back to the original clients.

## Request-response flow

```mermaid
sequenceDiagram
    autonumber
    participant C as External Client
    participant G as Authentication Gateway
    participant S as Internal Service

    C->>G: HTTP Request
    Note over G: Inject valid authentication key
    G->>S: Forward authenticated request
    S->>S: Authenticate and process request
    S-->>G: HTTP Response
    Note over G: Relay status code, headers and body
    G-->>C: HTTP Response
```

## Run

Configure the fixed upstream and its API key, then start the gateway:

```sh
export UPSTREAM_URL="http://localhost:9000"
export PLANETAPI_API_KEY="api-key"
export LISTEN_ADDR=":8080" # optional; defaults to :8081
go run .
```

The gateway forwards incoming paths and query strings to `UPSTREAM_URL`, replaces any client-supplied `X-API-Key` header with the configured key, and relays the upstream response. The key is never sent back to the client.

