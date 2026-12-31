---
title: Helm
description: 'cert-manager installation: Using Helm'
---

## Installing with Helm

cert-manager provides Helm charts as a first-class method of installation on both Kubernetes and OpenShift.

Be sure never to embed cert-manager as a sub-chart of other Helm charts; cert-manager manages
non-namespaced resources in your cluster and care must be taken to ensure that it is installed exactly once.

### Prerequisites

- [Install Helm version 3 or later](https://helm.sh/docs/intro/install/).
- Install a [supported version of Kubernetes or OpenShift](../releases/README.md).
- Read [Compatibility with Kubernetes Platform Providers](./compatibility.md) if you are using Kubernetes on a cloud platform.

### Installing cert-manager with Helm

cert-manager is available as an OCI Helm chart and from a Helm repository. We recommend using the OCI Helm chart for any recent version of cert-manager.

**The OCI Helm charts are the source of truth and are published immediately upon release.** The legacy HTTP Helm repository at `https://charts.jetstack.io` is updated a few hours after the OCI charts are published.

Very old versions of cert-manager (earlier than v1.12) are only officially available from the legacy Helm repository. The rest of this document assumes the use of the OCI registry.

#### Installing from the OCI Registry

For simplicity, the cert-manager Helm charts are published to the same OCI registry as the cert-manager container images, at `quay.io/jetstack`.

The latest cert-manager chart is available at the following location:

```bash
oci://quay.io/jetstack/charts/cert-manager:[[VAR::cert_manager_latest_version]]
```

You can install cert-manager using the [Helm install command](https://helm.sh/docs/helm/helm_install/) directly, with no other setup required:

```bash
helm install \
  cert-manager oci://quay.io/jetstack/charts/cert-manager \
  --version [[VAR::cert_manager_latest_version]] \
  --namespace cert-manager \
  --create-namespace \
  --set crds.enabled=true
```

It's a good idea to verify the signature on the chart too, which requires the GPG keyring to be downloaded from this website first.

```bash
curl -LO https://cert-manager.io/public-keys/cert-manager-keyring-2021-09-20-1020CF3C033D4F35BAE1C19E1226061C665DF13E.gpg

helm install \
  cert-manager oci://quay.io/jetstack/charts/cert-manager \
  --version [[VAR::cert_manager_latest_version]] \
  --namespace cert-manager \
  --create-namespace \
  --verify \
  --keyring ./cert-manager-keyring-2021-09-20-1020CF3C033D4F35BAE1C19E1226061C665DF13E.gpg \
  --set crds.enabled=true
```

#### Installing from the Legacy Helm Repository

The Helm charts for cert-manager have historically been published to the Jetstack repository at `https://charts.jetstack.io`.

This repository is still available and there are no current plans for it to change but it is recommended to use OCI Helm charts for the latest versions of cert-manager. **Note that the legacy HTTP Helm repository is updated a few hours after the OCI Helm charts are published**, so you may experience a delay before new releases are available via this method.

To use the legacy repository instead of the OCI registry, you need to add the Jetstack Helm repository to your local Helm client
and use a slightly different [Helm install command](https://helm.sh/docs/helm/helm_install/). Examples of both are provided below.

```bash
helm repo add jetstack https://charts.jetstack.io --force-update

helm install \
  cert-manager jetstack/cert-manager \
  --namespace cert-manager \
  --create-namespace \
  --version [[VAR::cert_manager_latest_version]] \
  --set crds.enabled=true
```

#### (Optional) Verify installation

Once you have deployed cert-manager, you can [verify](./kubectl.md#verify) the installation.

### Installation options

A full list of available Helm values is on [cert-manager's ArtifactHub page](https://artifacthub.io/packages/helm/cert-manager/cert-manager).

The example below shows how to tune the cert-manager installation by overwriting the default Helm values:

```bash
helm install \
  cert-manager oci://quay.io/jetstack/charts/cert-manager:[[VAR::cert_manager_latest_version]] \
  --namespace cert-manager \
  --create-namespace \
  --set crds.enabled=true \
  --set prometheus.enabled=false \  # Example: disabling prometheus using a Helm parameter
  --set webhook.timeoutSeconds=4   # Example: changing the webhook timeout using a Helm parameter
```

### Installing into a different namespace

By default the documentation installs cert-manager into the `cert-manager` namespace. To install into a different namespace, change the `--namespace` value:

```bash
helm install \
  cert-manager oci://quay.io/jetstack/charts/cert-manager:[[VAR::cert_manager_latest_version]] \
  --namespace my-cert-manager \
  --create-namespace \
  --set crds.enabled=true
```

> ℹ️ cert-manager remains **cluster-scoped** regardless of its install namespace: it manages `Certificate`, `Issuer` and related resources across all namespaces and still requires its cluster-wide RBAC and CRDs. The install namespace is where the controller, webhook and cainjector Deployments run. It is also the default [cluster resource namespace](../configuration/README.md#cluster-resource-namespace), where cert-manager looks for the Secrets that a `ClusterIssuer` refers to.

By default the controller and cainjector acquire their leader-election Lease in the `kube-system` namespace (`global.leaderElection.namespace`). If the cert-manager ServiceAccount must not access `kube-system` — for example on a restricted or multi-tenant cluster — move the Lease into the install namespace:

```bash
helm install \
  cert-manager oci://quay.io/jetstack/charts/cert-manager:[[VAR::cert_manager_latest_version]] \
  --namespace my-cert-manager \
  --create-namespace \
  --set crds.enabled=true \
  --set global.leaderElection.namespace=my-cert-manager
```

### Installing cert-manager as subchart

If you have configured cert-manager as a subchart all the components of cert-manager will be installed into the namespace of the helm release you are installing.

There may be a situation where you want to specify the namespace to install cert-manager different to the umbrella chart's namespace.

This is a [known issue](https://github.com/helm/helm/issues/5358) with helm and subcharts, that you can't specify the namespace for the subchart and is being solved by most public charts by allowing users to set the namespace via the values file, but needs to be a capability added to the chart by the maintainers.

This capability is now available in the cert-manager chart and can be set either in the values file or via the `--set` switch.

#### Example usage

Below is an example `Chart.yaml` with cert-manager as a subchart

```yaml
apiVersion: v2
name: example_chart
description: A Helm chart with cert-manager as subchart
type: application
version: 0.1.0
appVersion: "0.1.0"
dependencies:
  - name: cert-manager
    version: [[VAR::cert_manager_latest_version]]
    repository: oci://quay.io/jetstack/charts
    alias: cert-manager
    condition: cert-manager.enabled
```

You can then override the namespace in 2 ways:

1. In `values.yaml` file
```yaml
cert-manager: #defined by either the name or alias of your dependency in Chart.yaml
  namespace: security
```

2. In the helm command using `--set`
```bash
helm install example example_chart \
  --namespace example \
  --create-namespace \
  --set cert-manager.namespace=security
```

The above example will install cert-manager into the security namespace.

#### Keeping the standard resource and container names

Set `fullnameOverride` and `nameOverride` when your dependency uses an alias other than `cert-manager`.
Helm uses the alias as the chart name of the subchart, and the cert-manager chart builds its names from the chart name.
Without the overrides, your resources get different names than a plain `helm install cert-manager`.

For example, with `alias: upstream` and the release name `cert-manager`, the controller Deployment is named `cert-manager-upstream` and its container `upstream-controller`.
Different names break anything that refers to them, such as `kubectl logs -c`, `VerticalPodAutoscaler` container policies, policy exceptions and kustomize patches.
They also matter when you move an existing cert-manager release into an umbrella chart: Kubernetes merges containers by name, so applying the renamed container next to the existing one leaves the Pod running two controllers.

- `fullnameOverride` sets the names of the Deployments, Services, ServiceAccounts and other resources.
- `nameOverride` sets the `app.kubernetes.io/name` label and the prefix of the container names.
  It must be a valid DNS label: lower-case letters, digits and `-`, starting and ending with a letter or digit.

Container names follow `nameOverride` only in releases that include [cert-manager#9705](https://github.com/cert-manager/cert-manager/pull/9705).
In earlier releases, container names always use the chart name or alias.

Below is an example `Chart.yaml` that uses the alias `upstream`:

```yaml
apiVersion: v2
name: example_chart
description: A Helm chart with cert-manager as subchart
type: application
version: 0.1.0
appVersion: "0.1.0"
dependencies:
  - name: cert-manager
    version: [[VAR::cert_manager_latest_version]]
    repository: oci://quay.io/jetstack/charts
    alias: upstream
```

Set both overrides under the alias in `values.yaml`:

```yaml
upstream: # the alias of your dependency in Chart.yaml
  fullnameOverride: cert-manager
  nameOverride: cert-manager
```

When you install the umbrella chart with the release name `cert-manager`, the resources and containers have the same names as a plain `helm install cert-manager`: for example, the Deployment `cert-manager` with the container `cert-manager-controller`, and the Deployment `cert-manager-webhook` with the container `cert-manager-webhook`.

## Output YAML

Instead of directly installing cert-manager using Helm, a static YAML manifest can be created using the [Helm template command](https://helm.sh/docs/helm/helm_template/).
This static manifest can be tuned by providing the flags to overwrite the default Helm values:

```bash
helm template \
  cert-manager oci://quay.io/jetstack/charts/cert-manager:[[VAR::cert_manager_latest_version]] \
  --namespace cert-manager \
  --set crds.enabled=true \
  # --set prometheus.enabled=false \   # Example: disabling prometheus using a Helm parameter
  > cert-manager.custom.yaml
```

> ℹ️ The `helm template` command will not output a Namespace resource and ignores the `--create-namespace` flag. You must ensure the namespace you are deploying the generated YAML to exists.

## Uninstalling

> **Warning**: To uninstall cert-manager you should always use the same process for
> installing but in reverse. Deviating from the following process whether
> cert-manager has been installed from static manifests or Helm can cause issues
> and potentially broken states. Please ensure you follow the below steps when
> uninstalling to prevent this happening.

Before continuing, ensure that all cert-manager resources that have been created
by users have been deleted. You can check for any existing resources with the
following command:

```bash
kubectl get Issuers,ClusterIssuers,Certificates,CertificateRequests,Orders,Challenges --all-namespaces
```

Once all these resources have been deleted you are ready to uninstall
cert-manager using the procedure determined by how you installed.

### Uninstalling with Helm

Uninstalling cert-manager from a `helm` installation is a case of running the
installation process, *in reverse*, using the delete command on both `kubectl`
and `helm`.

```terminal
$ helm uninstall cert-manager -n cert-manager

These resources were kept due to the resource policy:
[CustomResourceDefinition] certificaterequests.cert-manager.io
[CustomResourceDefinition] certificates.cert-manager.io
[CustomResourceDefinition] challenges.acme.cert-manager.io
[CustomResourceDefinition] clusterissuers.cert-manager.io
[CustomResourceDefinition] issuers.cert-manager.io
[CustomResourceDefinition] orders.acme.cert-manager.io

release "cert-manager" uninstalled
```

As shown in the output, the `CustomResourceDefinition` for `Issuers`,`ClusterIssuers`,`Certificates`,`CertificateRequests`,`Orders` and `Challenges` are not removed by the Helm uninstall command.
This is to prevent data loss, as removing the `CustomResourceDefinition` would also remove all instances of those resources.

> ☢️ This will remove all `Issuers`,`ClusterIssuers`,`Certificates`,`CertificateRequests`,`Orders` and `Challenges` resources from the cluster:
>
> ```terminal
> kubectl delete crd \
>   issuers.cert-manager.io \
>   clusterissuers.cert-manager.io \
>   certificates.cert-manager.io \
>   certificaterequests.cert-manager.io \
>   orders.acme.cert-manager.io \
>   challenges.acme.cert-manager.io
> ```

> ⚠️ cert-manager versions prior to `v1.15.0` do not keep the `CustomResourceDefinition` on uninstall
> and will remove all `Issuers`,`ClusterIssuers`,`Certificates`,`CertificateRequests`,`Orders` and `Challenges`
> resources from the cluster. Make sure to back up your cert-manager resources
> before uninstalling cert-manager if you are using a version prior to `v1.15.0`. Or upgrade to `v1.15.0`
> before uninstalling.

### Namespace Stuck in Terminating State

If the namespace has been marked for deletion without deleting the cert-manager
installation first, the namespace may become stuck in a terminating state. This
is typically due to the fact that the [`APIService`](https://kubernetes.io/docs/tasks/access-kubernetes-api/setup-extension-api-server) resource still exists
however the webhook is no longer running so is no longer reachable. To resolve
this, ensure you have run the above commands correctly, and if you're still
experiencing issues then run:

```bash
kubectl delete apiservice v1beta1.webhook.cert-manager.io
```

## Using the Flux Helm Controller

The cert-manager Helm chart can be installed and upgraded by the Flux Helm Controller.

> 📖 Read more at [Continuous Deployment: Using the Flux Helm Controller](./continuous-deployment-and-gitops.md).
