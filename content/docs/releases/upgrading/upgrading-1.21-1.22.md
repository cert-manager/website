---
title: Upgrading from v1.21 to v1.22
description: 'cert-manager installation: Upgrading v1.21 to v1.22'
---

Before upgrading cert-manager from 1.21 to 1.22, please read the following important notes about breaking changes in 1.22.

Upgrading does not reissue your existing certificates. Most of these changes take effect when a Certificate is next issued, or when you next edit it.

1. **ECDSA Certificates default to the P-384 curve.**

   A Certificate with `spec.privateKey.algorithm: ECDSA` and no
   `spec.privateKey.size` now gets a P-384 key instead of a P-256 key.
   Existing certificates keep their P-256 key until they are next issued.

   If a CA or a client in your environment does not accept P-384 keys, set
   `spec.privateKey.size: 256` on those Certificates before you upgrade.

   > 📖 Read [ECDSA Certificates default to P-384](../release-notes/release-notes-1.22.md#ecdsa-certificates-default-to-p-384)
   > for more information.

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

## Next Steps

From here on, you can follow the [regular upgrade process](../../installation/upgrade.md).
