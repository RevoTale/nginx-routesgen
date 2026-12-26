# nginx-routesgen

Build an Nginx reverse proxy from a trusted YAML route manifest. The Go binary embeds the route templates and [shared configuration](nginx/). Each deployment supplies its own routes, optional Nginx snippets and TLS certificates.

## Try it

With Go 1.26.1 or later, run these commands from this checkout.

```sh
go run ./cmd/routesgen -config example/routes.yml -output-dir out
go run ./cmd/routesgen -config example/routes.yml -output-dir out -check
```

The [example](example/routes.yml) redirects HTTP to HTTPS, sends the apex domain to `web:8080` and redirects `www` to the apex. The command writes `nginx.conf`, `includes/*.conf` and `templates/routes/*.conf.template` under `out/`. Use a dedicated build directory. Regeneration replaces the shared files and removes stale route templates. The `-check` flag reports drift without writing.

## Use it in a Docker build

In the deployment's Go module, run `go get -tool github.com/RevoTale/nginx-routesgen/cmd/routesgen@v0.1.0`. Commit `go.mod`, `go.sum`, your `routes.yml` and the Dockerfile. Keep the generated tree out of Git.

```dockerfile
FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS routes
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY routes.yml ./
RUN go tool routesgen -config routes.yml -output-dir /out

FROM nginx:1.31-alpine
RUN rm -f /etc/nginx/conf.d/default.conf
COPY --from=routes /out/ /etc/nginx/
```

Set `PROJECT_DOMAIN` at startup. Mount a certificate covering the configured names and its key at `/etc/nginx/certs/fullchain.pem` and `/etc/nginx/certs/privkey.pem`. The official image entrypoint substitutes environment variables in the templates. Use a Docker network with service DNS, then run `nginx -t` inside the started container.

## Customize a deployment

- Set `host` to `apex` or a single subdomain label. Give each route a unique ID and either a redirect or a list of locations. The [test fixture](testdata/masked-routes.yml) shows shared rewrites and exact, prefix and regex matches.
- Copy HTTP-level settings to `/etc/nginx/conf.d/*.conf` and per-server settings to `/etc/nginx/includes/server.d/*.conf`. Supply any files referenced in a location's `includes` yourself. Those paths resolve inside the final image.
- Review the [cache and rate limits](nginx/includes/http-edge.conf), [proxy headers](nginx/includes/proxy-common.conf) and [HSTS policy](nginx/includes/server-common.conf) before deployment. The defaults use Docker DNS, a shared cache of up to 7 GB and HSTS with subdomains and preload. Set `$bypass_cache` to `1` in a location include for private responses.

Run `go vet ./...` and `go test ./...` before changing the generator or shared configuration.
