# Backend app for StorySDK

## Build and Run

#### Dependencies:

- go 1.21.3
- docker

#### Run instructions (locally):

1. Rename .env.example to .env
2. Add environment variable values 3Run `make run` for start application

#### Make instructions:

build:
```bash
make build
```

run:
```bash
make run
```

### Stripe
```bash
stripe listen --forward-to localhost:8080/api/v1/stripe/webhook
```