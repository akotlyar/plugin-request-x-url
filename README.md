# Request X-URL Traefik Plugin

A Traefik middleware plugin that adds the **full original request URL**
(`scheme + host + path + query`) to an HTTP header before forwarding the request
to the backend service. It can optionally add a forwarded IP logging header and
set `X-Real-Ip` from a single valid `X-Forwarded-For` address.

This plugin is useful for legacy backends, logging, auditing, or applications
that need access to the original client-facing URL.

---

## Features

- Adds full request URL to a configurable HTTP header
- Optionally adds a configurable forwarded IP logging header and updates `X-Real-Ip`
- Preserves query string
- Supports HTTP and HTTPS
- Uses standard `X-Forwarded-*` headers
- Lightweight (no external dependencies)
- Compatible with Traefik v2 and v3

---

## How It Works

The plugin constructs the full request URL using:

- `X-Forwarded-Proto` (fallback: TLS detection or `http`)
- `X-Forwarded-Host` (fallback: `Host`)
- `RequestURI` (path + query string)

Resulting value example:

```

[https://example.com/api/v1/test?id=123](https://example.com/api/v1/test?id=123)

````

This value is then injected into the configured request header.

---

## Configuration

### Static Configuration

Enable the plugin in Traefik static configuration:

```yaml
experimental:
  plugins:
    requesturl:
      moduleName: github.com/akotlyar/plugin-request-x-url
      version: v1.0.0
````

---

### Dynamic Configuration (Middleware)

```yaml
http:
  middlewares:
    add-full-request-url:
      plugin:
        requesturl:
          headerName: X-Real-Url
```

Attach the middleware to a router:

```yaml
http:
  routers:
    my-service:
      rule: "Host(`example.com`)"
      entryPoints:
        - websecure
      middlewares:
        - add-full-request-url
      service: my-service
```

---

## Configuration Options

| Option       | Type   | Default         | Description                       |
| ------------ | ------ | --------------- | --------------------------------- |
| `headerName` | string | `X-Request-Url` | HTTP header to store the full URL |
| `logForwardedForHeaderName` | string | disabled | Enables IP handling and names the logging header |


---

# Request URL middleware

The plugin sets the request URL header (`X-Request-Url` by default). To enable
IP handling for a particular router, configure a middleware instance with
`logForwardedForHeaderName` and attach that instance to the router:

```yaml
http:
  middlewares:
    request-info:
      plugin:
        request-x-url: # Use the plugin name from the static configuration.
          headerName: X-Real-Url
          logForwardedForHeaderName: X-Log-Forwarded-For
  routers:
    example:
      rule: Host(`example.com`)
      service: example
      middlewares:
        - request-info
```

When enabled, the plugin sets the configured logging header to the incoming
`X-Forwarded-For` chain followed by the connection address. It also sets
`X-Real-Ip` from `X-Forwarded-For` when the latter contains exactly one valid
IP address. Other values leave `X-Real-Ip` unchanged. The configured logging
header is also sent to the backend. Both behaviors are disabled when
`logForwardedForHeaderName` is omitted.

Only trust the forwarded IP when the upstream proxy constructs it safely;
checking that an address is valid does not establish its authenticity.
To include the logging header in JSON access logs, configure:

```yaml
accessLog:
  format: json
  fields:
    headers:
      defaultMode: drop
      names:
        X-Log-Forwarded-For: keep
```
