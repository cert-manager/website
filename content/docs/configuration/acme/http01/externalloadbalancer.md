---
title: External Load Balancer
description: 'cert-manager configuration: ACME HTTP-01 challenges using External Load Balancers'
---

When you are using an external load balancer provided by any host, you can face several configuration issues to get it work with cert-manager.

This documentation is intended to help configure the HTTP-01 challenge type for instances behind external load balancer.

## NAT Loopback / Hairpin

The first configuration point is NAT loopback. You can face check issues due to Load Balancer preventing instances behind it to access its external interface.

Some Network Load Balancer have this kind of limitation for several reasons. It can be configured through `iptables` rerouting configuration known as `NAT loopback`.

To check if you are facing this problem :

1. Check that the endpoint of the challenge is accessible to the public : `curl <endpoint>`
2. Check that the challenge endpoint is NOT accessible from inside behind the Load Balancer: use SSH to open a session on a node places behind the LB; then launch the same command than before : `curl <endpoint>`

The `HTTP-01` challenge's endpoint can be found in the logs when the `pre-check` fails. If it does not appear in the logs, you can check the challenge URL by `kubectl`command.

`<endpoint>` is the URL used to test the HTTP-01 from the certificate `Issuer`. For Let's Encrypt for example, the URL is formed like `<domain>/.well-known/acme-challenge/<hash>`


## Load Balancer HTTP endpoints

If you are using a Load Balancer (outside a managed Kubernetes service), you should be able to configure the Load Balancer protocol as HTTP, HTTPS, TCP, UDP. Several Load Balancer now offer free TLS certificates with Let's Encrypt.

When using HTTP(s) protocols for your Load Balancer, it can intercept the challenge URL to replace the response's verification hash with their hash.

In this case, cert-manager will fail `did not get expected response when querying endpoint, expected 'xxxx' but got: yyyy (truncated)`.

This kind of error can be thrown for multiple reasons. This case shows a correctly formatted response, but not the expected one. The solution is to configure the Load Balancer with TCP protocol so that the HTTP request will not be intercepted by the host.

## PROXY protocol

Some load balancers and service meshes prepend a
[PROXY protocol](https://www.haproxy.org/download/2.9/doc/proxy-protocol.txt)
header to every TCP connection they forward. The header carries the original
client address, because the backend would otherwise only see the address of the
proxy. Examples include:

- Istio, when a `DestinationRule` sets `trafficPolicy.proxyProtocol`.
- HAProxy, when a `server` line has `send-proxy` or `send-proxy-v2`.
- Envoy, when an upstream cluster uses the `proxy_protocol` transport socket.
- AWS Network Load Balancer, when "Proxy protocol v2" is enabled on the target
  group.

The HTTP-01 solver pod that cert-manager creates speaks plain HTTP. When a
connection starts with a PROXY header instead of an HTTP request line, the pod
answers `400 Bad Request`. The cert-manager self check then fails and the
Challenge never becomes ready:

```text
Waiting for HTTP-01 challenge propagation: wrong status code '400', expected '200'
```

To confirm the cause, first send the challenge request directly to the
`cm-acme-http-solver-*` Service from inside the cluster. Set the `Host` header to
the domain, because the solver answers `404` for any other host:

```bash
curl -i -H 'Host: <domain>' http://<solver-service>.<namespace>:8089/.well-known/acme-challenge/<token>
```

Then send the same request through the load balancer. The `-L` and `-k` options
follow redirects and ignore certificate errors, as the self check does:

```bash
curl -ikL http://<domain>/.well-known/acme-challenge/<token>
```

If the first request returns the challenge key and the second returns `400`, a
proxy is probably sending a PROXY header to a server that does not accept it.

That server may be an ingress controller or gateway rather than the solver. For
example, NGINX also answers `400` to an unexpected PROXY header, and records the
`PROXY` line in its access log. In that case, configure the ingress controller to
accept the PROXY protocol. The fixes below only apply when the header reaches the
solver pod.

An ingress controller that requires the header rejects connections that do not
come through the load balancer. In some clusters, the self check is one of those
connections, because Kubernetes routes traffic for the load balancer IP address
directly to the ingress controller. If the challenge URL works from the internet
but the self check still fails, see
[Skip the self-check with `waitInsteadOfSelfCheck`](../README.md#skip-the-self-check-with-waitinsteadofselfcheck).

### Stop sending the header to the solver

The simplest fix is to configure the proxy so that it does not send the PROXY
header to the solver Service. The solver does not use the client address, so
nothing is lost.

With Istio, `trafficPolicy.proxyProtocol` is set per host in a
`DestinationRule`. Scope the rule to the hosts that need it, so that it does
not match the `cm-acme-http-solver-*` Services. See the
[Istio `DestinationRule` reference](https://istio.io/latest/docs/reference/config/networking/destination-rule/#TrafficPolicy-ProxyProtocol).

### Accept the header in the solver

> ℹ️ This feature is available in cert-manager `>= v1.22.0`.

If you cannot change the proxy, you can tell cert-manager to start every solver
pod with PROXY protocol enabled:

```bash
--acme-http01-solver-proxy-protocol
```

With the cert-manager Helm chart, add the flag to `extraArgs` in your values file.
Keep any flags that are already in the list. Do not use `--set` if you have other
flags there, because it replaces the whole list:

```yaml
extraArgs:
  - --acme-http01-solver-proxy-protocol
```

When the flag is set, every solver pod **requires** a PROXY protocol header
(version 1 or 2) on every connection. A connection without a header is closed.
Only enable it when all traffic to the solver pods arrives through a proxy that
sends the header. The flag applies to all HTTP-01 solvers created by that
cert-manager controller; it cannot be set per Issuer.

The flag does not change solver pods that already exist. If a Challenge is
already waiting, delete its `cm-acme-http-solver-*` pod after you set the flag.
cert-manager creates a new pod with the flag before the next self check.

The solver does not use the client address from the header, so a client that
forges a header gains nothing beyond what it could already do by reaching the
pod directly.
