FROM golang:alpine3.22 AS builder

ENV CGO_ENABLED=1

RUN apk update && apk add --virtual build-dependencies build-base gcc libpng-dev jpeg-dev libjpeg-turbo-dev libwebp-dev

COPY . /gitlab.com/softeamapps/storysdk-backend/
WORKDIR /gitlab.com/softeamapps/storysdk-backend/

RUN go mod download
RUN GOOS=linux go build -o ./.bin/api ./cmd/api/main.go
RUN GOOS=linux go build -o ./.bin/mongo_create_indexes ./cmd/task/mongo/create_indexes/main.go
RUN GOOS=linux go build -o ./.bin/mongo_clear_collections ./cmd/task/mongo/clear_collections/main.go
RUN GOOS=linux go build -o ./.bin/transfer_reactions ./cmd/task/stories/transfer_reactions/main.go

# RUN GOOS=linux go build -o ./.bin/clickdb_app_id_migration_table ./cmd/task/clickdb/app_id_migration_table/main.go
# RUN GOOS=linux go build -o ./.bin/clickdb_app_id_migration_data ./cmd/task/clickdb/app_id_migration_data/main.go

RUN GOOS=linux go build -o ./.bin/billing_mau_limit ./cmd/task/billing/mau_limit/main.go
RUN GOOS=linux go build -o ./.bin/billing_activate_stories ./cmd/task/billing/activate_stories/main.go
RUN GOOS=linux go build -o ./.bin/billing_deactivate_stories ./cmd/task/billing/deactivate_stories/main.go
RUN GOOS=linux go build -o ./.bin/billing_unlock_all_stories ./cmd/task/billing/unlock_all_stories/main.go

# RUN GOGS=linux go build -o ./.bin/mongo_story_data_migration ./cmd/task/mongo/story_data_migration/main.go
RUN GOGS=linux go build -o ./.bin/imagekit_migration ./cmd/task/stories/imagekit_migration/main.go

# Build documentation html
FROM redocly/cli:2.0.0 AS redoc
# Generate swagger.yml from /docs directory
WORKDIR /docs
COPY docs/*.yaml .
RUN redocly build-docs ./swagger.yaml --output ./index.html


FROM alpine:3.22.1

ENV DEPS="\
    chromium \
    chromium-chromedriver \
    udev \
    xvfb \
    "

WORKDIR /root/

COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/api .
COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/mongo_create_indexes .
COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/mongo_clear_collections .
COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/transfer_reactions .

# COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/clickdb_app_id_migration_table .
# COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/clickdb_app_id_migration_data .

COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/billing_mau_limit .
COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/billing_activate_stories .
COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/billing_deactivate_stories .
COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/billing_unlock_all_stories .

# COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/mongo_story_data_migration .
COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/.bin/imagekit_migration .

COPY --from=builder /gitlab.com/softeamapps/storysdk-backend/internal/api/config config/

RUN mkdir /docs
COPY --from=redoc /docs/index.html ./docs/index.html

RUN apk update ;\
    apk add --no-cache ${DEPS}

# Create a non-root user
RUN addgroup -g 1001 -S appgroup \
    && adduser -u 1001 -S appuser -G appgroup

# Change ownership of the application files to the new user
RUN chown -R appuser:appgroup /root/

# Switch to the non-root user
USER appuser

EXPOSE 8000

CMD ["./api"]