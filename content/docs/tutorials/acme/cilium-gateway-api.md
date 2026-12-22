---
title: Securing Cilium Gateway API
description: 'cert-manager tutorials: Using Cilium Gateway API to solve an ACME HTTP-01 challenge'
---

In this tutorial you will expose a web server with the [Kubernetes Gateway API](https://gateway-api.sigs.k8s.io/) and [Cilium](https://cilium.io/),
and use cert-manager to secure it with a certificate from [Let's Encrypt](https://letsencrypt.org/).

cert-manager proves that you control the domain name with an [HTTP-01 challenge](../../configuration/acme/http01/README.md),
which it answers through the same Gateway that serves your website.

This tutorial was tested with cert-manager `v1.22.0`, Cilium `1.20.6` and Gateway API `v1.6.3`.

## Prerequisites

- A new Kubernetes cluster **without a CNI plugin**, because you will install Cilium as the CNI plugin.
  If your cluster already runs Cilium, see the note in [Step 2](#step-2---install-cilium).
- Support for Services of type `LoadBalancer`, with an IP address that is reachable from the internet on ports 80 and 443.
- A domain name, and permission to change its DNS records.
- [`kubectl`](https://kubernetes.io/docs/tasks/tools/) and [Helm](https://helm.sh/docs/intro/install/).

> ⚠️ Do not install Cilium on a cluster that already uses another CNI plugin. It can break the network of the running Pods.

The examples use the domain name `www.example.com`. Replace it with your own domain name everywhere.

## Step 1 - Install the Gateway API CRDs

Install the Gateway API Custom Resource Definitions (CRDs) before Cilium and cert-manager,
because both check for them when they start:

```bash
kubectl apply --server-side -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.6.3/standard-install.yaml
```

If you use a different version of Cilium, check which Gateway API version it supports in the
[Cilium Gateway API documentation](https://docs.cilium.io/en/stable/network/servicemesh/gateway-api/gateway-api/).

## Step 2 - Install Cilium

Install Cilium with its Gateway API support turned on. This requires the Cilium replacement for `kube-proxy`:

```bash
helm install \
  cilium oci://quay.io/cilium/charts/cilium \
  --version 1.20.6 \
  --namespace kube-system \
  --set kubeProxyReplacement=true \
  --set gatewayAPI.enabled=true
```

> ℹ️ Some platforms need extra settings, as do clusters without `kube-proxy`.
> See the [Cilium Helm installation guide](https://docs.cilium.io/en/stable/installation/k8s-install-helm/).
>
> If your cluster already runs Cilium, follow the
> [Cilium Gateway API documentation](https://docs.cilium.io/en/stable/network/servicemesh/gateway-api/gateway-api/)
> to turn on Gateway API support instead.

Wait for Cilium to start, then check that it has accepted the `cilium` GatewayClass:

```bash
kubectl -n kube-system rollout status daemonset/cilium
kubectl get gatewayclass
```

```text
NAME     CONTROLLER                     ACCEPTED   AGE
cilium   io.cilium/gateway-controller   True       49s
```

## Step 3 - Install cert-manager

Install cert-manager with its Gateway API support turned on:

```bash
helm install \
  cert-manager oci://quay.io/jetstack/charts/cert-manager \
  --version [[VAR::cert_manager_latest_version]] \
  --namespace cert-manager \
  --create-namespace \
  --set crds.enabled=true \
  --set config.gatewayAPI.enabled=true
```

For other options, see the [Helm installation guide](../../installation/helm.md).

## Step 4 - Deploy an example web server

Deploy a small web server and a Service for it:

```bash
kubectl apply -f https://raw.githubusercontent.com/cert-manager/website/master/content/docs/tutorials/acme/example/deployment.yaml
kubectl apply -f https://raw.githubusercontent.com/cert-manager/website/master/content/docs/tutorials/acme/example/service.yaml
```

## Step 5 - Create a Let's Encrypt Issuer

Start with the Let's Encrypt staging server. The production server has strict
[rate limits](https://letsencrypt.org/docs/rate-limits/), which are easy to reach while you experiment.

Save this as `issuer-staging.yaml`:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: letsencrypt-staging
spec:
  acme:
    server: https://acme-staging-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: letsencrypt-staging
    solvers:
      - http01:
          gatewayHTTPRoute: {}
```

`gatewayHTTPRoute` tells cert-manager to answer the challenge with a temporary HTTPRoute.
You do not need to set `parentRefs` here, because cert-manager uses the Gateway that you annotate in the next step.

Create the Issuer and check that it is ready:

```bash
kubectl apply -f issuer-staging.yaml
kubectl get issuer letsencrypt-staging
```

## Step 6 - Create a Gateway and an HTTPRoute

Save this as `gateway.yaml`:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: example
  annotations:
    cert-manager.io/issuer: letsencrypt-staging
spec:
  gatewayClassName: cilium
  listeners:
    - name: http
      protocol: HTTP
      port: 80
    - name: https
      hostname: www.example.com
      protocol: HTTPS
      port: 443
      tls:
        mode: Terminate
        certificateRefs:
          - name: www-example-com-tls
```

- The `cert-manager.io/issuer` annotation tells cert-manager to create a Certificate for the `https` listener,
  and to store it in the Secret named in `certificateRefs`.
- The `http` listener on port 80 is required, because Let's Encrypt starts every HTTP-01 challenge on that port.

Save this as `httproute.yaml`. It sends the traffic from both listeners to the example web server:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: kuard
spec:
  parentRefs:
    - name: example
  hostnames:
    - www.example.com
  rules:
    - backendRefs:
        - name: kuard
          port: 80
```

Create both resources:

```bash
kubectl apply -f gateway.yaml -f httproute.yaml
```

The `https` listener is not ready until cert-manager has created the Secret. The `http` listener works in the meantime.

## Step 7 - Create a DNS record

Get the IP address of the Gateway:

```bash
kubectl get gateway example
```

```text
NAME      CLASS    ADDRESS       PROGRAMMED   AGE
example   cilium   203.0.113.2   True         26s
```

If `ADDRESS` is empty, your cluster has not assigned an IP address to the `cilium-gateway-example` Service.

Create a DNS record that points your domain name to this address. Then check that the web server responds over HTTP:

```bash
curl http://www.example.com
```

## Step 8 - Check the certificate

cert-manager keeps checking your domain name until the challenge response is reachable,
and only then asks Let's Encrypt to validate it. Wait for the Certificate to become ready:

```bash
kubectl get certificate
```

```text
NAME                  READY   SECRET                AGE
www-example-com-tls   True    www-example-com-tls   50s
```

Now connect over HTTPS. Use `--insecure`, because clients do not trust certificates from the staging server:

```bash
curl --insecure https://www.example.com
```

If the Certificate does not become ready, follow the
[ACME troubleshooting guide](../../troubleshooting/acme.md).

## Step 9 - Switch to the production server

Save this as `issuer-prod.yaml`:

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: letsencrypt-prod
    solvers:
      - http01:
          gatewayHTTPRoute: {}
```

Create the Issuer. Then change the `cert-manager.io/issuer` annotation in `gateway.yaml` to `letsencrypt-prod` and apply it again:

```bash
kubectl apply -f issuer-prod.yaml
kubectl apply -f gateway.yaml
```

cert-manager requests a new certificate and replaces the contents of the Secret.
Wait for the Certificate to become ready again, then connect without `--insecure`:

```bash
kubectl get certificate
curl https://www.example.com
```

cert-manager will renew the certificate automatically before it expires.

## Next steps

- [Annotated Gateway resource](../../usage/gateway.md): all the supported annotations, and how to use ListenerSets.
- [HTTP-01 challenges](../../configuration/acme/http01/README.md): more options for the solver.
