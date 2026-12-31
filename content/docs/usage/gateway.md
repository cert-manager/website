---
title: Annotated Gateway resource
description: 'cert-manager usage: Kubernetes Gateways'
---

> **apiVersion:** gateway.networking.k8s.io/v1  
> **kind:** Gateway

<div class="text-center">
<object class="inline" data="/images/request-certificate-overview/request-certificate-gateway.svg"></object>
</div>

**FEATURE STATE**: cert-manager 1.15 [beta]

:::info

📌  This page focuses on automatically creating Certificate resources by
annotating Kubernetes Gateway resource. If you are looking for using an ACME Issuer along
with HTTP-01 challenges using the Kubernetes Gateway API, see [ACME
HTTP-01](../configuration/acme/http01/README.md).

:::

:::info

🚧   cert-manager 1.14+ is tested with v1 Kubernetes Gateway API. It should also work
with v1beta1 and v1alpha2 because of resource conversion, but has not been tested with it.

:::

cert-manager can generate TLS certificates for Gateway resources. This is
configured by adding annotations to a Gateway and is similar to the process for
[Securing Ingress Resources](./ingress.md).

The Gateway resource is part of the [Gateway API][gwapi], a set of CRDs that you
install on your Kubernetes cluster and which provide various improvements over
the Ingress API.

[gwapi]: https://gateway-api.sigs.k8s.io

:::info

