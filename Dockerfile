FROM node:26-alpine AS form
WORKDIR /edit/app
COPY internal/inbound/web/edit/app/package*.json ./
RUN npm ci --ignore-scripts
COPY internal/inbound/web/edit/app ./
RUN mkdir ../static && npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=form /edit/static/form.js internal/inbound/web/edit/static/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /closet ./cmd/closet && mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /closet /closet
COPY --from=build --chown=nonroot:nonroot /out/data /data
ENV CLOSET_MCP_ADDR=:8081 CLOSET_DATA_DIR=/data
VOLUME /data
EXPOSE 8081
HEALTHCHECK --interval=30s --timeout=5s CMD ["/closet", "healthcheck"]
ENTRYPOINT ["/closet"]
