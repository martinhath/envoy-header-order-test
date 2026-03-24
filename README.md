This is basically all LLM-generated code used to set up scaffolding to see the behavior of envoy when
set up with an extauthz service that returns multiple header actions for the same header name.

## Build

```bash
docker compose build
```

## Run

```bash
docker compose up -d # run stuff
docker compose logs -f # logs
```

Then, in another terminal, `curl -i http://127.0.0.1:8080/`.
