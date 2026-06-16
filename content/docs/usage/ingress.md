---
title: Annotated Ingress resource
description: 'cert-manager usage: Kubernetes Ingress'
---

> **Note:** The ingress-nginx controller was retired in March 2026 and no
> longer receives bug fixes or security patches. This page still applies to
> other Ingress controllers. If you use ingress-nginx, see
> [Ingress-nginx End-of-Life: What cert-manager Supports Today and What's Coming](/announcements/2025/11/26/ingress-nginx-eol-and-gateway-api)
> for migration options, including the [Gateway API](./gateway.md).
>
> **apiVersion:** networking.k8s.io/v1
> **kind:** Ingress

<div class="text-center">
<object class="inline" data="/images/request-certificate-overview/request-certificate-ingress.svg"></object>
</div>

A common use-case for cert-manager is requesting TLS signed certificates to
secure your ingress resources. This can be done by simply adding annotations to
your `Ingress` resources and cert-manager will facilitate creating the
`Certificate` resource for you. A small sub-component of cert-manager,
ingress-shim, is responsible for this.

## How It Works

The sub-component ingress-shim watches `Ingress` resources across your cluster.
If it observes an `Ingress` with annotations described in the [Supported
Annotations](#supported-annotations) section, it will ensure a `Certificate`
resource with the name provided in the `tls.secretName` field and configured as
described on the `Ingress` exists in the `Ingress`'s namespace. For example:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  annotations:
    # add an annotation indicating the issuer to use.
    cert-manager.io/cluster-issuer: nameOfClusterIssuer
  name: myIngress
  namespace: myIngress
spec:
  rules:
  - host: example.com
    http:
      paths:
      - pathType: Prefix
        path: /
        backend:
          service:
            name: myservice
            port:
              number: 80
  tls: # < placing a host in the TLS config will determine what ends up in the cert's subjectAltNames
  - hosts:
    - example.com
    secretName: myingress-cert # < cert-manager will store the created certificate in this secret.
```

## Supported Annotations

You can specify the following annotations on `Ingress` resources in order to
trigger `Certificate` resources to be automatically created:

- `cert-manager.io/issuer`: the name of the Issuer that should issue the
  certificate required for this `Ingress`.

  > ⚠️ This annotation does _not_ assume a namespace scoped issuer. It will
  default to `cert-manager.io` `Issuer`, however in case of external issuer types,
  this should be used for both namespaced and cluster scoped issuer types.

  > ⚠️ If a namespace scoped issuer is used then the issuer *must* be in
  the same namespace as the `Ingress` resource.

- `cert-manager.io/cluster-issuer`: the name of a `cert-manager.io` `ClusterIssuer`
  to acquire the certificate required for this `Ingress`. It does not matter in
  which namespace your `Ingress` resides, as `ClusterIssuers` are non-namespaced
  resources.

  > ⚠️ This annotation is a shortcut to refer to
  `cert-manager.io` `ClusterIssuer` without having to specify group and kind. It is
  _not_ intended to be used to specify an external cluster-scoped issuer- please
  use `cert-manager.io/issuer` annotation for those.

- `cert-manager.io/issuer-kind`: the kind of the external issuer resource, for
  example `AWSPCAIssuer`. This is only necessary for out-of-tree issuers.

- `cert-manager.io/issuer-group`: the API group of the external issuer
  controller, for example `awspca.cert-manager.io`. This is only necessary for
  out-of-tree issuers.

- `kubernetes.io/tls-acme: "true"`: this annotation requires additional
  configuration of the ingress-shim [see below](#optional-configuration).
  Namely, a default Issuer must be specified as arguments to the ingress-shim
  container.

- `acme.cert-manager.io/http01-ingress-class`: this annotation allows you to
  configure the `kubernetes.io/ingress.class` that will be used to solve challenges
  for this ingress. Customizing this is useful when you are trying to secure internal
  services, and need to solve challenges using a different ingress class to that
  of the ingress. If not specified and the `acme-http01-edit-in-place` annotation
  is not set, this defaults to the `http01.ingress.class` defined in the Issuer resource.

- `acme.cert-manager.io/http01-ingress-ingressclassname`: this annotation allows you to
  configure the `spec.ingressClassName` that will be used to solve challenges
  for this ingress. Customizing this is useful when you are trying to secure internal
  services, and need to solve challenges using a different ingress class to that
  of the ingress. If not specified and the `acme-http01-edit-in-place` annotation
  is not set, this defaults to the `http01.ingress.ingressClassName` defined in the
  Issuer resource.

- `acme.cert-manager.io/http01-edit-in-place: "true"`: this controls whether the
  ingress is modified 'in-place', or a new one is created specifically for the
  HTTP01 challenge. If present, and set to "true", the existing ingress will be
  modified. Any other value, or the absence of the annotation assumes "false".
  This annotation will also add the annotation
  `"cert-manager.io/issue-temporary-certificate": "true"` onto created
  certificates which will cause a [temporary
  certificate](../usage/certificate.md#temporary-certificates-whilst-issuing) to be set
  on the resulting `Secret` until the final signed certificate has been returned.
  This is useful for keeping compatibility with the `ingress-gce` component.

- `cert-manager.io/common-name`: (optional) this annotation allows you to
  configure `spec.commonName` for the Certificate to be generated.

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
  Supports comma-separated values e.g. "10978342379280287615,1111144445555522228888"

- `cert-manager.io/duration`: (optional) this annotation allows you to
  configure `spec.duration` field for the Certificate to be generated.

- `cert-manager.io/renew-before`: (optional) this annotation allows you to
  configure `spec.renewBefore` field for the Certificate to be generated.

- `cert-manager.io/usages`: (optional) this annotation allows you to configure
  `spec.usages` field for the Certificate to be generated. Pass a string with
  comma-separated values i.e "key agreement,digital signature, server auth"

- `cert-manager.io/revision-history-limit`: (optional) this annotation allows you to
  configure `spec.revisionHistoryLimit` field to limit the number of CertificateRequests to be kept for a Certificate.
  Minimum value is 1. If unset all CertificateRequests will be kept.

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
  Because the Ingress shim overwrites manual edits to the Certificate it manages, set this annotation on the Ingress
  rather than editing `spec.privateKey.size` on the Certificate.

- `cert-manager.io/private-key-rotation-policy`: (optional) this annotation allows you to
  configure `spec.privateKey.rotationPolicy` field to set the rotation policy of the private key for a Certificate.
  Valid values are `Never` and `Always`. If unset a rotation policy `Always` will be used.

- `cert-manager.io/secret-template`: (optional) this annotation allows you to
  set the `spec.secretTemplate` field of the generated Certificate.
  The value is a JSON representation of `secretTemplate` and must not contain any unknown fields.
  `secretTemplate` accepts `annotations` and `labels` maps, which are copied onto the `Secret` that stores the certificate.
  For example: `cert-manager.io/secret-template: '{"labels": {"my-label": "value"}, "annotations": {"kubed.appscode.com/sync": "true"}}'`.

## Copying annotations to the Certificate

> ℹ️ This feature was added in cert-manager `v1.18.0`.

It is possible to copy any specific custom annotation into the generated `Certificate` objects.
For example, to copy the annotation: `venafi.cert-manager.io/custom-fields` from the Ingress to the Certificate,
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

Then you can add the annotation to the Ingress resource:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  annotations:
    # custom configuration
    venafi.cert-manager.io/custom-fields: `[ {"name": "field-name", "value": "field value"}]`
  name: myIngress
  namespace: myIngress
```

## Generate multiple certificates with multiple ingresses

If you need to generate certificates from multiple ingresses make sure it has the issuer annotation.
Besides the annotation, it is necessary that each ingress possess a unique `tls.secretName`

## Optional Configuration

The ingress-shim sub-component is deployed automatically as part of
installation.

The old [kube-lego](https://github.com/jetstack/kube-lego) `kubernetes.io/tls-acme: "true"`
annotation is an alternate method to fully automated TLS.
If this annotation is set, the other annotations are not needed,
but in order to use it you will need to configure a default Issuer when deploying cert-manager.
This can be done by adding the following
`--set` when deploying using Helm:

```bash
   --set ingressShim.defaultIssuerName=letsencrypt-prod \
   --set ingressShim.defaultIssuerKind=ClusterIssuer \
   --set ingressShim.defaultIssuerGroup=cert-manager.io
```

Or by adding the following arguments to the cert-manager deployment
`podTemplate` container arguments:

```
  - --default-issuer-name=letsencrypt-prod
  - --default-issuer-kind=ClusterIssuer
  - --default-issuer-group=cert-manager.io
```

In the above example, cert-manager will create `Certificate` resources that
reference the `ClusterIssuer` `letsencrypt-prod` for all Ingresses that have a
`kubernetes.io/tls-acme: "true"` annotation.

Issuers configured via specific annotations have a preference over the default issuer. If a default issuer is configured via CLI flags and a `cert-manager.io/cluster-issuer` or `cert-manager.io/issuer` annotation also has been added to an `Ingress`, the created `Certificate` will refer to the issuer configured via annotation.

When `kubernetes.io/tls-acme: "true"` hasn't been set, automatic certificate deployment may still occur based on the `cert-manager.io/issuer`, `cert-manager.io/issuer-kind`, and `cert-manager.io/issuer-group` annotations.

If all annotations are absent, then manual deployment is necessary: create Certificate resources directly, and assign the resulting `Secret` to the `Ingress`.

For more information on deploying cert-manager, read the [installation
guide](../installation/README.md).

## Troubleshooting

If you do not see a `Certificate` resource being created after applying the ingress-shim annotations check that at least `cert-manager.io/issuer` or `cert-manager.io/cluster-issuer` is set. If you want to use `kubernetes.io/tls-acme: "true"` make sure to have checked all steps above and you might want to look for errors in the cert-manager pod logs if not resolved.

## Inner workings diagram for developers

<object class="inline" data="/images/request-certificate-debug/ingress-shim-flow.svg"></object>

[1] https://cert-manager.io/docs/usage/certificate
