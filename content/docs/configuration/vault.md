---
title: Vault
description: 'cert-manager configuration: Vault Issuers'
---

> ⚠️ *Warning*: We have begun the process of migrating the in-tree vault issuer
> to an external vault issuer project [here](https://github.com/cert-manager/vault-issuer).
> This project is still maintained by cert-manager. Refer to [external-issuer](#using-the-external-vault-issuer) for what changes.


The `Vault` `Issuer` represents the certificate authority
[Vault](https://www.vaultproject.io/) - a multi-purpose secret store that can be
used to sign certificates for your Public Key Infrastructure (PKI). Vault is an
external project to cert-manager and as such, this guide will assume it has been
configured and deployed correctly, ready for signing. You can read more on how
to configure Vault as a certificate authority
[here](https://www.vaultproject.io/docs/secrets/pki/).

This `Issuer` type is typically used when Vault is already being used within
your infrastructure, or you would like to make use of its feature set where the
CA issuer alone cannot provide.

## Deployment

All Vault issuers share common configuration for requesting certificates,
namely the server, path, and CA bundle:

- Server is the URL whereby Vault is reachable.
- Path is the Vault path that will be used for signing. Note that the path
  *must* use the `sign` endpoint.
- CA bundle denotes an optional field containing a base64 encoded string of the
  Certificate Authority to trust the Vault connection. This is typically
  _always_ required when using an `https` URL.

Below is an example of a configuration to connect a Vault server.

> **Warning**: This configuration is incomplete as no authentication methods have
> been added.

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: vault-issuer
  namespace: sandbox
spec:
  vault:
    path: pki_int/sign/example-dot-com
    server: https://vault.local
    caBundle: <base64 encoded CA Bundle PEM file>
    auth:
      ...
```

### Accessing a Vault Server with mTLS enforced

In certain use cases, the [Vault Server could be configured to enforce clients to present a
client certificates](https://developer.hashicorp.com/vault/docs/configuration/listener/tcp#tls_require_and_verify_client_cert), those client certificates are just a transport layer enforcement, 
it does not provide any authentication and authorization mechanism to the Vault APIs itself. 

> 📖 Read about [configuring the Vault server TCP listener](https://developer.hashicorp.com/vault/docs/configuration/listener/tcp).

Please follow the steps below to configure Vault with mTLS enforced:
- Generate the bundle CA and the server TLS certificate:
```shell
step certificate create "Example Server Root CA" server_ca.crt server_ca.key \
  --profile root-ca \
  --not-after=87600h \
  --no-password \
  --insecure
   

step certificate create vault.vault server.crt server.key \
  --profile leaf \
  --not-after=8760h \
  --ca ./server_ca.crt \
  --ca-key server_ca.key \
  --no-password \
  --insecure
```
- Generate Vault client certificate and CA: 
```shell
step certificate create "Example Client Root CA" client_ca.crt client_ca.key \
  --profile root-ca \
  --not-after=87600h \
  --no-password \
  --insecure 

step certificate create client.vault client.crt client.key \
  --profile leaf \
  --not-after=8760h \
  --ca ./client_ca.crt \
  --ca-key client_ca.key \
  --no-password \
  --insecure
```
- Prepare the Vault installation, assuming you would be installing Vault in the Kubernetes cluster using the [official Helm chart](https://github.com/hashicorp/vault-helm):
  - Create the Vault namespace
```shell
kubectl create ns vault
```
  - Create a Kubernetes Secret in the same namespace where Vault will be installed and add the generated PKI files as following:
```shell
kubectl create secret generic vault-tls \
  --namespace vault \
  --from-file=server.key \
  --from-file=server.crt \
  --from-file=client_ca.crt \
  --from-file=client.crt \
  --from-file=client.key
```
  - Deploy Vault using the following values file:
  
  > ⚠️ These settings are designed for quick local testing only. They are insecure and not suitable for production use. 
```yaml
# vault-values.yaml
global:
   tlsDisable: false
injector:
  enabled: false
server:
  dataStorage:
    enabled: false
  standalone:
    enabled: true
    config: |
      listener "tcp" {
        address = "[::]:8200"
        cluster_address = "[::]:8201"
        tls_disable = false
        tls_client_ca_file = "/vault/tls/client_ca.crt"
        tls_cert_file = "/vault/tls/server.crt"
        tls_key_file = "/vault/tls/server.key"
        tls_require_and_verify_client_cert = true
      }
  extraArgs: "-dev-tls -dev-listen-address=[::]:8202"
  extraEnvironmentVars:
    VAULT_TLSCERT: /vault/tls/server.crt
    VAULT_TLSKEY: /vault/tls/server.key
    VAULT_CLIENT_CERT: /vault/tls/client.crt
    VAULT_CLIENT_KEY: /vault/tls/client.key
  volumes:
    - name: vault-tls
      secret:
        defaultMode: 420
        secretName: vault-tls
  volumeMounts:
    - mountPath: /vault/tls
      name: vault-tls
      readOnly: true
```

```shell
helm upgrade vault hashicorp/vault --install --namespace vault --create-namespace --values vault-values.yaml
```

- Configure Vault server for Kubernetes auth
```shell
kubectl -n vault exec pods/vault-0  -- \
        vault auth enable --tls-skip-verify kubernetes

kubectl -n vault exec pods/vault-0  -- \
        vault write --tls-skip-verify \
        auth/kubernetes/role/vault-issuer \
        bound_service_account_names=vault-issuer \
        bound_service_account_namespaces=application-1 \
        audience="vault://application-1/vault-issuer" \
        policies=vault-issuer \
        ttl=1m

kubectl -n vault exec pods/vault-0 -- \
        vault write --tls-skip-verify \
        auth/kubernetes/config \
        kubernetes_host=https://kubernetes.default
```
- Create application namespace
```shell
kubectl create ns application-1
```
- Create Service account
```shell
kubectl create serviceaccount -n application-1 vault-issuer
```
- Create Role and Binding
```yaml
# rbac.yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: vault-issuer
  namespace: application-1
rules:
  - apiGroups: ['']
    resources: ['serviceaccounts/token']
    resourceNames: ['vault-issuer']
    verbs: ['create']
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: vault-issuer
  namespace: application-1
subjects:
  - kind: ServiceAccount
    name: cert-manager
    namespace: cert-manager
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: vault-issuer
```
```shell
kubectl apply -f rbac.yaml
```
- Create Vault client certificate secret
```shell
kubectl create secret generic vault-client-tls \
  --namespace application-1 \
  --from-file=client.crt \
  --from-file=client.key \
  --from-file=server_ca.crt
```
- Create Issuer
```yaml
# vault-issuer.yaml 
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: vault-issuer
  namespace: application-1
spec:
  vault:
    path: pki_int/sign/application-1
    server: https://vault.vault:8200
    caBundleSecretRef:
      key: server_ca.crt
      name: vault-client-tls  
    clientCertSecretRef:
      name: vault-client-tls
      key: client.crt
    clientKeySecretRef:
      name: vault-client-tls
      key: client.key
    auth:
      kubernetes:
        role: vault-issuer
        mountPath: /v1/auth/kubernetes
        serviceAccountRef:
          name: vault-issuer
```
```shell
kubectl apply -f vault-issuer.yaml
```
- Check Issuer status
```shell
kubectl describe issuer -n application-1
```

## Authenticating

In order to request signing of certificates by Vault, the issuer must be able to
properly authenticate against it. cert-manager provides multiple approaches to
authenticating to Vault which are detailed below.

| Vault auth type                                                          | cert-manager issuer configuration |
| ------------------------------------------------------------------------ | ---------------------------------------------------------------------------- |
| [AppRole](https://developer.hashicorp.com/vault/docs/auth/approle)       | [A. Authenticating with a Vault AppRole](#a-authenticating-via-an-approle)   |
| [Token](https://developer.hashicorp.com/vault/docs/auth/token)           | [B. Authenticating with a Vault Token](#b-authenticating-with-a-token)       |
| [JWT/OIDC](https://developer.hashicorp.com/vault/docs/auth/jwt/oidc-providers/kubernetes) | [C. Authenticating with Kubernetes Service Accounts](#c-authenticating-with-kubernetes-service-accounts) > [Use JWT/OIDC Auth](#option-1-vault-authentication-method-use-jwtoidc-auth)              |
| [Kubernetes](https://developer.hashicorp.com/vault/docs/auth/kubernetes)                  | [C. Authenticating with Kubernetes Service Accounts](#c-authenticating-with-kubernetes-service-accounts) > [Use Kubernetes Auth](#option-2-vault-authentication-method-use-kubernetes-auth) |
| [AWS](https://developer.hashicorp.com/vault/docs/auth/aws)                | [D. Authenticating with AWS IAM](#d-authenticating-with-aws-iam)             |

### A. Authenticating via an AppRole

An [AppRole](https://www.vaultproject.io/docs/auth/approle.html) is a method of
authenticating to Vault through use of its internal role policy system. This
authentication method requires that the issuer has possession of the `SecretID`
secret key, the `RoleID` of the role to assume, and the app role path. Firstly,
the secret ID key must be stored within a Kubernetes `Secret` that resides in the
same namespace as the `Issuer`, or otherwise inside the `Cluster Resource
Namespace` in the case of a `ClusterIssuer`.

```yaml
apiVersion: v1
kind: Secret
type: Opaque
metadata:
  name: cert-manager-vault-approle
  namespace: sandbox
data:
  secretId: "MDI..."
```

Once the `Secret` has been created, the `Issuer` is ready to be deployed which
references this `Secret`, as well as the data key of the field that stores the
secret ID.

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: vault-issuer
  namespace: sandbox
spec:
  vault:
    path: pki_int/sign/example-dot-com
    server: https://vault.local
    caBundle: <base64 encoded caBundle PEM file>
    auth:
      appRole:
        path: approle
        roleId: "291b9d21-8ff5-..."
        secretRef:
          name: cert-manager-vault-approle
          key: secretId
```

### B. Authenticating with a Token

This method of authentication uses a token string that has been generated from
one of the many authentication backends that Vault supports. These tokens have
an expiry and so need to be periodically refreshed. You can read more on Vault
tokens [here](https://www.vaultproject.io/docs/concepts/tokens.html).

> **Note**: cert-manager does not refresh these token automatically and so another
> process must be put in place to do this.

Firstly, the token is be stored inside a Kubernetes `Secret` inside the same
namespace as the `Issuer` or otherwise in the `Cluster Resource Namespace` in
the case of using a `ClusterIssuer`.

```yaml
apiVersion: v1
kind: Secret
type: Opaque
metadata:
  name: cert-manager-vault-token
  namespace: sandbox
data:
  token: "MjI..."
```

Once submitted, the Vault issuer is able to be created using token
authentication by referencing this `Secret` along with the key of the field the
token data is stored at.

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: vault-issuer
  namespace: sandbox
spec:
  vault:
    path: pki_int/sign/example-dot-com
    server: https://vault.local
    caBundle: <base64 encoded caBundle PEM file>
    auth:
      tokenSecretRef:
          name: cert-manager-vault-token
          key: token
```

### C. Authenticating with Kubernetes Service Accounts

ℹ️ This documentation works for cert-manager >= v1.12.0.

The [Vault JWT/OIDC Auth](https://developer.hashicorp.com/vault/docs/auth/jwt/oidc-providers/kubernetes) and the [Vault Kubernetes Auth](https://developer.hashicorp.com/vault/docs/auth/kubernetes) allow
cert-manager to authenticate to Vault using a Kubernetes Service Account Token
in order to issue certificates using Vault as a certification authority.

Vault Authentication Method:
- [Option 1. Use JWT/OIDC Auth](#option-1-vault-authentication-method-use-jwtoidc-auth)
- [Option 2. Use Kubernetes Auth](#option-2-vault-authentication-method-use-kubernetes-auth)

#### Option 1. Vault Authentication Method: Use JWT/OIDC Auth

The [JWT/OIDC auth method](https://developer.hashicorp.com/vault/docs/auth/jwt/oidc-providers/kubernetes) should be used instead of the [Kubernetes auth method](#option-2-vault-authentication-method-use-kubernetes-auth) when:
- Your Kubernetes' cluster OIDC discovery endpoint is reachable from the Vault server (this is likely not the case if you are running a self-hosted Kubernetes or OpenShift cluster).
- Your Vault server is not running inside the Kubernetes cluster.

> **Note:** By using the JWT auth instead of the Kubernetes auth, the revocation of tokens will no longer be checked:  
> *"Note: The JWT auth engine does not use Kubernetes' TokenReview API during authentication, and instead uses public key cryptography to verify the contents of JWTs. This means tokens that have been revoked by Kubernetes will still be considered valid by Vault until their expiry time. To mitigate this risk, use short TTLs for service account tokens or use Kubernetes auth which does use the TokenReview API."*  
> That's not a problem because cert-manager uses short-lived tokens that expire after 10 minutes.

The steps below will guide you through the configuration of the JWT auth method (based on [the Vault documentation](https://developer.hashicorp.com/vault/docs/auth/jwt/oidc-providers/kubernetes)) and how to use it with cert-manager.

To configure Vault's JWT auth, you will need to fetch the issuer URL.

```bash
ISSUER="$(kubectl get --raw /.well-known/openid-configuration | jq -r '.issuer')"
```

Check that the URL works and is accessible from the Vault server. For example, the response should look something like this:

```console
$ curl "$ISSUER/.well-known/openid-configuration"
{
  "issuer": "https://container.googleapis.com/v1/projects/project001/locations/europe-west1-b/clusters/cert-manager-cluster",
  "jwks_uri": "https://container.googleapis.com/v1/projects/project001/locations/europe-west1-b/clusters/cert-manager-cluster/jwks",
  ...
}

$ curl "<jwks_uri value>"
{
  "keys": [
    {
      "kty": "RSA",
      "e": "AQAB",
      "use": "sig",
      "kid": "key-id",
      "alg": "RS256",
      "n": "..."
    }
  ]
}
```

The next step is to configure the JWT auth in Vault. You will need to create one JWT auth path per Kubernetes cluster since each cluster has its own JSON Web Key Set and OIDC discovery endpoint.

```bash
vault auth enable -path=jwt-cluster001 jwt
kubectl config view --minify --flatten -ojson \
  | jq -r '.clusters[].cluster."certificate-authority-data"' \
  | base64 -d >/tmp/cacrt
vault write auth/jwt-cluster001/config \
    oidc_discovery_url="${ISSUER}" \
    oidc_discovery_ca_pem=@/tmp/cacrt
```

Then, create a Kubernetes Service Account and a matching Vault role:

```sh
kubectl create serviceaccount -n sandbox vault-issuer
```

Then add an RBAC Role so that cert-manager can get tokens for the
ServiceAccount:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: vault-issuer
  namespace: sandbox
rules:
  - apiGroups: ['']
    resources: ['serviceaccounts/token']
    resourceNames: ['vault-issuer']
    verbs: ['create']
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: vault-issuer
  namespace: sandbox
subjects:
  - kind: ServiceAccount
    name: cert-manager
    namespace: cert-manager
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: vault-issuer
```

Then, create the Vault role:

```bash
vault write auth/jwt-cluster001/role/vault-issuer-role \
   role_type="jwt" \
   bound_audiences="vault://sandbox/vault-issuer" \
   user_claim="sub" \
   bound_subject="system:serviceaccount:sandbox:vault-issuer" \
   policies="default" \
   ttl=1m
```

It is recommended to use a different Vault role each per Issuer or
ClusterIssuer. The `audience` allows you to restrict the Vault role to a single
Issuer or ClusterIssuer. The syntax is the following:

```yaml
"vault://<namespace>/<issuer-name>"   # For an Issuer.
"vault://<cluster-issuer-name>"       # For a ClusterIssuer.
```

Finally, you can create your Issuer:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: vault-issuer
  namespace: sandbox
spec:
  vault:
    path: pki_int/sign/example-dot-com
    server: https://vault.local
    auth:
      kubernetes:
        role: vault-issuer-role
        mountPath: /v1/auth/jwt-cluster001
        serviceAccountRef:
          name: vault-issuer
```

#### Option 2. Vault Authentication Method: Use Kubernetes Auth

The [Kubernetes auth method](https://developer.hashicorp.com/vault/docs/auth/kubernetes) should be used when:
- Your Vault server is running inside the Kubernetes cluster.
- Or, your Kubernetes' cluster OIDC discovery endpoint is not reachable from the Vault server, but Vault can reach the Kubernetes API server.

The steps below will guide you through the configuration of the Kubernetes auth method (based on [the Vault documentation](https://developer.hashicorp.com/vault/docs/auth/kubernetes)) and how to use it with cert-manager.

The Kubernetes auth method requires a `token_reviewer_jwt`, which is a JWT token that is used
by Vault to call the TokenReview API of the Kubernetes API server. This endpoint is then used to verify the
JWT token that is provided by cert-manager. There are three ways to provide this `token_reviewer_jwt` token:
1. When running Vault inside the Kubernetes cluster, you can use the Kubernetes service account token that is mounted
   into the Vault pod.  
   ✅ is enabled when Vault auto-detects that it is running in a Kubernetes cluster
2. When running Vault outside the Kubernetes cluster, you can create a long-lived service account token and provide
   it to Vault.  
   ✅ is enabled when you set the `token_reviewer_jwt` parameter
3. When running Vault outside the Kubernetes cluster, you can re-use the JWT token that is provided by cert-manager
   to authenticate to Vault. In this case, the audiences of that JWT token must also include the Kubernetes API server audience.  
   ✅ is enabled when the `token_reviewer_jwt` parameter is omitted and Vault is not running in a Kubernetes cluster

```bash
vault auth enable -path=kubernetes-cluster001 kubernetes
kubectl config view --minify --flatten -ojson \
  | jq -r '.clusters[].cluster."certificate-authority-data"' \
  | base64 -d >/tmp/cacrt
vault write auth/kubernetes-cluster001/config \
    kubernetes_host=<kubernetes-api-server-url> \
    kubernetes_ca_cert=@/tmp/cacrt
```

> **Note**: If vault is running outside the Kubernetes cluster, you can provide a `token_reviewer_jwt` token which will
> be used by Vault to authenticate to the Kubernetes API server. This token can be a long-lived service account token
> that can [be obtained as explained here](https://kubernetes.io/docs/concepts/configuration/secret/#serviceaccount-token-secrets).
> Make sure the token is linked to a service account that has the necessary permissions to call the TokenReview API.
> The vault command will look like this:
> ```bash
> vault write auth/kubernetes-cluster001/config \
>    token_reviewer_jwt="<TokenReview API SA token>"
>    kubernetes_host=<kubernetes-api-server-url> \
>    kubernetes_ca_cert=@/tmp/cacrt 
> ```

Then, create a Kubernetes Service Account and a matching Vault role:

```sh
kubectl create serviceaccount -n sandbox vault-issuer
```

Then add an RBAC Role so that cert-manager can get tokens for the
ServiceAccount:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: vault-issuer
  namespace: sandbox
rules:
  - apiGroups: ['']
    resources: ['serviceaccounts/token']
    resourceNames: ['vault-issuer']
    verbs: ['create']
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: vault-issuer
  namespace: sandbox
subjects:
  - kind: ServiceAccount
    name: cert-manager
    namespace: cert-manager
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: vault-issuer
```

Then, create the Vault role:

```bash
vault write auth/kubernetes/role/vault-issuer-role \
    bound_service_account_names=vault-issuer \
    bound_service_account_namespaces=sandbox \
    audience="vault://sandbox/vault-issuer" \
    policies=default \
    ttl=1m
```

It is recommended to use a different Vault role each per Issuer or
ClusterIssuer. The `audience` allows you to restrict the Vault role to a single
Issuer or ClusterIssuer. The syntax is the following:

```yaml
"vault://<namespace>/<issuer-name>"   # For an Issuer.
"vault://<cluster-issuer-name>"       # For a ClusterIssuer.
```

Finally, you can create your Issuer:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: vault-issuer
  namespace: sandbox
spec:
  vault:
    path: pki_int/sign/example-dot-com
    server: https://vault.local
    auth:
      kubernetes:
        role: vault-issuer-role
        mountPath: /v1/auth/kubernetes-cluster001
        serviceAccountRef:
          name: vault-issuer
```

> **Note**: If you are re-using the JWT token that is provided by cert-manager to authenticate to Vault, you
> can omit the `token_reviewer_jwt` parameter when configuring the Kubernetes Vault auth method. But you must
> additionally configure cert-manager to include the Kubernetes API server audience in the JWT token. This is
> done by setting the `audiences` field in the `serviceAccountRef` field. This option is only available in
> cert-manager >= v1.15.0.
>
> ```bash
> KUBE_API_AUDIENCE="$(kubectl create token default | jq -R 'gsub("-";"+") | gsub("_";"/") | split(".") | .[1] | @base64d | fromjson | .aud[0]')"
> ```
>
> ```yaml
> ...
>       kubernetes:
>         ...
>         serviceAccountRef:
>           name: vault-issuer
>           audiences: [ $KUBE_API_AUDIENCE ]
> ```
>
> When using `audiences`, the JWT will still include the generated audience
> `vault://namespace/issuer-name` or `vault://cluster-issuer`. The generated
> audience is useful for restricting access to a Vault role to a certain issuer.

### D. Authenticating with AWS IAM

ℹ️ This documentation works for cert-manager >= v1.21.0.

The [Vault AWS auth method](https://developer.hashicorp.com/vault/docs/auth/aws#iam-auth-method)
allows cert-manager to authenticate to Vault with an AWS IAM identity, so that
no long-lived Vault credential has to be stored in the cluster. cert-manager
signs an AWS STS `GetCallerIdentity` request with the credentials of the
identity and sends it to Vault, which asks AWS who signed it and then checks the
answer against a Vault role.

First, enable the AWS auth method in Vault, and create a role that is bound to
the IAM role that cert-manager will use. The IAM role is created in the options
below. The `token_policies` must allow signing with the `path` of your issuer:

```shell
vault auth enable aws

vault write auth/aws/role/cert-manager \
    auth_type=iam \
    bound_iam_principal_arn=arn:aws:iam::123456789012:role/cert-manager-vault \
    token_policies=pki_int
```

> ℹ️ When it writes the role, Vault looks up the unique ID of the IAM role, so the
> Vault server needs AWS credentials that are allowed to call `iam:GetRole`. On a
> Vault server without them, the command fails with `unable to resolve ARN ... to
> internal ID`. You can add `resolve_aws_unique_ids=false` to skip the lookup, but
> then:
>
> - Vault matches the role by its ARN. If the IAM role is deleted and a new role
>   is created with the same name, the new role can log in to this Vault role.
> - `bound_iam_principal_arn` must leave out any IAM path. A role such as
>   `role/team/cert-manager-vault` has to be written as `role/cert-manager-vault`.
>
> Vault does not allow changing the setting from `true` to `false` on a role that
> exists, so choose it when you create the role. See
> [`resolve_aws_unique_ids`](https://developer.hashicorp.com/vault/api-docs/auth/aws#resolve_aws_unique_ids)
> in the Vault documentation.

The role accepts `token_type` and `token_ttl`, like the roles of the other
methods. cert-manager uses the token of each login once, so see
[Limiting the number of Vault tokens](#limiting-the-number-of-vault-tokens) for
how to keep unused tokens from building up.

The `role` field of the issuer is the name of this Vault role. If you enabled
the auth method at another path, for example with
`vault auth enable -path=aws-prod aws`, replace `auth/aws` in the Vault commands
on this page with that path, and set `mountPath: auth/aws-prod` in the issuer.
The form without the `/v1` prefix works on cert-manager 1.21 and on 1.22.

> ⚠️ In cert-manager 1.21, an issuer that does not set `mountPath`, or that sets
> it with the `/v1` prefix, such as `/v1/auth/aws-prod`, sends the login to the
> wrong path (`/v1/v1/auth/aws-prod/login`) and fails. Write the mount path
> without the prefix, for example `mountPath: auth/aws`. The fix,
> [`cert-manager/cert-manager#9609`](https://github.com/cert-manager/cert-manager/pull/9609),
> is in v1.22.0. From that release, the default and the `/v1/...` form work too.

You can also make Vault check that the request was meant for it, by setting a
header value in Vault, and the same value in the issuer as `vaultHeaderValue`.
cert-manager sends it in the `X-Vault-AWS-IAM-Server-ID` header of the signed
request, which stops a signed request from being replayed against another Vault
server:

```shell
vault write auth/aws/config/client iam_server_id_header_value=vault.example.com
```

cert-manager signs the request for the regional STS endpoint of its region, for
example `https://sts.eu-west-1.amazonaws.com/`. Vault sends the signed request
to the global endpoint `https://sts.amazonaws.com`, unless it is configured
otherwise. AWS rejects a request that was signed for any region other than
`us-east-1` at that endpoint, and the login fails with
`SignatureDoesNotMatch: Credential should be scoped to a valid region`. Tell
Vault to use the region of the request:

```shell
vault write auth/aws/config/client use_sts_region_from_client=true
```

Or set the endpoint of one region yourself:

```shell
vault write auth/aws/config/client \
    sts_endpoint=https://sts.eu-west-1.amazonaws.com \
    sts_region=eu-west-1
```

The region that cert-manager signs for is the `region` of the issuer, or the
`AWS_REGION` of the controller in the case of ambient credentials. EKS Pod
Identity and IRSA add `AWS_REGION` to the controller Pod, so this applies to
you when the cluster is not in `us-east-1`.

Where cert-manager gets the AWS credentials from depends on the option:

- [Option 1. Use a ServiceAccount (IRSA)](#option-1-aws-credentials-use-a-serviceaccount-irsa)
- [Option 2. Use ambient credentials](#option-2-aws-credentials-use-ambient-credentials)

#### Option 1. AWS Credentials: Use a ServiceAccount (IRSA)

With `serviceAccountRef`, cert-manager requests a token for a Kubernetes
ServiceAccount and exchanges it for temporary AWS credentials, using
[IAM Roles for Service Accounts (IRSA)](https://docs.aws.amazon.com/eks/latest/userguide/iam-roles-for-service-accounts.html).
The ServiceAccount is in the same namespace as the `Issuer`, or in the
`Cluster Resource Namespace` in the case of a `ClusterIssuer`. It works for an
`Issuer` and for a `ClusterIssuer`, and does not need the ambient credentials
flags of [Option 2](#option-2-aws-credentials-use-ambient-credentials).

The IAM role (`cert-manager-vault` in this example) needs a trust policy that
lets the OIDC provider of your cluster assume it for the ServiceAccount. It
does not need any permissions of its own, because Vault only asks AWS who the
caller is:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Federated": "arn:aws:iam::123456789012:oidc-provider/oidc.eks.eu-west-1.amazonaws.com/id/EXAMPLED539D4633E53DE1B71EXAMPLE"
      },
      "Action": "sts:AssumeRoleWithWebIdentity",
      "Condition": {
        "StringEquals": {
          "oidc.eks.eu-west-1.amazonaws.com/id/EXAMPLED539D4633E53DE1B71EXAMPLE:aud": "sts.amazonaws.com",
          "oidc.eks.eu-west-1.amazonaws.com/id/EXAMPLED539D4633E53DE1B71EXAMPLE:sub": "system:serviceaccount:application-1:vault-issuer"
        }
      }
    }
  ]
}
```

cert-manager needs permission to create a token for the ServiceAccount, in the
same way as for the Kubernetes auth method above:

```shell
kubectl create serviceaccount -n application-1 vault-issuer
```
```yaml
# rbac.yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: vault-issuer
  namespace: application-1
rules:
  - apiGroups: ['']
    resources: ['serviceaccounts/token']
    resourceNames: ['vault-issuer']
    verbs: ['create']
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: vault-issuer
  namespace: application-1
subjects:
  - kind: ServiceAccount
    name: cert-manager
    namespace: cert-manager
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: vault-issuer
```

Then create the issuer. `iamRoleArn` is required when `serviceAccountRef` is set:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: vault-issuer
  namespace: application-1
spec:
  vault:
    path: pki_int/sign/application-1
    server: https://vault.example.com:8200
    auth:
      aws:
        role: cert-manager
        mountPath: auth/aws
        region: eu-west-1
        iamRoleArn: arn:aws:iam::123456789012:role/cert-manager-vault
        serviceAccountRef:
          name: vault-issuer
```

The token that cert-manager requests has the audience `sts.amazonaws.com`, which
AWS requires, and it expires after 10 minutes. Extra audiences can be added to
`serviceAccountRef.audiences`.

#### Option 2. AWS Credentials: Use ambient credentials

Without `serviceAccountRef`, cert-manager uses the AWS credentials that are
available to the cert-manager controller Pod itself, such as
[EKS Pod Identity](https://docs.aws.amazon.com/eks/latest/userguide/pod-identities.html),
IRSA on the cert-manager ServiceAccount, or an EC2 instance profile. These are
the ambient credentials that are described for
[Route53](./acme/dns01/route53.md#ambient-credentials), and the IAM role of the
controller is the role that the Vault role has to be bound to.

> ⚠️ By default, cert-manager only uses ambient credentials for `ClusterIssuer`
> resources, not for `Issuer` resources. Since cert-manager v1.21.2, an `Issuer`
> that does not set `serviceAccountRef` is refused with the error
> `cannot authenticate to Vault using ambient AWS credentials`, so that a user
> who can create an `Issuer` cannot sign in to Vault with the identity of
> cert-manager. It is possible, but not recommended, to allow it by setting the
> `--issuer-ambient-credentials` flag of the controller to true.
>
> cert-manager v1.21.0 and v1.21.1 do not make this check. In those releases an
> `Issuer` without `serviceAccountRef` uses the ambient credentials of the
> controller. Upgrade to v1.21.2 or later before you give the controller ambient
> AWS credentials.

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: vault-issuer
spec:
  vault:
    path: pki_int/sign/example-dot-com
    server: https://vault.example.com:8200
    auth:
      aws:
        role: cert-manager
        mountPath: auth/aws
```

The `region` is optional. If the controller has the `AWS_REGION` or
`AWS_DEFAULT_REGION` environment variable, the region of the issuer is ignored,
and if there is no region at all, cert-manager signs for `us-east-1`. See the
note about the STS endpoint of Vault above.

### Limiting the number of Vault tokens

cert-manager logs in to Vault every time it checks an issuer and every time it
signs a certificate. It uses the Vault token from that login once and does not
revoke it.

By default the login returns a
[service token](https://developer.hashicorp.com/vault/docs/concepts/tokens#service-tokens),
which Vault stores until its TTL expires. If the role in the Vault auth method
does not set a TTL, Vault uses its
[default lease TTL](https://developer.hashicorp.com/vault/docs/configuration#default_lease_ttl),
which is 32 days unless your Vault administrator has changed it. These unused
tokens can build up in Vault, especially if you sign many certificates.

This applies when cert-manager logs in with an AppRole or with a Kubernetes
ServiceAccount. It does not apply to
[token authentication](#b-authenticating-with-a-token), where you supply the
token.

You can avoid the build-up by changing the role in the Vault auth method. Use
either of these options:

1. **Use batch tokens.** Set `token_type=batch` on the role. Vault does not
   store
   [batch tokens](https://developer.hashicorp.com/vault/docs/concepts/tokens#batch-tokens),
   so they cannot build up, and they are cheaper for Vault to create. Vault
   recommends batch tokens for machine authentication.
2. **Use a short TTL.** Set `token_ttl` on the role. cert-manager uses the
   token immediately, so a short TTL such as one minute is normally enough.
   Choose a TTL that is longer than the slowest Vault request you expect.

You can set `token_type` and `token_ttl` on AppRole, Kubernetes and JWT roles.
The Kubernetes and JWT role examples on this page use `ttl`, which is a
deprecated name for `token_ttl`.

For example, for an AppRole:

```bash
vault write auth/approle/role/vault-issuer-role \
    token_policies=vault-issuer \
    token_type=batch \
    token_ttl=1m
```

The two options work together: a batch token is not stored, and the short TTL
limits how long a leaked token can be used.

> ⚠️ Check the `generate_lease` setting of your Vault PKI role before you
> shorten the token TTL. If `generate_lease` is `true`, Vault attaches a lease
> to each certificate, and Vault
> [revokes the leases of a token](https://developer.hashicorp.com/vault/docs/concepts/tokens#token-time-to-live-periodic-tokens-and-explicit-max-ttls)
> when the token expires. That revokes the certificate. `generate_lease` is
> `false` by default.

### Authenticating with TLS Client Certificate
**FEATURE STATE**: This feature is available since cert-manager 1.12.

Another way to authenticate against Vault is by presenting a client certificate
while performing the TLS handshake.
For information on how to configure this feature in Vault, see
[their documentation](https://developer.hashicorp.com/vault/docs/auth/cert).

Note that the client certificate configured here will only be presented when
doing the authentication/login call to get a Vault token. Other, following
requests will not present it. They will be authenticated using said Vault token.

Configuring a client certificate works by creating a Kubernetes `Secret` of type
[`kubernetes.io/tls`](https://kubernetes.io/docs/concepts/configuration/secret/#tls-secrets)
(hence containing `tls.crt` and `tls.key`) and referencing it by setting
`secretName`.

You can also set `name` to match only a specific "certificate role", and `mountPath`
to override the default mount path of the authentication method, which is `/v1/auth/cert`.

Example:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: vault-issuer
  namespace: sandbox
spec:
  vault:
    path: pki_int/sign/example-dot-com
    server: https://vault.local
    caBundle: <base64 encoded caBundle PEM file>
    auth:
      clientCertificate:
        secretName: kubernetes-io-tls-secret
```

## Verifying the issuer Deployment

Once the Vault issuer has been deployed, it will be marked as ready if the
configuration is valid. Replace `issuers` below with `clusterissuers` if that is what has
been deployed.

The Vault issuer tests your Vault instance by querying the `v1/sys/health`
endpoint, to ensure your Vault instance is unsealed and initialized before
requesting certificates. The result of that query will populate the `STATUS`
column.

```bash
$ kubectl get issuers vault-issuer -n sandbox -o wide
NAME          READY   STATUS          AGE
vault-issuer  True    Vault verified  2m
```

Certificates are now ready to be requested by using the Vault issuer named
`vault-issuer` within the `sandbox` namespace.

## Using the external Vault issuer

> ℹ️ This feature is available in cert-manager `>= v1.22.0`.

> ⚠️ This feature is experimental. vault-issuer is under active development and is not yet ready for production use.
> Try it in a test cluster and please [report any problems](https://github.com/cert-manager/vault-issuer/issues).

The Vault issuer is moving out of cert-manager and into its own project,
[vault-issuer](https://github.com/cert-manager/vault-issuer).
The [cert-manager roadmap](https://github.com/cert-manager/community/blob/main/ROADMAP.md#issuer-migration)
explains why, and when each step is planned.

vault-issuer is a separate controller.
It uses the same `Issuer` and `ClusterIssuer` resources,
and the same `vault` configuration that is described on this page.
You do not need to change your resources to use it.

By default, the Vault issuer that is built in to cert-manager signs your certificates.
The cert-manager Helm chart has an option, `externalIssuers.vault`,
which installs vault-issuer to do that work.

### Enabling vault-issuer

Set `externalIssuers.vault` to `true` in the cert-manager Helm chart:

```bash
helm upgrade cert-manager oci://quay.io/jetstack/charts/cert-manager \
  --version <your-cert-manager-version> \
  --namespace cert-manager \
  --reset-then-reuse-values \
  --set externalIssuers.vault=true
```

This does two things:

- It installs vault-issuer in the same namespace as cert-manager, as part of the cert-manager Helm release.
- It turns off the built-in Vault signing controllers,
  by adding `--controllers=-certificaterequests-issuer-vault,-certificatesigningrequests-issuer-vault`
  to the cert-manager controller.
  If you already set `--controllers` in `extraArgs`, both flags apply.

vault-issuer runs from its own image, `quay.io/jetstack/vault-issuer`.
If your cluster pulls images from a private registry, mirror that image too.

### If cert-manager is not in the `cert-manager` namespace

A Vault `ClusterIssuer` refers to Secrets in the [Cluster Resource Namespace](./README.md#cluster-resource-namespace).
vault-issuer must look for them in the same namespace as cert-manager does,
and it looks in `cert-manager` unless you tell it otherwise.

If you installed cert-manager in another namespace, or you set `clusterResourceNamespace`,
you must also set `vault-issuer.app.issuer.clusterResourceNamespace` to the same namespace:

```bash
helm upgrade cert-manager oci://quay.io/jetstack/charts/cert-manager \
  --version <your-cert-manager-version> \
  --namespace my-certs \
  --reset-then-reuse-values \
  --set externalIssuers.vault=true \
  --set vault-issuer.app.issuer.clusterResourceNamespace=my-certs
```

If the two namespaces differ, Helm stops with an error which names the value to set:

```text
Error: ... vault-issuer.app.issuer.clusterResourceNamespace is "cert-manager" but cert-manager's clusterResourceNamespace is "my-certs"; they must match for Vault ClusterIssuers to find their Secrets.
```

### Configuring vault-issuer

Put values for vault-issuer under the `vault-issuer` key of the cert-manager Helm values.
For example:

```yaml
externalIssuers:
  vault: true

vault-issuer:
  app:
    logLevel: 2
```

The [vault-issuer Helm chart](https://github.com/cert-manager/vault-issuer/blob/main/deploy/charts/vault-issuer/README.md)
lists all the values.

vault-issuer does not use the image registry, image pull secrets or labels
that you configured for cert-manager. Configure them again under `vault-issuer`.

### Checking that vault-issuer signs your certificates

Request a new certificate from a Vault issuer and look at its `CertificateRequest`:

```bash
$ kubectl get certificaterequest -n sandbox -o wide
NAME          APPROVED  DENIED  READY  ISSUER        REQUESTER                                        STATUS                                    AGE
example-1     True              True   vault-issuer  system:serviceaccount:cert-manager:cert-manager  Succeeded signing the CertificateRequest  5s
```

The status `Succeeded signing the CertificateRequest` comes from vault-issuer.
The built-in Vault issuer reports `Certificate fetched from issuer successfully`.

Certificates from your other issuers are not affected.

### Known limitations

- Both cert-manager and vault-issuer check each Vault `Issuer` and `ClusterIssuer`,
  and both set its `Ready` condition.
  See [cert-manager issue 9688](https://github.com/cert-manager/cert-manager/issues/9688).

### Going back to the built-in Vault issuer

Set `externalIssuers.vault` to `false`:

```bash
helm upgrade cert-manager oci://quay.io/jetstack/charts/cert-manager \
  --version <your-cert-manager-version> \
  --namespace cert-manager \
  --reset-then-reuse-values \
  --set externalIssuers.vault=false
```

Helm removes vault-issuer and the built-in Vault signing controllers start again.
Certificates that vault-issuer signed remain valid.
The built-in Vault issuer signs them again when they are next renewed.
