---
title: controller CLI reference
description: "cert-manager controller CLI documentation"
---
```

cert-manager is a Kubernetes addon to automate the management and issuance of
TLS certificates from various issuing sources.

It will ensure certificates are valid and up to date periodically, and attempt
to renew certificates at an appropriate time before expiry.

Usage:
  controller [flags]

Flags:
      --acme-http01-solver-extra-labels mapStringString         A set of key=value pairs for additional labels to apply to dynamically-created ACME HTTP01 solver resources (pods, services, ingresses, or Gateway API HTTPRoutes). The following ACME identity label keys are reserved and will be silently ignored: acme.cert-manager.io/http-domain, acme.cert-manager.io/http-token, acme.cert-manager.io/http01-solver. These labels can be overridden by per-Issuer podTemplate/ingressTemplate/GatewayHTTPRoute.Labels.
      --acme-http01-solver-image string                         The docker image to use to solve ACME HTTP01 challenges. You most likely will not need to change this parameter unless you are testing a new feature or developing cert-manager. (default "quay.io/jetstack/cert-manager-acmesolver:canary")
      --acme-http01-solver-nameservers strings                  A list of comma separated dns server endpoints used for ACME HTTP01 check requests. This should be a list containing host and port, for example 8.8.8.8:53,8.8.4.4:53
      --acme-http01-solver-proxy-protocol[=true|false]          If true, ACME HTTP-01 solver pods require a PROXY protocol v1 or v2 header on every connection. Only enable this if every connection to the solver pods comes through a proxy that sends the header.
      --acme-http01-solver-resource-limits-cpu string           Defines the resource limits CPU size when spawning new ACME HTTP01 challenge solver pods. (default "100m")
      --acme-http01-solver-resource-limits-memory string        Defines the resource limits Memory size when spawning new ACME HTTP01 challenge solver pods. (default "64Mi")
      --acme-http01-solver-resource-request-cpu string          Defines the resource request CPU size when spawning new ACME HTTP01 challenge solver pods. (default "10m")
      --acme-http01-solver-resource-request-memory string       Defines the resource request Memory size when spawning new ACME HTTP01 challenge solver pods. (default "64Mi")
      --acme-http01-solver-run-as-non-root[=true|false]         Defines the ability to run the http01 solver as root for troubleshooting issues (default true)
      --acme-http01-solver-runtime-class-name string            RuntimeClassName to apply to ACME HTTP01 solver pods
      --auto-certificate-annotations strings                    The annotation consumed by the ingress-shim controller to indicate an ingress is requesting a certificate (default [kubernetes.io/tls-acme])
      --certificate-request-maximum-backoff-duration duration   Maximum duration to back off when a certificate request fails. The backoff delay starts at the minimum backoff duration and is exponentially increased with each consecutive failure, but will never exceed this maximum (default 32h). (default 32h0m0s)
      --certificate-request-minimum-backoff-duration duration   Minimum duration to back off when a certificate request fails (default 1h). The backoff delay starts at this value and is exponentially increased with each consecutive failure, up to the configured maximum backoff duration. (default 1h0m0s)
      --cluster-issuer-ambient-credentials[=true|false]         Whether a cluster-issuer may make use of ambient credentials for issuers. 'Ambient Credentials' are credentials drawn from the environment, metadata services, or local files which are not explicitly configured in the ClusterIssuer API object. When this flag is enabled, the following sources for credentials are also used: AWS - All sources the Go SDK defaults to, notably including any EC2 IAM roles available via instance metadata. (default true)
      --cluster-resource-namespace string                       Namespace to store resources owned by cluster scoped resources such as ClusterIssuer in. This must be specified if ClusterIssuers are enabled. (default "kube-system")
      --concurrent-workers int                                  The number of concurrent workers for each controller. (default 5)
      --config string                                           Path to a file containing a ControllerConfiguration object used to configure the controller
      --controllers strings                                     A list of controllers to enable. '--controllers=*' enables all on-by-default controllers, '--controllers=foo' enables just the controller named 'foo', '--controllers=*,-foo' disables the controller named 'foo'.
                                                                All controllers: issuers, clusterissuers, certificates-metrics, ingress-shim, gateway-shim, orders, challenges, certificaterequests-issuer-acme, certificaterequests-approver, certificaterequests-issuer-ca, certificaterequests-issuer-selfsigned, certificaterequests-issuer-vault, certificaterequests-issuer-venafi, certificates-trigger, certificates-issuing, certificates-key-manager, certificates-request-manager, certificates-readiness, certificates-revision-manager, certificatesigningrequests-issuer-acme, certificatesigningrequests-issuer-ca, certificatesigningrequests-issuer-selfsigned, certificatesigningrequests-issuer-venafi, certificatesigningrequests-issuer-vault (default [*])
      --copied-annotation-prefixes strings                      Specify which annotations should/shouldn't be copiedfrom Certificate to CertificateRequest and Order, as well as from CertificateSigningRequest to Order, by passing a list of annotation key prefixes.A prefix starting with a dash(-) specifies an annotation that shouldn't be copied. Example: '*,-kubectl.kubernetes.io/'- all annotationswill be copied apart from the ones where the key is prefixed with 'kubectl.kubernetes.io/'. (default [*,-kubectl.kubernetes.io/,-fluxcd.io/,-argocd.argoproj.io/])
      --default-issuer-group string                             Group of the Issuer to use when the tls is requested but issuer group is not specified on the ingress resource. (default "cert-manager.io")
      --default-issuer-kind string                              Kind of the Issuer to use when the tls is requested but issuer kind is not specified on the ingress resource. (default "Issuer")
      --default-issuer-name string                              Name of the Issuer to use when the tls is requested but issuer name is not specified on the ingress resource.
      --dns01-check-retry-period duration                       The duration the controller should wait between a propagation check. Despite the name, this flag is used to configure the wait period for both DNS01 and HTTP01 challenge propagation checks. For DNS01 challenges the propagation check verifies that a TXT record with the challenge token has been created. For HTTP01 challenges the propagation check verifies that the challenge token is served at the challenge URL.This should be a valid duration string, for example 180s or 1h (default 10s)
      --dns01-recursive-nameservers <ip address>:<port>         A list of comma separated dns server endpoints used for DNS01 and DNS-over-HTTPS (DoH) check requests. This should be a list containing entries of the following formats: <ip address>:<port> or `https://<DoH RFC 8484 server address>`. For example: `8.8.8.8:53,8.8.4.4:53,[2001:4860:4860::8888]:53` or `https://1.1.1.1/dns-query,https://8.8.8.8/dns-query`. To make sure ALL DNS requests happen through DoH, `dns01-recursive-nameservers-only` should also be set to true.
      --dns01-recursive-nameservers-only[=true|false]           When true, cert-manager will only ever query the configured DNS resolvers to perform the ACME DNS01 self check. This is useful in DNS constrained environments, where access to authoritative nameservers is restricted. Enabling this option could cause the DNS01 self check to take longer due to caching performed by the recursive nameservers.
      --enable-certificate-owner-ref[=true|false]               Whether to set the certificate resource as an owner of secret where the tls certificate is stored. When this flag is enabled, the secret will be automatically removed when the certificate resource is deleted.
      --enable-gateway-api[=true|false]                         Whether gateway API integration is enabled within cert-manager. The ExperimentalGatewayAPISupport feature gate must also be enabled (default as of 1.15).
      --enable-gateway-api-listenerset[=true|false]             Whether ListenerSets support is enabled within cert-manager. The ListenerSet feature gate must also be enabled.
      --enable-profiling[=true|false]                           Enable profiling for controller.
      --extra-certificate-annotations strings                   Extra annotation to be added by the ingress-shim controller to certificate object
      --feature-gates mapStringBool                             A set of key=value pairs that describe feature gates for alpha/experimental features. Options are:
                                                                ACMEHTTP01IngressPathTypeExact=true|false (BETA - default=true)
                                                                ACMEUseARI=true|false (ALPHA - default=false)
                                                                AllAlpha=true|false (ALPHA - default=false)
                                                                AllBeta=true|false (BETA - default=false)
                                                                ExperimentalCertificateSigningRequestControllers=true|false (ALPHA - default=false)
                                                                ExperimentalGatewayAPISupport=true|false (BETA - default=true)
                                                                ListenerSets=true|false (ALPHA - default=false)
                                                                LiteralCertificateSubject=true|false (BETA - default=true)
                                                                MLDSAPrivateKeys=true|false (ALPHA - default=false)
                                                                NameConstraints=true|false (BETA - default=true)
                                                                OtherNames=true|false (BETA - default=true)
                                                                SecretsFilteredCaching=true|false (BETA - default=true)
                                                                ServerSideApply=true|false (ALPHA - default=false)
                                                                StableCertificateRequestName=true|false (BETA - default=true)
                                                                UseCertificateRequestBasicConstraints=true|false (ALPHA - default=false)
                                                                ValidateCAA=true|false (ALPHA - default=false)
      --gateway-api-extra-protocols strings                     A comma-separated list of additional Gateway Listener protocol types that the Gateway API shim should treat as TLS-capable. By default, only HTTPS and TLS protocol types are processed. Each entry must exactly match the protocol string as it appears on the Gateway Listener, e.g. 'DTLS'.
  -h, --help[=true|false]                                       help for controller
      --issuer-ambient-credentials[=true|false]                 Whether an issuer may make use of ambient credentials. 'Ambient Credentials' are credentials drawn from the environment, metadata services, or local files which are not explicitly configured in the Issuer API object. When this flag is enabled, the following sources for credentials are also used: AWS - All sources the Go SDK defaults to, notably including any EC2 IAM roles available via instance metadata.
      --kube-api-burst int                                      the maximum burst queries-per-second of requests sent to the Kubernetes apiserver (default 50)
      --kube-api-qps float32                                    indicates the maximum queries-per-second requests to the Kubernetes apiserver (default 20)
      --kubeconfig string                                       Paths to a kubeconfig. Only required if out-of-cluster.
      --leader-elect[=true|false]                               If true, cert-manager will perform leader election between instances to ensure no more than one instance of cert-manager operates at a time (default true)
      --leader-election-lease-duration duration                 The duration that non-leader candidates will wait after observing a leadership renewal until attempting to acquire leadership of a led but unrenewed leader slot. This is effectively the maximum duration that a leader can be stopped before it is replaced by another candidate. This is only applicable if leader election is enabled. (default 1m0s)
      --leader-election-namespace string                        Namespace used to perform leader election. Only used if leader election is enabled (default "kube-system")
      --leader-election-renew-deadline duration                 The interval between attempts by the acting master to renew a leadership slot before it stops leading. This must be less than or equal to the lease duration. This is only applicable if leader election is enabled. (default 40s)
      --leader-election-retry-period duration                   The duration the clients should wait between attempting acquisition and renewal of a leadership. This is only applicable if leader election is enabled. (default 15s)
      --log-flush-frequency duration                            Maximum number of seconds between log flushes (default 5s)
      --logging-format string                                   Sets the log format. Permitted formats: "json" (gated by LoggingBetaOptions), "text". (default "text")
      --master string                                           Optional apiserver host address to connect to. If not specified, autoconfiguration will be attempted.
      --max-certificate-bundle-size int                         Maximum size in bytes for PEM-encoded certificate bundles. (default 330000)
      --max-certificate-chain-length int                        Maximum size in bytes for a PEM-encoded certificate chain. (default 95000)
      --max-certificate-size int                                Maximum size in bytes for a single PEM-encoded certificate. Large certificates with many DNS names may need larger values. (default 36500)
      --max-concurrent-challenges int                           The maximum number of challenges that can be scheduled as 'processing' at once. (default 60)
      --max-private-key-size int                                Maximum size in bytes for a single PEM-encoded private key. (default 13000)
      --metrics-dynamic-serving-ca-secret-name string           name of the secret used to store the CA that signs serving certificates
      --metrics-dynamic-serving-ca-secret-namespace string      namespace of the secret used to store the CA that signs serving certificates
      --metrics-dynamic-serving-dns-names strings               DNS names that should be present on certificates generated by the dynamic serving CA
      --metrics-dynamic-serving-leaf-duration duration          leaf duration of serving certificates (default 168h0m0s)
      --metrics-listen-address string                           The host and port that the metrics endpoint should listen on. (default "0.0.0.0:9402")
      --metrics-tls-cert-file string                            path to the file containing the TLS certificate to serve with
      --metrics-tls-cipher-suites strings                       Comma-separated list of cipher suites for the server. If omitted, the default Go cipher suites will be used.  Possible values: TLS_AES_128_GCM_SHA256,TLS_AES_256_GCM_SHA384,TLS_CHACHA20_POLY1305_SHA256,TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA,TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256,TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA,TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,TLS_ECDHE_ECDSA_WITH_RC4_128_SHA,TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA,TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA,TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256,TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,TLS_ECDHE_RSA_WITH_RC4_128_SHA,TLS_RSA_WITH_3DES_EDE_CBC_SHA,TLS_RSA_WITH_AES_128_CBC_SHA,TLS_RSA_WITH_AES_128_CBC_SHA256,TLS_RSA_WITH_AES_128_GCM_SHA256,TLS_RSA_WITH_AES_256_CBC_SHA,TLS_RSA_WITH_AES_256_GCM_SHA384,TLS_RSA_WITH_RC4_128_SHA
      --metrics-tls-min-version string                          Minimum TLS version supported. If omitted, the default Go minimum version will be used. Possible values: VersionTLS10, VersionTLS11, VersionTLS12, VersionTLS13
      --metrics-tls-private-key-file string                     path to the file containing the TLS private key to serve with
      --namespace string                                        If set, this limits the scope of cert-manager to a single namespace and ClusterIssuers are disabled. If not specified, all namespaces will be watched
      --profiler-address string                                 The host and port that Go profiler should listen on, i.e localhost:6060. Ensure that profiler is not exposed on a public address. Profiler will be served at /debug/pprof. (default "localhost:6060")
  -v, --v Level                                                 number for the log level verbosity
      --vmodule pattern=N,...                                   comma-separated list of pattern=N settings for file-filtered logging (only works for text log format)
```
