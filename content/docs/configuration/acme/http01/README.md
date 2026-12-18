---
title: HTTP01
description: 'cert-manager configuration: ACME HTTP-01 challenges'
---

:::info

📌  This page focuses on solving ACME HTTP-01 challenges. If you are looking for
how to automatically create Certificate resources by annotating Ingress or
Gateway resources, see [Securing Ingress Resources](../../../usage/ingress.md) and
[Securing Gateway Resources](../../../usage/gateway.md).

:::

cert-manager uses your existing Ingress or Gateway configuration in order to
solve HTTP01 challenges.

## Network Policy Considerations

If your cluster enforces default-deny `NetworkPolicy` rules, make sure that the
temporary resources created for HTTP01 challenges can still receive traffic.

In particular:

- allow your chosen Ingress controller or Gateway implementation to reach the
  temporary `acmesolver` Pod and Service created by cert-manager for the
  challenge response
- allow the Kubernetes API server to reach the [cert-manager webhook](../../../concepts/webhook.md),
  because creating and updating ACME resources still goes through admission
  webhooks

For an overview of the required traffic flows, including the solver path and
webhook access, read [Network Requirements and Network Policy](../../../installation/best-practice.md#network-requirements-and-network-policy).
If you are debugging webhook connectivity in a managed environment, also read
the [webhook troubleshooting guide](../../../troubleshooting/webhook.md).


## Configuring the HTTP01 Ingress solver

This page contains details on the different options available on the `Issuer`
resource's HTTP01 challenge solver configuration. For more information on
configuring ACME issuers and their API format, read the [ACME Issuers](../README.md)
documentation.

You can read about how the HTTP01 challenge type works on the [Let's Encrypt
challenge types
page](https://letsencrypt.org/docs/challenge-types/#http-01-challenge).

Here is an example of a simple `HTTP01` ACME issuer with more options for
configuration below:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: example-issuer
spec:
  acme:
    server: https://acme-staging-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: example-issuer-account-key
    solvers:
    - http01:
        ingress:
          ingressClassName: nginx
```

## Options

The HTTP01 Issuer supports a number of additional options.  For full details on
the range of options available, read the [reference
documentation](../../../reference/api-docs.md#acme.cert-manager.io/v1.ACMEChallengeSolverHTTP01).

### `ingressClassName`

:::info

📌 The field `ingressClassName` was added in cert-manager 1.12.

:::

If the `ingressClassName` field is specified, cert-manager will create new
`Ingress` resources in order to route traffic to the `acmesolver` pods, which
are responsible for responding to ACME challenge validation requests.

This is the recommended way of configuring the Ingress controller. Most Ingress
controllers support `ingressClassName`, with the notable exception of
ingress-gce (as per the page [Configure Ingress for external load
balancing](https://cloud.google.com/kubernetes-engine/docs/how-to/load-balance-ingress)).

> You can override the `ingressClassName` on a per-Ingress basis using the
[`acme.cert-manager.io/http01-ingress-ingressclassname`](https://cert-manager.io/docs/reference/annotations/#acmecert-manageriohttp01-ingress-ingressclassname) annotation.

### `class`

If the `class` field is specified, a new Ingress resource with a randomly
generated name will be created in order to solve the challenge. This new
resource will have an annotation with key `kubernetes.io/ingress.class` and
value set to the value of the `class` field.

This field is only recommended with ingress-gce. ingress-gce [doesn't support the
`ingressClassName` field](https://cloud.google.com/kubernetes-engine/docs/how-to/load-balance-ingress).

> You can override the `class` on a per-Ingress basis using the
[`acme.cert-manager.io/http01-ingress-class`](https://cert-manager.io/docs/reference/annotations/#acmecert-manageriohttp01-ingress-class) annotation.

### `name`

If the `name` field is specified, cert-manager will edit the named
ingress resource in order to solve HTTP01 challenges.

This is useful for compatibility with ingress controllers such as `ingress-gce`,
which utilize a unique IP address for each `Ingress` resource created.

This mode should be avoided when using ingress controllers that expose a single
IP for all ingress resources, as it can create compatibility problems with
certain ingress-controller specific annotations.

:::warning

If `class` and `ingressClassName` are not specified, and `name` is also not
specified, cert-manager will default to create *new* `Ingress` resources but
will **not** set the ingress class on these resources, meaning *all* ingress
controllers installed in your cluster will serve traffic for the challenge
solver, potentially incurring additional cost.

:::

<a id="ingress-service-type"></a>
### `serviceType`

In rare cases it might be not possible/desired to use `NodePort` as type for the
HTTP01 challenge response service, e.g. because of Kubernetes limit
restrictions. To define which Kubernetes service type to use during challenge
response specify the following HTTP01 configuration:

```yaml
    http01:
      ingress:
        # Valid values are ClusterIP and NodePort
        serviceType: ClusterIP
```

By default, type `NodePort` will be used when you don't set HTTP01 or when you set
`serviceType` to an empty string. Normally there's no need to change this.


### `podTemplate`

You may wish to change or add to the labels and annotations of solver pods.
These can be configured under the `metadata` field under `podTemplate`.

Similarly, you can set the `nodeSelector`, `tolerations`, `affinity`,
`priorityClassName`, `serviceAccountName`, `securityContext`, `imagePullSecrets`
and `resources` of solver pods by configuring under the `spec` field of
the `podTemplate`. No other spec fields can be edited.

An example of how you could configure the template is as so:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: ...
spec:
  acme:
    server: ...
    privateKeySecretRef:
      name: ...
    solvers:
    - http01:
        ingress:
          podTemplate:
            metadata:
              labels:
                foo: "bar"
                env: "prod"
            spec:
              nodeSelector:
                bar: baz
              resources:
                requests:
                  cpu: 20m
                  memory: 32Mi
                limits:
                  cpu: 150m
                  memory: 64Mi
```

The added labels and annotations will merge on top of the cert-manager defaults,
overriding entries with the same key.

The resources configuration **overrides** the global defaults (configured via controller flags
`--acme-http01-solver-resource-*`) for the specific Issuer, enabling granular resource management
in multi-tenant or restricted policy scenarios.

> Note that when only specifying resource limits, ensure they are greater than or equal to the
> corresponding global resource requests configured via controller flags. Kubernetes will reject
> pod creation if limits are lower than requests, causing challenge failures.

### `ingressTemplate`

It is possible to add labels and annotations to the solver ingress resources.
It can be really useful when you are managing several Ingress Controllers across your cluster and you want to make sure that the right one will pick up and expose the solver (for the upcoming challenge to resolve).
These can be configured under the `metadata` field under `ingressTemplate`:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: ...
spec:
  acme:
    server: ...
    privateKeySecretRef:
      name: ...
    solvers:
    - http01:
        ingress:
          ingressTemplate:
            metadata:
              labels:
                foo: "bar"
              annotations:
                "nginx.ingress.kubernetes.io/whitelist-source-range": "0.0.0.0/0,::/0"
                "nginx.org/mergeable-ingress-type": "minion"
                "traefik.ingress.kubernetes.io/frontend-entry-points": "http"
```

The added labels and annotations will merge on top of the cert-manager defaults,
overriding entries with the same key.

No other fields of the ingress can be edited.

## Configuring the HTTP-01 Gateway API solver

**FEATURE STATE**: cert-manager 1.15 [beta]

The Gateway and HTTPRoute resources are part of the [Gateway API][gwapi], a set
of CRDs that you install on your Kubernetes cluster that provide various
improvements over the Ingress API.

[gwapi]: https://gateway-api.sigs.k8s.io

:::info

📌  This feature requires the installation of the [Gateway API bundle](https://gateway-api.sigs.k8s.io/guides/getting-started/#installing-gateway-api) and enabling
Gateway API support in the cert-manager controller.

cert-manager 1.21 is tested with Gateway API v1.6.0. Before installing the bundle, check which
versions your Gateway controller supports, and whether it already installs the CRDs for you.

To install the v1.6.0 Gateway API bundle (CRDs associated with a version of Gateway API), run the following command:

```sh
kubectl apply --server-side -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.6.0/standard-install.yaml
```

Since cert-manager 1.15, the Gateway API support is no longer gated behind a
feature flag, but you still need to enable the Gateway API support.

To enable the Gateway API support, use the [file-based
configuration](../../../installation/configuring-components.md#configuration-file) using the
following `config` Helm value:

```yaml
config:
  gatewayAPI:
    enabled: true
```

The corresponding Helm command is:

```sh
helm upgrade --install cert-manager oci://quay.io/jetstack/charts/cert-manager --namespace cert-manager \
  --set config.gatewayAPI.enabled=true
```

The `gatewayAPI` settings were added in cert-manager `v1.21.0`. On older versions, use
`config.enableGatewayAPI` instead of `config.gatewayAPI.enabled`.

The Gateway API CRDs should either be installed before cert-manager starts or
the cert-manager Deployment should be restarted after installing the Gateway API
CRDs. This is important because some of the cert-manager components only perform
the Gateway API check on startup. You can restart cert-manager with the
following command:

```sh
kubectl rollout restart deployment cert-manager -n cert-manager
```

:::


:::info

🚧   cert-manager 1.14+ is tested with v1 Kubernetes Gateway API. It should also work
with v1beta1 and v1alpha2 because of resource conversion, but has not been tested with it.

:::

The Gateway API HTTPRoute HTTP-01 solver creates a temporary HTTPRoute using the
given labels. These labels must match a Gateway that contains a listener on port
80.

Here is an example of a HTTP-01 ACME Issuer using the Gateway API:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: letsencrypt
  namespace: default
spec:
  acme:
    solvers:
      - http01:
          gatewayHTTPRoute:
            parentRefs:
              - name: traefik
                namespace: traefik
                kind: Gateway
```

The Issuer relies on an existing Gateway present on the cluster. cert-manager
does not edit Gateway resources.

For example, the following Gateway will allow the Issuer to solve the challenge:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: traefik
  namespace: traefik
spec:
  gatewayClassName: traefik
  listeners:
  - name: http
    protocol: HTTP
    port: 80
    allowedRoutes:
        namespaces:
          from: All
```

In the above example, the Gateway has been specifically created for the purpose
of solving HTTP-01 challenges, but you can also choose to re-use your existing
Gateway, as long as it has a listener on port 80.

The `labels` on your Issuer may reference a Gateway that is on a separate
namespace, as long as the Gateway's port 80 listener is configured with `from:
All`. Note that the Certificate will still be created on the same namespace as
the Issuer, which means that you won't be able to reference this Secret in the
above-mentioned Gateway.

When the above Issuer is presented with a Certificate, cert-manager creates the
temporary HTTPRoute. For example, with the following Certificate:

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: example-tls
  namespace: default
spec:
  issuerRef:
    name: letsencrypt
  dnsNames:
  - example.net
```

You will see an HTTPRoute appear:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: cm-acme-http-solver-gdhvg
  namespace: default
spec:
  parentRefs:
    - name: traefik
      namespace: traefik
      kind: Gateway
  hostnames:
  - example.net
  rules:
  - backendRefs:
    - port: 8089
      name: cm-acme-http-solver-gdhvg
      weight: 1
    matches:
    - path:
        type: Exact
        value: /.well-known/acme-challenge/YadC4gaAzqEPU1Yea0D2MrzvNRWiBCtUizCtpiRQZqI
```

After the Certificate is issued, the HTTPRoute is deleted.

<a id="gatewayhttproute-labels"></a>
### `labels`

These labels are copied into the temporary HTTPRoute created by cert-manager for
solving the HTTP-01 challenge. These labels must match one of the Gateway
resources on your cluster. The matched Gateway have a listener on port 80.

Note that when the labels do not match any Gateway on your cluster, cert-manager
will create the temporary HTTPRoute challenge and nothing will happen.

<a id="gatewayhttproute-service-type"></a>
### `serviceType`

This field has the same meaning as the
[`http01.ingress.serviceType`](#ingress-service-type).


## Setting Nameservers for HTTP-01 solver propagation checks

cert-manager will perform reachability tests before attempting a HTTP-01
challenge.  By default cert-manager will use the recursive nameservers taken
from `/etc/resolv.conf` to query the challenge URL.

If this is not desired (for example with split-horizon DNS), the cert-manager
controller exposes a flag that allows you alter this behavior:

`--acme-http01-solver-nameservers` Comma separated string with host and port of the
recursive nameservers cert-manager should query.


Example usage:
```bash
--acme-http01-solver-nameservers="8.8.8.8:53,1.1.1.1:53"
```

If you're using the `cert-manager` helm chart, you can set recursive nameservers
through `.Values.extraArgs` or at the command at helm install/upgrade time
with `--set`:

```bash
--set 'extraArgs={--acme-http01-solver-nameservers=8.8.8.8:53\,1.1.1.1:53}'
```
