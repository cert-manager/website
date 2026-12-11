---
title: Upgrading from v1.21 to v1.22
description: 'cert-manager installation: Upgrading v1.21 to v1.22'
---

Before upgrading cert-manager from 1.21 to 1.22, please read the following important notes about breaking changes in 1.22.

Upgrading does not reissue your existing certificates. Most of these changes take effect when a Certificate is next issued, or when you next edit it.

1. **The default curve for ECDSA private keys has changed from P-256 to P-384.**

   This affects Certificates that set `spec.privateKey.algorithm: ECDSA`
   without setting `spec.privateKey.size`. P-256 remains fully supported; only
   the implicit default has changed.

   **Upgrading does not re-issue anything by itself.** A stored P-256 key still
   satisfies a Certificate that leaves `spec.privateKey.size` unset, so
   affected Certificates stay `Ready` and keep their current key and
   certificate. They move to P-384 the next time they are issued.

   **Before you upgrade**, check any admission policy written against the old
   default. A policy that pins the ECDSA key size — for example an
   approver-policy `maxSize` of `256` — will deny the new P-384 requests once
   affected Certificates start renewing. Also check any limit on key type or
   curve at your issuer or CA, for example the `AllowedKeyAlgorithms` of an
   AWS ACM ACME endpoint. If the CA will not sign a P-384 request, the renewal
   fails and the certificate eventually expires.

   > 📖 See [ECDSA default key size](#ecdsa-default-key-size) below for the
   > full details, and
   > [Release 1.22 notes](../release-notes/release-notes-1.22.md) for more
   > information.

2. **ECDSA and Ed25519 Certificates no longer request `key encipherment`.**

   A Certificate with an ECDSA or Ed25519 private key and no `spec.usages` now
   requests only the `digital signature` key usage, as RFC 8813 and RFC 8410
   require. Previously it also requested `key encipherment`.

   External issuers that check the CSR key usages with the cert-manager
   library will reject these requests until they are updated. This includes
   issuers built with issuer-lib that call `CertificateTemplate()`
   ([cert-manager/issuer-lib#572](https://github.com/cert-manager/issuer-lib/issues/572)).
   If you use such an issuer, check that it has been updated before you
   upgrade. Until it has, set `spec.usages` explicitly on the affected
   Certificates, for example:

   ```yaml
   spec:
     usages:
       - digital signature
       - key encipherment
   ```

   > 📖 Read [ECDSA and Ed25519 Certificates no longer request `key encipherment`](../release-notes/release-notes-1.22.md#ecdsa-and-ed25519-certificates-no-longer-request-key-encipherment)
   > for more information.

3. **The webhook and the CA and SelfSigned issuers validate more strictly.**

   These checks reject input that used to produce a broken or unexpected
   certificate. In most cases you can still update an existing resource that
   breaks a rule, as long as you do not change the affected field. Before you
   upgrade, check any manifests you apply, for example in GitOps repositories,
   for:

   - duplicate entries in `spec.dnsNames` or `spec.ipAddresses`;
   - a `spec.renewBeforePercentage` that makes the effective `renewBefore`
     shorter than 5 minutes, or a value outside 1 to 99;
   - invalid CIDRs in `spec.nameConstraints`;
   - a `windowDuration` that is not greater than 0 in `spec.renewal.windows`;
   - a DNS-01 solver that sets `acmeDNS` together with another provider;
   - a `spec.literalSubject` that does not follow RFC 4514;
   - PEM blocks whose label does not match their contents.

   > 📖 Read [Stricter validation](../release-notes/release-notes-1.22.md#stricter-validation)
   > for more information.

   The CA and SelfSigned issuers also reject a CSR that contains an
   unrecognized extended key usage OID. This only affects CertificateRequest
   and CertificateSigningRequest resources with hand-built CSRs. If you rely
   on these issuers to sign a custom OID, there is no replacement yet: remove
   the OID from the CSR or use another issuer, and tell us what you need in
   [cert-manager/cert-manager#7751](https://github.com/cert-manager/cert-manager/issues/7751).

   > 📖 Read [The CA and SelfSigned issuers no longer sign custom extended key usage OIDs](../release-notes/release-notes-1.22.md#the-ca-and-selfsigned-issuers-no-longer-sign-custom-extended-key-usage-oids)
   > for more information.

4. **`cnameStrategy: Follow` no longer follows CNAME records synthesized by a
   wildcard record.**

   If you delegate DNS-01 challenges with a wildcard record such as
   `*.example.com`, create an explicit CNAME record at
   `_acme-challenge.<domain>` instead.

   > 📖 Read [ACME](../release-notes/release-notes-1.22.md#acme) for more
   > information.

5. **ACME HTTP-01 solver Pods use the controller's log format.**

   When the controller runs with a non-default log format, such as `json`, the
   solver Pod gets the same `--logging-format` flag. Solver images older than
   v1.22 do not accept this flag.

   If you pin `--acme-http01-solver-image` to an older image and use a
   non-default log format, update the solver image to v1.22 as part of the
   upgrade. Otherwise the solver Pods will crash-loop.

   > 📖 Read [ACME](../release-notes/release-notes-1.22.md#acme) for more
   > information.

6. **With `ServerSideApply` enabled, the ingress-shim owns the whole
   Certificate spec it creates.**

   This only affects you if you enable the `ServerSideApply` feature gate. The
   ingress-shim now reverts manual edits to the Certificates it creates from
   Ingress and Gateway resources. Set those fields with annotations on the
   Ingress or Gateway instead.

   > 📖 Read [Server-side apply fixes](../release-notes/release-notes-1.22.md#server-side-apply-fixes)
   > for more information.

## ECDSA default key size

### What changed

| `spec.privateKey` | v1.21 and earlier | v1.22 |
|---|---|---|
| `algorithm: ECDSA`, `size` unset | P-256 | P-384 |
| `algorithm: ECDSA`, `size: 256` | P-256 | P-256 |
| `algorithm: ECDSA`, `size: 384` | P-384 | P-384 |

### When an existing Certificate moves to P-384

This depends on `spec.privateKey.rotationPolicy`:

- With `rotationPolicy: Always` (the default), the Certificate moves to P-384
  at its next renewal, when a fresh key is generated. No action is required unless
  you want to stay with P-256.
- With `rotationPolicy: Never`, the P-256 key is kept and reused indefinitely,
  because cert-manager is not permitted to replace it. The Certificate keeps
  renewing as normal with its existing key, and a `ReusedLegacyKey` event
  records the situation each time it is issued.

### Moving a Certificate to P-384 sooner

Leave `spec.privateKey.size` unset, make sure `spec.privateKey.rotationPolicy`
is `Always`, and renew the Certificate:

```bash
cmctl renew my-certificate
```

### Staying on P-256

Set the size explicitly, which records the choice and is unaffected by any
future change to the default:

```yaml
spec:
  privateKey:
    algorithm: ECDSA
    size: 256
```

For Certificates managed by the Ingress or Gateway shim, set the
`cert-manager.io/private-key-size` annotation on the Ingress, Gateway or
ListenerSet that owns the Certificate instead, because the shim overwrites
manual edits to the Certificate it manages. A ListenerSet does not inherit
this annotation from its parent Gateway, so set it on the ListenerSet itself.
See [Securing Ingress Resources](../../usage/ingress.md) and
[Securing Gateway Resources](../../usage/gateway.md).

### Rolling back

A cert-manager release older than v1.22 expects a P-256 key when
`spec.privateKey.size` is unset. After a rollback, it treats the P-384 key of
each such Certificate as not matching the spec, and those Certificates all
become not `Ready` at once:

- With `rotationPolicy: Always`, cert-manager re-issues each of them with a
  new P-256 key.
- With `rotationPolicy: Never`, cert-manager cannot replace the key. The
  Certificate stays not `Ready` and stops renewing, with a
  `CannotRegenerateKey` event, until you change it.

To avoid this, set `spec.privateKey.size: 384` on those Certificates — the
size of the key they already hold — *before* you roll back. For Certificates
managed by the Ingress or Gateway shim, set the
`cert-manager.io/private-key-size: "384"` annotation on the Ingress, Gateway
or ListenerSet that owns the Certificate instead.

## Next Steps

From here on, you can follow the [regular upgrade process](../../installation/upgrade.md).
