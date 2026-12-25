FROM node:26-alpine AS site
WORKDIR /web
COPY web/package*.json ./
RUN npm ci --ignore-scripts
COPY web ./
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=site /web/dist web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /closet ./cmd/closet && mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /closet /closet
COPY --from=build --chown=nonroot:nonroot /out/data /data
ENV CLOSET_MCP_ADDR=:8081 CLOSET_DATA_DIR=/data
VOLUME /data
EXPOSE 8081
HEALTHCHECK --interval=30s --timeout=5s CMD ["/closet", "healthcheck"]
ENTRYPOINT ["/closet"]