⚠️  **ListenerSet support** is available as an alpha feature in cert-manager v1.20 and later.
This enables self-service TLS configuration for application developers without
requiring edit access to Gateway resources. See the [ListenerSet
section](#listenerset) below for details.

:::

The Gateway resource holds the TLS configuration, as illustrated in the
following diagram (source: https://gateway-api.sigs.k8s.io):

![Gateway vs. HTTPRoute](/images/gateway-roles.png)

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
configuration](../installation/configuring-components.md#configuration-file) using the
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

The annotations `cert-manager.io/issuer` or `cert-manager.io/cluster-issuer`
tell cert-manager  to create a Certificate for a Gateway. For example, the
following Gateway will trigger the creation of a Certificate with the name
`example-com-tls`:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: example
  annotations:
    cert-manager.io/issuer: my-issuer
spec:
  gatewayClassName: foo
  listeners:
    - name: http
      hostname: example.com
      port: 443
      protocol: HTTPS
      allowedRoutes:
        namespaces:
          from: All
      tls:
        mode: Terminate
        certificateRefs:
          - name: example-com-tls
```

A few moments later, cert-manager will create a Certificate. The Certificate is
named after the Secret name `example-com-tls`. The `dnsNames` field is set with
the `hostname` field from the Gateway spec.

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: example-com-tls
spec:
  issuerRef:
    name: my-issuer
    kind: Issuer
    group: cert-manager.io
  dnsNames:
    - example.com # ✅ Copied from the `hostname` field.
  secretName: example-com-tls
```

:::info

🚧   this mechanism can only be used to create Secrets in the same namespace as the Gateway, see [`cert-manager#5610`](https://github.com/cert-manager/cert-manager/issues/5610)

:::

## Use cases

### Generate TLS certs for selected TLS blocks

cert-manager skips any listener block that cannot be used for generating a
Certificate. For a listener block to be used for creating a Certificate, it must
meet the following requirements:

| Field                             | Requirement                                                                                                |
|-----------------------------------|------------------------------------------------------------------------------------------------------------|
| `hostname`                        | Must not be empty.                                                                                         |
| `protocol`                        | Must be `HTTPS`, `TLS`, or a protocol listed in the `gatewayAPI.extraProtocols` setting (since `v1.21.0`). |
| `tls.mode`                        | Must be set to `Terminate`. `Passthrough` is not supported.                                                |
| `tls.certificateRefs[].name`      | Cannot be left empty.                                                                                      |
| `tls.certificateRefs[].kind`      | If specified, must be set to `Secret`.                                                                     |
| `tls.certificateRefs[].group`     | If specified, must be `""` (recommended) or `core`.                                                        |
| `tls.certificateRefs[].namespace` | If specified, must be the same as the Gateway.                                                             |

In the following example, the first four listener blocks will not be used to
generate Certificate resources:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: my-gateway
  namespace: default
  annotations:
    cert-manager.io/issuer: my-issuer
spec:
  gatewayClassName: foo
  listeners:
    # ❌  Missing "tls" block, the following listener is skipped.
    - name: example-1
      port: 80
      protocol: HTTP
      hostname: example.com

    # ❌  Missing "hostname", the following listener is skipped.
    - name: example-2
      port: 443
      protocol: HTTPS
      tls:
        certificateRefs:
          - name: example-com-tls
            kind: Secret
            group: ""

    # ❌  "mode: Passthrough" is not supported, the following listener is skipped.
    - name: example-3
      hostname: example.com
      port: 8443
      protocol: TLS
      tls:
        mode: Passthrough
        certificateRefs:
          - name: example-com-tls
            kind: Secret
            group: ""

    # ❌  Cross-namespace secret references are not supported, the following listener is skipped.
    - name: example-4
      hostname: foo.example.com
      port: 8443
      protocol: HTTPS
      allowedRoutes:
        namespaces:
          from: All
      tls:
        mode: Terminate
        certificateRefs:
          - name: example-com-tls
            kind: Secret
            group: ""
            namespace: other-namespace

    # ✅  The following listener is valid.
    - name: example-5
      hostname: bar.example.com # ✅ Required.
      port: 8443
      protocol: HTTPS
      allowedRoutes:
        namespaces:
          from: All
      tls:
        mode: Terminate # ✅ Required. "Terminate" is the only supported mode.
        certificateRefs:
          - name: example-com-tls # ✅ Required.
            kind: Secret  # ✅ Optional. "Secret" is the only valid value.
            group: "" # ✅ Optional. "" means the core API group.
```

cert-manager has skipped over the first four listener blocks and has created a
single Certificate named `example-com-tls` for the last listener block:

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: example-com-tls
spec:
  issuerRef:
    name: my-issuer
    kind: Issuer
    group: cert-manager.io
  dnsNames:
    - bar.example.com
  secretName: example-com-tls
```

### Two listeners with the same Secret name

The same Secret name can be re-used in multiple TLS blocks, regardless of the
hostname. Let us imagine that you have these four listeners:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: example
  annotations:
    cert-manager.io/issuer: my-issuer
spec:
  gatewayClassName: foo
  listeners:
    # Listener 1.
    - name: example-1
      hostname: example.com
      port: 443
      protocol: HTTPS
      tls:
        mode: Terminate
        certificateRefs:
          - name: example-com-tls

    # Listener 2: Same Secret name as Listener 1, with a different hostname.
    - name: example-2
      hostname: "*.example.com"
      port: 443
      protocol: HTTPS
      tls:
        mode: Terminate
        certificateRefs:
          - name: example-com-tls

    # Listener 3: also same Secret name, except the hostname is also the same.
    - name: example-3
      hostname: "*.example.com"
      port: 8443
      protocol: HTTPS
      tls:
        mode: Terminate
        certificateRefs:
          - name: example-com-tls

    # Listener 4: different Secret name.
    - name: example-4
      hostname: site.org
      port: 443
      protocol: HTTPS
      tls:
        mode: Terminate
        certificateRefs:
          - name: site-org-tls
```

cert-manager will create two Certificates since two Secret names are used:
`example-com-tls` and `site-org-tls`. Note the Certificate's `dnsNames` contains
a single occurrence of `*.example.com` for both listener 2 and 3 (the
`hostname` values are de-duplicated).

> ℹ️ De-duplication was added in cert-manager `v1.21.2`. In earlier versions, the
> duplicate `dnsNames` cause ACME issuance to fail.

The two Certificates look like this:

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: example-com-tls
spec:
  issuerRef:
    name: my-issuer
    kind: Issuer
    group: cert-manager.io
  dnsNames:
    - example.com # From listener 1.
    - "*.example.com" # From listener 2 and 3.
  secretName: example-com-tls
---
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: site-org-tls
spec:
  issuerRef:
    name: my-issuer
    kind: Issuer
    group: cert-manager.io
  dnsNames:
    - site.org # From listener 4.
  secretName: site-org-tls
```

## Supported Annotations

If you are migrating to Gateway and ListenerSet resources from Ingress
resources, be aware that there are some differences between [the annotations for
Ingress resources](./ingress.md#supported-annotations) versus the annotations
for Gateway and ListenerSet resources.

The Gateway and ListenerSet resources support the following annotations for
generating Certificate resources:

- `cert-manager.io/issuer`: the name of the Issuer that should issue the
  certificate required for this Gateway. The Issuer _must_ be in the same
  namespace as the Gateway resource.

- `cert-manager.io/cluster-issuer`: the name of a cert-manager.io ClusterIssuer
  to acquire the certificate required for this Gateway. It does not matter in
  which namespace your Gateway resides, as ClusterIssuers are non-namespaced
  resources.

- `cert-manager.io/issuer-kind`: the kind of the external issuer resource, for
  example `AWSPCAIssuer`. This is only necessary for out-of-tree issuers.

- `cert-manager.io/issuer-group`: the API group of the external issuer
  controller, for example `awspca.cert-manager.io`. This is only necessary for
  out-of-tree issuers.

- `cert-manager.io/common-name`: (optional) this annotation allows you to
  configure `spec.commonName` for the Certificate to be generated.

- `cert-manager.io/alt-names`: (optional) this annotation allows you to add extra
  DNS names to the `spec.dnsNames` field for the Certificate to be generated, in
  addition to the listener hostnames. Supports comma-separated values e.g.
  "example.com,example.org". Available since cert-manager `v1.21.0`.

- `cert-manager.io/ip-sans`: (optional) this annotation allows you to
  configure `spec.ipAddresses` field for the Certificate to be generated.
  Supports comma-separated values e.g. "198.51.100.1,198.51.100.2".
  Available since cert-manager `v1.21.0`.

- `cert-manager.io/email-sans`: (optional) this annotation allows you to
  configure `spec.emailAddresses` field for the Certificate to be generated.
  Supports comma-separated values e.g. "me@example.com,you@example.com"

- `cert-manager.io/subject-organizations`: (optional) this annotation allows you to
  configure `spec.subject.organizations` field for the Certificate to be generated.
  Supports comma-separated values e.g. "Company 1,Company 2"

- `cert-manager.io/subject-organizationalunits`: (optional) this annotation allows you to
  configure `spec.subject.organizationalUnits` field for the Certificate to be generated.
  Supports comma-separated values e.g. "IT Services,Cloud Services"

- `cert-manager.io/subject-countries`: (optional) this annotation allows you to
  configure `spec.subject.countries` field for the Certificate to be generated.
  Supports comma-separated values e.g. "Country 1,Country 2"

- `cert-manager.io/subject-provinces`: (optional) this annotation allows you to
  configure `spec.subject.provinces` field for the Certificate to be generated.
  Supports comma-separated values e.g. "Province 1,Province 2"

- `cert-manager.io/subject-localities`: (optional) this annotation allows you to
  configure `spec.subject.localities` field for the Certificate to be generated.
  Supports comma-separated values e.g. "City 1,City 2"

- `cert-manager.io/subject-postalcodes`: (optional) this annotation allows you to
  configure `spec.subject.postalCodes` field for the Certificate to be generated.
  Supports comma-separated values e.g. "123ABC,456DEF"

- `cert-manager.io/subject-streetaddresses`: (optional) this annotation allows you to
  configure `spec.subject.streetAddresses` field for the Certificate to be generated.
  Supports comma-separated values e.g. "123 Example St,456 Other Blvd"

- `cert-manager.io/subject-serialnumber`: (optional) this annotation allows you to
  configure `spec.subject.serialNumber` field for the Certificate to be generated.
  Accepts a single value e.g. "10978342379280287615"

- `cert-manager.io/duration`: (optional) this annotation allows you to
  configure `spec.duration` field for the Certificate to be generated.

- `cert-manager.io/renew-before`: (optional) this annotation allows you to
  configure `spec.renewBefore` field for the Certificate to be generated.

- `cert-manager.io/renew-before-percentage`: (optional) this annotation allows you to
  configure `spec.renewBeforePercentage` field for the Certificate to be generated.
  Cannot be used together with `cert-manager.io/renew-before`.

- `cert-manager.io/usages`: (optional) this annotation allows you to configure
  `spec.usages` field for the Certificate to be generated. Pass a string with
  comma-separated values i.e "key agreement,digital signature, server auth"

- `cert-manager.io/revision-history-limit`: (optional) this annotation allows you to
  configure `spec.revisionHistoryLimit` field to limit the number of CertificateRequests to be kept for a Certificate.
  Minimum value is 1. If unset, only the most recent CertificateRequest is kept.

- `cert-manager.io/private-key-algorithm`: (optional) this annotation allows you to
  configure `spec.privateKey.algorithm` field to set the algorithm for private key generation for a Certificate.
  Valid values are `RSA`, `ECDSA`, `Ed25519` and `MLDSA`. If unset an algorithm `RSA` will be used.
  `MLDSA` is an alpha feature that requires the `MLDSAPrivateKeys` feature gate on both the controller and the webhook
  (see [Enabling ML-DSA](./post-quantum.md#enabling-ml-dsa)). If the `cert-manager.io/usages`
  annotation is unset, an `ECDSA`, `Ed25519` or `MLDSA` Certificate gets the `digital signature` usage only,
  and an `RSA` Certificate gets `digital signature` and `key encipherment`.

- `cert-manager.io/private-key-encoding`: (optional) this annotation allows you to
  configure `spec.privateKey.encoding` field to set the encoding for private key generation for a Certificate.
  Valid values are `PKCS1` and `PKCS8`. If unset an algorithm `PKCS1` will be used.

- `cert-manager.io/private-key-size`: (optional) this annotation allows you to
  configure `spec.privateKey.size` field to set the size of the private key for a Certificate.
  If algorithm is set to `RSA`, valid values are between `2048` and `8192`, for example `2048`, `3072` or `4096`, and will default to `2048` if not specified.
  If algorithm is set to `ECDSA`, valid values are `256`, `384` or `521`, and will default to `384` if not specified.
  If algorithm is set to `Ed25519`, size is ignored.
  If algorithm is set to `MLDSA`, valid values are `44`, `65` or `87`, and will default to `44` if not specified.
  The ECDSA default changed from `256` to `384` in cert-manager v1.22; existing keys are not replaced by the upgrade
  (see [Upgrading from v1.21 to v1.22](../releases/upgrading/upgrading-1.21-1.22.md)).
  Because the Gateway shim overwrites manual edits to the Certificate it manages, set this annotation on the Gateway
  or ListenerSet that owns the Certificate, rather than editing `spec.privateKey.size` on the Certificate.
  A ListenerSet inherits this annotation and `cert-manager.io/private-key-algorithm` from its parent Gateway as a pair,
  and only when it sets neither of them. If a ListenerSet sets either one, set both on it: a ListenerSet that sets only
  this annotation gets the default `RSA` algorithm, and the shim rejects an ECDSA size such as `256`.

- `cert-manager.io/private-key-rotation-policy`: (optional) this annotation allows you to
  configure `spec.privateKey.rotationPolicy` field to set the rotation policy of the private key for a Certificate.
  Valid values are `Never` and `Always`. If unset a rotation policy `Always` will be used.

- `cert-manager.io/secret-template`: (optional) this annotation allows you to
  configure `spec.secretTemplate` field for the Certificate to be generated, which sets
  labels and annotations on the resulting Secret. The value must be JSON
  e.g. `'{"labels": {"team": "platform"}}'`.

- `cert-manager.io/ignore-tls-listeners`: (optional) this annotation allows you to
  exclude listeners, so that cert-manager does not create Certificates for them.
  Supports comma-separated listener names e.g. "example-1,example-2". The names must
  match exactly. Available since cert-manager `v1.21.0`.

> ⚠️ cert-manager does not update an existing Certificate when you only change one of
> these annotations: `issuer-group`, `ip-sans`, `email-sans`, `subject-*`, `usages`,
> `renew-before-percentage`, `secret-template` or `http01-parentreffallback`. Make the
> matching change on the Certificate as well. The same applies to annotations that are
> [copied to the Certificate](#copy-annotations-to-the-certificate).

## Copy annotations to the Certificate

> ℹ️ This feature was added in cert-manager `v1.18.0`.

It is possible to copy any specific custom annotation into the generated Certificate objects.
For example, to copy the annotation: `venafi.cert-manager.io/custom-fields` from the Gateway to the Certificate,
you must first redeploy the cert-manager controller with the following extra argument:

```
--extra-certificate-annotations=venafi.cert-manager.io/custom-fields
```

Or if you use Helm, supply the following values:

```yaml
# values.yaml
config:
  ingressShimConfig:
    extraCertificateAnnotations:
    - venafi.cert-manager.io/custom-fields
```

Then you can add the annotation to the Gateway resource:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: example
  annotations:
    # custom configuration
    venafi.cert-manager.io/custom-fields: '[ {"name": "field-name", "value": "field value"}]'
```

## ListenerSet

**FEATURE STATE**: cert-manager 1.20 [alpha]

### What is ListenerSet?

ListenerSet is a Gateway API resource introduced in
[GEP-1713](https://gateway-api.sigs.k8s.io/geps/gep-1713/) that solves a key
limitation when migrating from Ingress to Gateway API: the loss of self-service
TLS configuration for application developers.

With Ingress resources, developers could independently configure both routing
and TLS certificates using cert-manager annotations. When migrating to Gateway
API, TLS configuration moves to the Gateway resource, which is typically
controlled by cluster operators. This forces developers to ask for changes to
resources they do not own, losing the autonomy they had with Ingress.

ListenerSet restores self-service by allowing developers to create a ListenerSet
resource alongside their HTTPRoute. The same annotations as for Gateway can be
used on the ListenerSet to trigger the creation of a Certificate resource.

### Enabling ListenerSet Support

ListenerSet support requires Gateway API v1.5+ (standard channel). The
instructions for installing the CRDs can be found in the Gateway API
documentation: [Installing Gateway API][install-gapi].

[install-gapi]: https://gateway-api.sigs.k8s.io/guides/getting-started/#installing-gateway-api

To start using ListenerSet, you will have to enable the feature in cert-manager.
We recommend you use the [file-based
configuration](../installation/configuring-components.md#configuration-file). In
your `values.yaml`, add the following:

```yaml
# values.yaml
config:
  gatewayAPI:
    enabled: true
    enableListenerSet: true
  featureGates:
    ListenerSets: true
```

The `gatewayAPI.enabled` setting tells cert-manager to reconcile the Gateway
resources, and `gatewayAPI.enableListenerSet` tells cert-manager to also
reconcile ListenerSet resources.

The corresponding Helm command is:

```sh
helm upgrade --install cert-manager oci://quay.io/jetstack/charts/cert-manager \
  --namespace cert-manager \
  --set config.gatewayAPI.enabled=true \
  --set config.gatewayAPI.enableListenerSet=true \
  --set config.featureGates.ListenerSets=true
```

On cert-manager v1.20, use `config.enableGatewayAPI` and
`config.enableGatewayAPIListenerSet` instead of the `config.gatewayAPI` settings. The
`ListenerSets` feature gate is the same.

After installation, restart cert-manager to ensure it picks up the new CRDs:

```sh
kubectl rollout restart deployment cert-manager -n cert-manager
```

### Example: Self-Service TLS with ListenerSet and HTTP-01

Here's a complete example showing how application developers can manage their
own TLS configuration. Let's start with the shared ClusterIssuer and Gateway
created by the cluster operator:

```yaml
kind: ClusterIssuer
apiVersion: cert-manager.io/v1
metadata:
  name: letsencrypt
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: platformteam@example.com
    privateKeySecretRef:
      name: letsencrypt-acc-key
    solvers:
      - http01:
          gatewayHTTPRoute: {}
---
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: eg
  namespace: envoy-gateway-system
spec:
  gatewayClassName: eg
  listeners:
    - name: http
      hostname: dummy
      protocol: HTTP
      port: 80
  allowedListeners:
    namespaces:
      from: All
```

The `dummy` listener is required because the `listeners` cannot be left empty.
See the [issue 4425](https://github.com/kubernetes-sigs/gateway-api/issues/4425)
in the Gateway API project to learn more.

In their namespace, the developer creates a Service, ListenerSet, and HTTPRoute
for their application:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: backend
  namespace: dev
spec:
  replicas: 1
  selector:
    matchLabels:
      app: backend
  template:
    metadata:
      labels:
        app: backend
    spec:
      containers:
        - image: gcr.io/k8s-staging-gateway-api/echo-basic:v20231214-v1.0.0-140-gf544a46e
          imagePullPolicy: IfNotPresent
          name: backend
          ports:
            - name: http
              containerPort: 3000
          env:
            - name: POD_NAME
              valueFrom:
                fieldRef:
                  fieldPath: metadata.name
            - name: NAMESPACE
              valueFrom:
                fieldRef:
                  fieldPath: metadata.namespace
---
apiVersion: v1
kind: Service
metadata:
  name: backend
  namespace: dev
spec:
  ports:
    - name: http
      port: 3000
      targetPort: 3000
  selector:
    app: backend
---
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: backend
  namespace: dev
spec:
  parentRefs:
    - kind: ListenerSet
      name: backend
      namespace: dev
  hostnames:
    - echo.example.com
  rules:
    - backendRefs:
        - kind: Service
          name: backend
          port: 3000
          weight: 1
      matches:
        - path:
            type: PathPrefix
            value: /
---
kind: ListenerSet
apiVersion: gateway.networking.k8s.io/v1
metadata:
  name: backend
  namespace: dev
  annotations:
    cert-manager.io/cluster-issuer: letsencrypt
spec:
  parentRef:
    name: eg
    namespace: envoy-gateway-system
  listeners:
    - name: https
      hostname: echo.example.com
      port: 443
      protocol: HTTPS
      tls:
        mode: Terminate
        certificateRefs:
          - name: backend-tls
    - name: http
      hostname: echo.example.com
      port: 80
      protocol: HTTP
```

cert-manager will automatically create a Certificate resource based on the
ListenerSet:

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  annotations:
    acme.cert-manager.io/http01-parentrefkind: ListenerSet
    acme.cert-manager.io/http01-parentrefname: backend
  name: backend-tls
  namespace: dev
spec:
  dnsNames:
  - echo.example.com
  issuerRef:
    kind: ClusterIssuer
    name: letsencrypt
  secretName: backend-tls
  usages:
  - digital signature
  - key encipherment
```

### Supported Annotations on ListenerSet

A ListenerSet inherits only some annotations from its parent Gateway:

- `cert-manager.io/issuer` and `cert-manager.io/cluster-issuer`, only when the
  ListenerSet sets neither of them;
- `cert-manager.io/issuer-kind` and `cert-manager.io/issuer-group`, where the
  Gateway's value replaces the ListenerSet's;
- `cert-manager.io/private-key-algorithm` and `cert-manager.io/private-key-size`,
  as a pair, only when the ListenerSet sets neither of them.

Other annotations apply only to the resource they are set on.

ListenerSet resources support the same cert-manager annotations as Gateway
resources. See the [Supported Annotations](#supported-annotations) section
above.

In addition, ListenerSet supports the following annotation:

- `acme.cert-manager.io/http01-parentreffallback`: when set to `"true"`, cert-manager uses the ListenerSet's `spec.parentRef` (the parent Gateway) as the `parentRef` on the HTTPRoute it creates to serve ACME HTTP-01 challenges, instead of the ListenerSet itself. Available since cert-manager `v1.21.0`.

### HTTPS-only ListenerSet with shared Gateway HTTP listener

> ℹ️ This feature was added in cert-manager `v1.21.0`.

In the [Self-Service TLS with ListenerSet and HTTP-01](#example-self-service-tls-with-listenerset-and-http-01) example, the ListenerSet includes its own HTTP listener for ACME HTTP-01 challenges.

As an alternative, you can omit the HTTP listener from the ListenerSet and rely on a single HTTP listener on the parent Gateway. In this case, remove the `dummy` hostname from the Gateway's HTTP listener so it can serve real traffic, and add the `acme.cert-manager.io/http01-parentreffallback: "true"` annotation to the ListenerSet:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: eg
  namespace: envoy-gateway-system
spec:
  gatewayClassName: eg
  listeners:
    - name: http
      protocol: HTTP
      port: 80
      allowedRoutes:
        namespaces:
          from: All
  allowedListeners:
    namespaces:
      from: All
---
kind: ListenerSet
apiVersion: gateway.networking.k8s.io/v1
metadata:
  name: backend
  namespace: dev
  annotations:
    cert-manager.io/cluster-issuer: letsencrypt
    acme.cert-manager.io/http01-parentreffallback: "true"
spec:
  parentRef:
    name: eg
    namespace: envoy-gateway-system
  listeners:
    - name: https
      hostname: echo.example.com
      port: 443
      protocol: HTTPS
      tls:
        mode: Terminate
        certificateRefs:
          - name: backend-tls
```

With this annotation, cert-manager uses the parent Gateway (rather than the ListenerSet itself) as the `parentRef` on the HTTPRoute it creates to serve ACME HTTP-01 challenges. The Gateway's HTTP listener serves ACME HTTP-01 challenges for all tenant ListenerSets. The resulting Certificate will reference the Gateway:

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  annotations:
    acme.cert-manager.io/http01-parentrefkind: Gateway
    acme.cert-manager.io/http01-parentrefname: eg
    acme.cert-manager.io/http01-parentrefnamespace: envoy-gateway-system
  name: backend-tls
  namespace: dev
spec:
  dnsNames:
  - echo.example.com
  issuerRef:
    kind: ClusterIssuer
    name: letsencrypt
  secretName: backend-tls
  usages:
  - digital signature
  - key encipherment
```

## Inner workings diagram for developers

<object class="inline" data="/images/request-certificate-debug/gateway-shim-flow.svg"></object>

[1] https://cert-manager.io/docs/usage/certificate
