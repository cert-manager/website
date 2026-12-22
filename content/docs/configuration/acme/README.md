---
title: ACME
description: 'cert-manager configuration: ACME Issuers'
---

The ACME Issuer type represents a single account registered with the Automated
Certificate Management Environment (ACME) Certificate Authority server. When you
create a new ACME `Issuer`, cert-manager will generate a private key which is
used to identify you with the ACME server.

Certificates issued by public ACME servers are typically trusted by client's
computers by default. This means that, for example, visiting a website that is
backed by an ACME certificate issued for that URL, will be trusted by default by
most client's web browsers. ACME certificates are typically free.

## Solving Challenges

In order for the ACME CA server to verify that a client owns the domain, or
domains, a certificate is being requested for, the client must complete
"challenges". This is to ensure clients are unable to request certificates for
domains they do not own and as a result, fraudulently impersonate another's
site. As detailed in the [RFC8555](https://tools.ietf.org/html/rfc8555),
cert-manager offers two challenge validations - HTTP01 and DNS01 challenges.

[HTTP01](./http01/README.md) challenges are completed by presenting a computed
key, that should be present at a HTTP URL endpoint and is routable over the
internet. This URL will use the domain name requested for the certificate. Once
the ACME server is able to get this key from this URL over the internet, the
ACME server can validate you are the owner of this domain. When a HTTP01
challenge is created, cert-manager will automatically configure your cluster
ingress to route traffic for this URL to a small web server that presents this
key.

[DNS01](./dns01/README.md) challenges are completed by providing a computed key
that is present at a DNS TXT record. Once this TXT record has been propagated
across the internet, the ACME server can successfully retrieve this key via a
DNS lookup and can validate that the client owns the domain for the requested
certificate. With the correct permissions, cert-manager will automatically
present this TXT record for your given DNS provider.

For more detail on challenge lifecycle, self-checks, and the intentionally
conservative challenge scheduling and back-pressure behavior, see [ACME Orders
and Challenges](../../concepts/acme-orders-challenges.md). In shared deployments,
if you need tighter control over which workloads may request certificates for
which names, see the [policy documentation](../../policy/README.md). If you are
debugging a failed issuance flow, see [Troubleshooting Problems with ACME /
Let's Encrypt Certificates](../../troubleshooting/acme.md).

## Configuration

### Creating a Basic ACME Issuer

All ACME `Issuers` follow a similar configuration structure - a clients `email`,
a `server` URL, a `privateKeySecretRef`, and one or more `solvers`. Below is an
example of a simple ACME issuer:

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-staging
spec:
  acme:
    # You must replace this email address with your own.
    email: user@example.com
    # If the ACME server supports profiles, you can specify the profile name here.
    # See #acme-certificate-profiles below.
    profile: tlsserver
    server: https://acme-staging-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      # Secret resource that will be used to store the account's private key.
      # This is your identity with your ACME provider. Any secret name may be
      # chosen. It will be populated with data automatically, so generally
      # nothing further needs to be done with the secret. If you lose this
      # identity/secret, you will be able to generate a new one and generate
      # certificates for any/all domains managed using your previous account,
      # but you will be unable to revoke any certificates generated using that
      # previous account.
      name: example-issuer-account-key
    # Add a single challenge solver, HTTP01 using nginx
    solvers:
    - http01:
        ingress:
          ingressClassName: nginx
```

Solvers come in the form of [`dns01`](./dns01/README.md) and
[`http01`](./http01/README.md) stanzas. For more information on how to configure
these solver types, visit their respective documentation -
[DNS01](./dns01/README.md), [HTTP01](./http01/README.md).

### Skip the self-check with `waitInsteadOfSelfCheck`

> ℹ️ This feature is available in cert-manager `>= v1.21.0`.

The `waitInsteadOfSelfCheck` solver option skips cert-manager's own
[self-check](../../concepts/acme-orders-challenges.md#challenge-lifecycle)
and instead waits a configured duration after presentation before asking the
ACME server to validate the challenge.

You can set this field on either an `http01` or `dns01` solver entry.

This is aimed at environments such as:

- NAT loopback limitations, where cert-manager cannot reach the public address that the
  ACME server can reach;
- split-horizon DNS, where cert-manager resolves a different address than the
  ACME server does; or
- public/private ingress topologies where cert-manager only sees the internal
  path but the ACME server validates against the external path.

The behavior when `waitInsteadOfSelfCheck` is set is:

- cert-manager presents the challenge as usual;
- cert-manager records the time of first presentation in `status.presentedAt`;
- cert-manager skips its own self-check; and
- once the configured duration has elapsed since `status.presentedAt`,
  cert-manager asks the ACME server to validate the challenge.

For example:

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-staging
spec:
  acme:
    email: user@example.com
    server: https://acme-staging-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: example-issuer-account-key
    solvers:
    - http01:
        ingress:
          ingressClassName: nginx-public
      # or use dns01: instead of http01: for split-horizon DNS scenarios
      waitInsteadOfSelfCheck: 30s
```

This is an advanced escape hatch for cases where cert-manager cannot directly
observe the same validation path as the ACME server.

Choose the delay conservatively. If it is too short, the ACME server may still
start validation before your solver resources are reachable. If it is too long,
certificate issuance will wait longer than necessary.

A value of `0` is permitted: cert-manager skips the self-check and asks the ACME
server to validate immediately after presentation. In this case cert-manager
relies on the ACME server's own validation retries
([RFC 8555 section 8.2](https://www.rfc-editor.org/rfc/rfc8555#section-8.2)) to
succeed once the challenge has propagated. Negative durations are rejected by the
validating webhook.

### ACME Certificate Profiles

> ℹ️ This feature is available in cert-manager `>= v1.18.0`.

An ACME Server *may* offer a selection of different certificate profiles to ACME Clients.

Use the optional `profile` field in the `Issuer` or `ClusterIssuer` to select a profile for your ACME orders.

Let's Encrypt already offers [a selection of profiles](https://letsencrypt.org/docs/profiles/).
Other ACME servers may not yet support profiles or they might offer different profiles, so check your ACME server's documentation to see what profiles are available.

You can find out if your ACME server supports profiles by downloading the directory object.
For example:

```bash
curl -fsSL https://acme-staging-v02.api.letsencrypt.org/directory
```

If profiles are supported you will see "profiles" among the fields of the JSON object.

If you do not specify a profile, the ACME server will use its default profile,
which in the case of Let's Encrypt, is the `classic` profile.

> ⚠️ If you specify a profile and connect to an ACME server that does not yet support the [ACME Profiles Extension][rfc],
> cert-manager will report an error on the CertificateRequest resource.
>
> ℹ️ If you specify a profile which the ACME server does not recognize,
> cert-manager will report an error on the CertificateRequest resource.
>
> 📖 Read [ACME protocol extension for certificate profiles (IETF draft)][rfc] to learn more..

[rfc]: https://datatracker.ietf.org/doc/draft-aaron-acme-profiles/

### ACME Renewal Information (ARI)

> ℹ️ This feature is available in cert-manager `>= v1.21.0`.
> It is an alpha feature and is disabled by default.

An ACME server *may* suggest when each certificate should be renewed.
This lets the server spread renewals over time, and ask for an early renewal
when it plans to revoke a certificate.

To use it, enable the `ACMEUseARI` feature gate on the cert-manager controller:

```yaml
# values.yaml
config:
  featureGates:
    ACMEUseARI: true
```

The corresponding Helm command is:

```sh
helm upgrade --install cert-manager oci://quay.io/jetstack/charts/cert-manager \
  --namespace cert-manager \
  --set config.featureGates.ACMEUseARI=true
```

No change to your `Issuer` or `ClusterIssuer` is needed.

You can find out if your ACME server supports ARI by downloading the directory object.
For example:

```bash
curl -fsSL https://acme-staging-v02.api.letsencrypt.org/directory
```

If ARI is supported you will see "renewalInfo" among the fields of the JSON object.
If it is not supported, cert-manager renews the certificate at the usual time.
That time is set by `renewBefore` or `renewBeforePercentage`, and by
[renewal windows](../../usage/certificate.md#renewal-policies-and-renewal-windows) if you have configured them.

When the feature gate is enabled and the ACME server supports ARI:

- cert-manager asks the server for the suggested renewal window of each certificate,
  and asks again as often as the server requests.
- It chooses a random time inside that window and renews the certificate then.
  The `renewBefore` and `renewBeforePercentage` fields are not used.
- The renewal order tells the server which certificate it replaces.

The `Certificate` status shows what the server suggested:

```yaml
status:
  renewalTime: "2026-03-03T09:43:19Z"
  acme:
    ari:
      suggestedWindow:
        start: "2026-03-02T00:00:00Z"
        end: "2026-03-07T00:00:00Z"
      lastChecked: "2026-01-01T00:00:00Z"
      nextCheck: "2026-01-01T06:00:00Z"
```

If cert-manager cannot fetch the renewal information, it records the error in
`status.acme.ari.lastError` and in a Warning event on the `Certificate`.

To turn ARI off for one issuer, set `renewalInformationSource` to `None`.
This field is available in cert-manager `>= v1.22.0`:

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-staging
spec:
  acme:
    server: https://acme-staging-v02.api.letsencrypt.org/directory
    renewalInformationSource: None
```

> ⚠️ When ARI is in use, the suggested window takes precedence over `spec.renewal.windows`.
> See [Renewal windows and ACME Renewal Information](../../usage/certificate.md#renewal-windows-and-acme-renewal-information-ari).
>
> 📖 Read [RFC 9773: ACME Renewal Information](https://www.rfc-editor.org/rfc/rfc9773) to learn more.

### External Account Bindings

cert-manager supports using External Account Bindings with your ACME account.
External Account Bindings are used to associate your ACME account with an
external account such as a CA custom database. This is typically not needed for
most cert-manager users unless you know it is explicitly needed.

External Account Bindings require two fields on an ACME `Issuer` which
represents your ACME account. These fields are:

- `keyID` - the key ID or account ID of which your external account binding is indexed by the
external account manager
- `keySecretRef` - the name and key of a secret containing a base 64 encoded
URL string of your external account symmetric MAC key

> Note: In _most_ cases, the MAC key must be encoded in `base64URL`. The
> following command will base64-encode a key and convert it to `base64URL`:
>
> ```console
> $ echo 'my-secret-key' | base64 -w0 | sed -e 's/+/-/g' -e 's/\//_/g' -e 's/=//g'
> ```
>
> You can then create the Secret resource with:
>
> ```console
> $ kubectl create secret generic eab-secret --from-literal \
>   secret={base64 encoded secret key}
> ```

An example of an ACME issuer with an External Account Binding is as follows.

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: my-acme-server-with-eab
spec:
  acme:
    email: user@example.com
    server: https://my-acme-server-with-eab.com/directory
    externalAccountBinding:
      keyID: my-keyID-1
      keySecretRef:
        name: eab-secret
        key: secret
    privateKeySecretRef:
      name: example-issuer-account-key
    solvers:
    - http01:
        ingress:
          ingressClassName: nginx
```

> Note: cert-manager versions pre-`v1.3.0` also required users to specify the
> MAC algorithm for EAB by setting
> `Issuer.spec.acme.externalAccountBinding.keyAlgorithm` field. This field is
> now deprecated because the upstream Go `x/crypto` library hardcodes the algorithm
> to `HS256`. (See related discussion upstream
> [`CL#41430`](https://github.com/golang/go/issues/41430)).
### Reusing an ACME Account

You may want to reuse a single ACME account across multiple clusters. This
might especially be useful when using EAB. If the `disableAccountKeyGeneration`
field is set, cert-manager will not create a new ACME account and use the
existing key specified in `privateKeySecretRef`. Note that the
`Issuer`/`ClusterIssuer` will not be ready and will continue to retry until the
`Secret` is provided.

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: my-acme-server-with-existing-acme-account
spec:
  acme:
    email: user@example.com
    disableAccountKeyGeneration: true
    privateKeySecretRef:
      name: example-issuer-account-key
```


### Adding Multiple Solver Types

You may want to use different types of challenge solver configurations for
different ingress controllers, for example if you want to issue wildcard
certificates using `DNS01` alongside other certificates that are validated using
`HTTP01`.

The `solvers` stanza has an optional `selector` field, that can be used to
specify which `Certificates`, and further, what DNS names *on those*
`Certificates` should be used to solve challenges.

There are three selector types that can be used to form the requirements that a
`Certificate` must meet in order to be selected for a solver - `matchLabels`,
`dnsNames` and `dnsZones`. You can have any number of these three selectors on a
single solver.


#### Match Labels

The `matchLabel` selector requires that all `Certificates` match all of
the labels that are defined in the string map list of that stanza. For example,
the following `Issuer` will only match on `Certificates` that have the labels
`"user-cloudflare-solver": "true"` and `"email": "user@example.com"`.

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-staging
spec:
  acme:
    ...
    solvers:
    - dns01:
        cloudflare:
          email: user@example.com
          apiKeySecretRef:
            name: cloudflare-apikey-secret
            key: apikey
      selector:
        matchLabels:
          "use-cloudflare-solver": "true"
          "email": "user@example.com"
```

#### DNS Names

The `dnsNames` selector is a list of exact DNS names that should be mapped to a
solver.  This means that `Certificates` containing any of these DNS names will
be selected.  If a match is found, a `dnsNames` selector will take precedence
over a [`dnsZones`](#dns-zones) selector. If multiple solvers match with the
same `dnsNames` value, the solver with the most matching labels in
[`matchLabels`](#match-labels) will be selected. If neither has more matches,
the solver defined earlier in the list will be selected.

The following example will solve challenges of `Certificates` with DNS names
`example.com` and `*.example.com` for these domains.

> Note: `dnsNames` take an exact match and do not resolve wildcards, meaning the
> following `Issuer` *will not* solve for DNS names such as `foo.example.com`.
> Use the [`dnsZones`](#dns-zones) selector type to match all subdomains within
> a zone.

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-staging
spec:
  acme:
    ...
    solvers:
    - dns01:
        cloudflare:
          email: user@example.com
          apiKeySecretRef:
            name: cloudflare-apikey-secret
            key: apikey
      selector:
        dnsNames:
        - 'example.com'
        - '*.example.com'
```

#### DNS Zones

The `dnsZones` stanza defines a list of DNS zones that can be solved by this
solver. If a DNS name is an exact match, or a subdomain of any of the specified
`dnsZones`, this solver will be used, unless a more specific
[`dnsNames`](#dns-names) match is configured. This means that `sys.example.com`
will be selected over one specifying `example.com` for the domain
`www.sys.example.com`. If multiple solvers match with the same `dnsZones` value,
the solver with the most matching labels in [`matchLabels`](#match-labels) will
be selected. If neither has more matches, the solver defined earlier in the list
will be selected.

In the following example, this solver will resolve challenges for the domain
`example.com`, as well as all of its subdomains `*.example.com`.

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-staging
spec:
  acme:
    ...
    solvers:
    - dns01:
        cloudflare:
          email: user@example.com
          apiKeySecretRef:
            name: cloudflare-apikey-secret
            key: apikey
      selector:
        dnsZones:
        - 'example.com'
```

#### All Together

Each solver is able to have any number of the three selector types defined. In
the following example, the `DNS01` solver for CloudFlare will be used to solve
challenges for domains for `Certificates` that contain the DNS names
`a.example.com` and `b.example.com`. The `DNS01` solver for Google CloudDNS will
be used to solve challenges for `Certificates` whose DNS names match
zone `test.example.com` and all of its subdomains (e.g. `foo.test.example.com`).

For all other challenges, the `HTTP01` solver will be used *only* if the
`Certificate` also contains the label `"use-http01-solver": "true"`.

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-staging
spec:
  acme:
    ...
    solvers:
    - http01:
        ingress:
          ingressClassName: nginx
      selector:
        matchLabels:
          "use-http01-solver": "true"
    - dns01:
        cloudflare:
          email: user@example.com
          apiKeySecretRef:
            name: cloudflare-apikey-secret
            key: apikey
      selector:
        dnsNames:
        - 'a.example.com'
        - 'b.example.com'
    - dns01:
        cloudDNS:
          project: my-project-id
          hostedZoneName: 'test-example.com'
          serviceAccountSecretRef:
            key: sa
            name: gcp-sa-secret
      selector:
        dnsZones:
        - 'test.example.com' # This should be the DNS name of the zone
```

Each individual selector block can contain more than one selector type  for
example:

```yaml
solvers:
- dns01:
  cloudflare:
    email: user@example.com
    apiKeySecretRef:
      name: cloudflare-apikey-secret
      key: apikey
  selector:
    matchLabels:
     'email': 'user@example.com'
     'solver': 'cloudflare'
    dnsZones:
      - 'test.example.com'
      - 'example.dev'
```

In this case the `DNS01` solver for Cloudflare will only be used to solve a
challenge for a DNS name if the `Certificate` has a label from
`matchLabels` _and_ the DNS name matches a zone from `dnsZones`.

## Private ACME Servers

cert-manager should also work with private or self-hosted ACME servers, as long as they follow the ACME spec.

If your ACME server doesn't use a publicly trusted certificate, you can pass a trusted CA to use when creating your
issuer, from cert-manager 1.11 onwards:

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: my-acme-server-issuer
spec:
  acme:
    server: https://my-acme-server.example.com
    caBundle: <base64 encoded CA Bundle in PEM format>
    ...
```


{/* The empty link below preserves old links to #alternative-certificate-chain", which matched the old title of this section */}
<a id="alternative-certificate-chain"></a>
## Alternative Certificate Chains

It's possible to choose alternative certificate chains when fetching a certificate from an ACME server. This allows issuers to gracefully roll people over to a new root certificate during a transition period; the most famous example was the Let's Encrypt ["ISRG Root" changeover](https://community.letsencrypt.org/t/transition-to-isrgs-root-delayed-until-jan-11-2021/125516).

This functionality is not exclusive to Let's Encrypt; if your ACME server supports signing by multiple CAs you can use `preferredChain` with the value of the Common Name of the chain you want in the Issuer part of the certificate. If the common name matches a difference chain, the server can choose to use and return that new chain.

If the `preferredChain` does not match a certificate the server will return whatever it considers to be its default certificate.

By way of an example, below is how a user would have requested an alternative chain before the (now completed) "ISRG Root" changeover, but note that since this change has already happened there's no need for this with Let's Encrypt any more:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: letsencrypt
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    preferredChain: "ISRG Root X1"
```
