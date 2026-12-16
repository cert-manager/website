---
slug: external-issuer-migration 
title: "cert-manager's first external issuer migration!"
description: Migration of in-tree Vault issuer to external issuer!
date: "2026-12-16T09:00:00Z"
---

Cert-Manager has officially begun the process of migrating in-tree issuers to an external issuer based off of [issuer-lib](https://github.com/cert-manager/issuer-lib). Issuer-lib is a library developed and maintained by cert-manager specifically for the purpose of building external issuers.

In this post, we briefly explain why this is a necessary step and how the migration will work over the next releases.

## Background

Cert-Manager, historically, has several [in-tree issuers](https://cert-manager.io/docs/configuration/issuers/) like acme-issuer, vault-issuer, ca-issuer etc. These issuers introduce their own set of dependencies that make the cert-manager binary larger and also more prone to supply chain vulnerabilities. To make matters worse, issuers like acme also have different kinds of solvers that have their own providers that actually solve the challenge. These expose us to various cloud dependencies that have more frequent updates than the core dependencies cert-manager requires.

To alleviate these challenges, cert-manager maintainers decided to move to external issuers and migrate all the in-tree issuers one at a time. This was approved [here](https://github.com/cert-manager/community/pull/73) and agreed upon by the community.

## Approach

* Each external issuer will primarily implement two functions:

    * `Check`: The Check function is used by the Issuer controllers. If it returns a normal error, the controller will retry with backoff until the Check function succeeds.

    * `Sign`: The Sign function is used by the CertificateRequest controller. If it returns a normal error, the Sign function will be retried as long as we have not spent more than the configured MaxRetryDuration after the certificate request was created.

* The cert-manager Helm chart provides a map, `externalIssuers`, of the in-tree issuers that are ready for external testing. Enabling it for an issuer installs the external issuer as part of the cert-manager Helm release, and disables the in-tree `certificaterequests` and `certificatesigningrequests` controllers for that issuer. This is highlighted [here](https://github.com/cert-manager/cert-manager/blob/819b68c4924e4bf996e2c81ff55e63df3acf99e8/deploy/charts/cert-manager/templates/deployment.yaml#L117). See [Using the external Vault issuer](https://cert-manager.io/docs/configuration/vault/#using-the-external-vault-issuer) for how to try it.

## Migration Status

This list will be updated as and when the migration of issuers proceed.

* [Vault](https://github.com/cert-manager/vault-issuer): Vault issuer will be available for external issuer testing in v1.22. This option is disabled by default, i.e. cert-manager still ships the in-tree Vault issuer and uses it unless you opt in. The [roadmap](https://github.com/cert-manager/community/blob/main/ROADMAP.md#issuer-migration) plans to make the external Vault issuer the default in v1.24 and to remove the in-tree Vault issuer in v1.26.
