---
title: Upgrading from v1.21 to v1.22
description: 'cert-manager installation: Upgrading v1.21 to v1.22'
---

Before upgrading cert-manager from 1.21 to 1.22, please read the following important notes:

1. The default curve for ECDSA private keys has changed from P-256 to P-384.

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
