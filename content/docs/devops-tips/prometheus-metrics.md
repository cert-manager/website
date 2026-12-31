---
title: Prometheus Metrics
description: 'cert-manager usage: Prometheus metrics'
---

To help with operations and insights into cert-manager activities, cert-manager exposes metrics in the [Prometheus](https://prometheus.io/) format from the controller, webhook and cainjector components. These are available at the standard `/metrics` endpoint on port `9402` of each component Pod.

> **Note:** Some series are registered lazily. They only appear on `/metrics` after the related controller path has run at least once (for example the first Certificate reconcile). An empty scrape for a given metric name does not always mean scraping is misconfigured.

When adding a new metric in [`cert-manager/pkg/metrics`](https://github.com/cert-manager/cert-manager/tree/master/pkg/metrics), update this page in the same change.

## Available metrics

All names below are prefixed with `certmanager_`. Go-collector process metrics (for example `go_goroutines`) are also exposed on the same endpoint.

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `clock_time_seconds` | Counter | — | Deprecated. Use `clock_time_seconds_gauge`. Clock time in seconds since 1970-01-01 UTC. |
| `clock_time_seconds_gauge` | Gauge | — | Clock time in seconds since 1970-01-01 UTC. |
| `acme_client_request_count` | Counter | ACME HTTP request labels | Total outbound ACME HTTP requests. |
| `acme_client_request_duration_seconds` | Summary | ACME HTTP request labels | Latency of outbound ACME HTTP requests. |
| `venafi_client_request_duration_seconds` | Summary | — | ALPHA. HTTP request latencies for the Venafi / Certificate Manager client. |
| `venafi_oauth_token_requests_total` | Counter | `status` (`success` \| `failure`) | Total Venafi OAuth token requests. |
| `venafi_oauth_token_request_duration_seconds` | Histogram | — | Duration of Venafi OAuth token requests. |
| `controller_sync_call_count` | Counter | `controller` | Number of `sync()` calls made by a controller. |
| `controller_sync_error_count` | Counter | `controller` | Number of errors during controller `sync()`. Use with `controller_sync_call_count` for error rates. |

Certificate, Challenge, Issuer, and ClusterIssuer collectors also export per-resource series (readiness, expiry, and related gauges). Those series are created when the corresponding objects exist and have been reconciled.

## Scraping Metrics

How metrics are scraped will depend how you're operating your Prometheus server(s). These examples presume the [Prometheus Operator](https://github.com/prometheus-operator/prometheus-operator) is being used to run Prometheus, and configure Pod or Service Monitor CRDs.

### Helm

If you're deploying cert-manager with helm, a `PodMonitor` resource can be configured. This configuration should enable metric scraping, and the configuration can be further tweaked as described in the [Helm configuration documentation](https://github.com/cert-manager/cert-manager/blob/master/deploy/charts/cert-manager/README.template.md#configuration).

```yaml
prometheus:
  enabled: true
  podmonitor:
    enabled: true
```

### Regular Manifests

If you're not using helm to deploy cert-manager and instead using the provided regular YAML manifests, this example `PodMonitor` should be all you need to start ingesting cert-manager metrics.

```yaml
apiVersion: monitoring.coreos.com/v1
kind: PodMonitor
metadata:
  name: cert-manager
  namespace: cert-manager
  labels:
    app: cert-manager
    app.kubernetes.io/name: cert-manager
    app.kubernetes.io/instance: cert-manager
spec:
  jobLabel: app.kubernetes.io/name
  selector:
    matchExpressions:
      - key: app.kubernetes.io/name
        operator: In
        values:
        - cainjector
        - cert-manager
        - webhook
      - key: app.kubernetes.io/instance
        operator: In
        values:
        - cert-manager
      - key: app.kubernetes.io/component
        operator: In
        values:
        - cainjector
        - controller
        - webhook
  podMetricsEndpoints:
    - port: http-metrics
```

### TLS

TLS can be enabled on the metrics endpoint for end-to-end encryption. This is achieved either using pre-signed static certificates, or using the internal dynamic certificate signing.

#### Static certificates

Static certificates can be provided to the cert-manager to use when listening on the metric endpoint. If the certificate files are changed then cert-manager will reload the certificates for zero-downtime rotation.

Static certificates can be specified via the flags `--metrics-tls-cert-file` and `--metrics-tls-private-key-file` or the corresponding config file parameters `metricsTLSConfig.filesystem.certFile` and `metricsTLSConfig.filesystem.keyFile`.

The certificate and private key must be mounted into the controller pod for this to work, if cert-manager is deployed using helm the `.volumes[]` and `.mounts[]` properties can facilitate this.

An example Helm values file would be:

```yaml
# values.yaml
prometheus:
  enabled: true
config:
  metricsTLSConfig:
    filesystem:
      certFile: "/path/to/cert.pem"
      keyFile: "/path/to/key.pem"
webhook:
  config:
    metricsTLSConfig:
      filesystem:
        certFile: "/path/to/cert.pem"
        keyFile: "/path/to/key.pem"
cainjector:
  config:
    metricsTLSConfig:
      filesystem:
        certFile: "/path/to/cert.pem"
        keyFile: "/path/to/key.pem"
```

#### Dynamic certificates

In this mode cert-manager will create a CA in a named Secret, then use this CA to sign the metrics endpoint certificates. This mode will also take care of rotation, auto rotating the certificate as required.

Dynamic certificates can be specified via the flags `--metrics-dynamic-serving-ca-secret-namespace`, `--metrics-dynamic-serving-ca-secret-name` and `--metrics-dynamic-serving-dns-names` or the corresponding config file parameters `metricsTLSConfig.dynamic.secretNamespace`, `metricsTLSConfig.dynamic.secretName` and `metricsTLSConfig.dynamic.dnsNames`.

An example Helm values file would be:

```yaml
# values.yaml
prometheus:
  enabled: true
  podmonitor:
    enabled: true
    endpointAdditionalProperties:
      scheme: https
      tlsConfig:
        serverName: cert-manager-metrics
        ca:
          secret:
            name: cert-manager-metrics-ca
            key: "tls.crt"
config:
  metricsTLSConfig:
    dynamic:
      secretNamespace: "cert-manager"
      secretName: "cert-manager-metrics-ca"
      dnsNames:
      - cert-manager-metrics
webhook:
  config:
    metricsTLSConfig:
      dynamic:
        secretNamespace: "cert-manager"
        secretName: "cert-manager-metrics-ca"
        dnsNames:
        - cert-manager-metrics
cainjector:
  config:
    metricsTLSConfig:
      dynamic:
        secretNamespace: "cert-manager"
        secretName: "cert-manager-metrics-ca"
        dnsNames:
        - cert-manager-metrics
```

> ℹ️ This configuration will result in a single new Secret `cert-manager/cert-manager-metrics-ca` containing a CA.
> The first `controller`, `webook`, or `cainjector` Pod will create the CA Secret and the others will then use it.
>
> All the controller, webhook, and cainjector Pods will generate their own unique metrics serving certificates
> and sign them with the CA private key.
>
> The `PodMonitor` is configured to read the public certificate from the CA Secret
> and Prometheus will use that CA when it connects to the metrics servers of each of the matching Pods.
>
> All the serving certificates share the same DNS name.
> That same name must be added to the `PodMonitor`
> and Prometheus will use that hostname when it connects to the metrics servers of each of the matching Pods.

##### Troubleshooting

Check the controller, webhook and cainjector logs to see the CA certificate and serving certificates being created and updated:

```sh
kubectl  -n cert-manager logs -l app.kubernetes.io/instance=cert-manager --prefix
```

```console
I0719 15:21:28.113411       1 dynamic_source.go:172] "Detected root CA rotation - regenerating serving certificates" logger="cert-manager"
I0719 15:21:28.115018       1 dynamic_source.go:290] "Updated cert-manager TLS certificate" logger="cert-manager" DNSNames=["cert-manager-metrics"]
```

Check the connection to the metrics endpoint using `kubectl port-forward` and  `curl`:

```sh
kubectl port-forward -n cert-manager deployment/cert-manager-webhook 9402
curl --insecure -v https://localhost:9402/metrics
```

Check the health of the cert-manager scrape targets on the Prometheus status page:

![](/docs/devops-tips/prometheus-metrics/prometheus-status-targets.png)

## Build info metric

This metric is available in cert-manager >= v1.22.0.

The controller, webhook and cainjector each expose `certmanager_build_info`, a gauge with a constant value of `1` whose labels identify the running binary:

| Label | Description |
|-------|-------------|
| `version` | The cert-manager version. |
| `revision` | The git commit cert-manager was built from. Local builds without a commit set fall back to the commit Go embeds, with a `-modified` suffix if the tree had uncommitted changes, or to `unknown` if Go embedded no commit. |
| `goversion` | The Go version cert-manager was built with. |
| `goos`, `goarch` | The operating system and architecture of the build. |
| `tags` | The Go build tags. cert-manager releases are built without build tags, so this is `unknown`. |
| `branch` | Always empty: cert-manager does not record the git branch at build time. |

For example, `count by (version) (certmanager_build_info)` lists the running versions, with the number of cert-manager Pods reporting each one, and an alert can use it to catch unsupported or mixed versions. For example:

- `certmanager_build_info{version!~"v1\\.(21|22)\\..*"}` returns the Pods that run an unsupported minor version. The regular expression has to be updated at each release.
- `count(count by (version) (certmanager_build_info)) > 1` fires when Pods report more than one version, for example after a stalled upgrade.

## Dynamic serving certificate metrics

These metrics are available in cert-manager >= v1.22.0.

The controller, webhook and cainjector expose the following metrics for the serving certificates that they generate dynamically: the webhook serving certificate and, if [dynamic certificates](#dynamic-certificates) are enabled for the metrics endpoint, the metrics serving certificate.

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `certmanager_dynamic_serving_ca_expiration_timestamp_seconds` | Gauge | `secret_namespace`, `secret_name` | The time after which the CA certificate used to sign the serving certificates expires, expressed in Unix Epoch Time. |
| `certmanager_dynamic_serving_certificate_expiration_timestamp_seconds` | Gauge | `secret_namespace`, `secret_name`, `server` | The time after which the most recently signed serving certificate expires, expressed in Unix Epoch Time. |
| `certmanager_dynamic_serving_certificate_signings_total` | Counter | `secret_namespace`, `secret_name`, `server`, `status` (`success` \| `failure`) | Total number of attempts to sign a serving certificate. Attempts made before the CA is available are not counted. |

The `secret_namespace` and `secret_name` labels identify the Secret storing the CA. The `server` label identifies the server using the certificate: `webhook` for the webhook server or `metrics` for the metrics server.

These metrics can be used to alert on a serving certificate that is about to expire or is failing to be renewed. For example:

- `certmanager_dynamic_serving_certificate_expiration_timestamp_seconds - time() < 86400` returns the serving certificates that expire in less than a day. By default a serving certificate is valid for 7 days and is renewed when a third of that time remains.
- `increase(certmanager_dynamic_serving_certificate_signings_total{status="failure"}[1h]) > 0` fires when signing a serving certificate has failed in the last hour.

## Venafi metrics

cert-manager exposes the following Prometheus metrics for Venafi OAuth token requests. These are emitted by the controller whenever a Venafi `Issuer` or `ClusterIssuer` authenticates against a TPP, Cloud, or Next-Gen Trust Security (NGTS) endpoint.

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `certmanager_venafi_oauth_token_requests_total` | Counter | `status` (`success` \| `failure`) | Total number of Venafi OAuth token requests made by cert-manager. |
| `certmanager_venafi_oauth_token_request_duration_seconds` | Histogram | — | Duration of Venafi OAuth token requests. Buckets cover typical token-exchange latencies from 10ms to 30s. |

These metrics can be used to alert on elevated token request failure rates or unexpected latency increases in the authentication flow.

## Monitoring Mixin

Monitoring mixins are a way to bundle common alerts, rules, and dashboards for an application in a configurable and extensible way, using the Jsonnet data templating language. A cert-manager monitoring mixin can be found here https://github.com/imusmanmalik/cert-manager-mixin. Documentation on usage can be found with the `cert-manager-mixin` project.
