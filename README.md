# pod-health-controller

A Kuberneres native controller written in Go to continuously observe Pod health and report workload health conditions through custom Kubernetes resources.


## Overview 


Pod Health Controller is an experimental Kubernetes controller designed to monitor Pod Health across namespaces using declarative policies

It introduces a custom resource called `PodHealthPolicy`, allowing users to define health monitoring for their workloads.

The controller follows the Kubernetes reconciliation model to continuously observe actual cluster state and report deviations from desired policy.



## Project Goals


- Monitor Pod Health and container restart counts.
- Introduce custom resources using CRDs.
- Implement declarative reconciliation.
- Expose health conditions through Kubernetes resource status.
- Follow Kubernetes API conventions and controller-runtime best practices.


## Planned Features

- [ ] PodHealthPolicy Custom Resource Definition
- [ ] Pod discovery and monitoring
- [ ] Container restart threshold monitoring
- [ ] Reconciliation and status management
- [ ] Kubernetes events for health violations
- [ ] Unit and integration tests
- [ ] RBAC and deployment manifests
- [ ] CI pipeline


## Architecture

The controller will:

1. Watch `PodHealthPolicy` resources.
2. Discover Pods in the configured namespace.
3. Inspect Pod health and container restart counts.
4. Evaluate observed state against configured thresholds.
5. Update the custom resource status.
6. Emit Kubernetes events when configured thresholds are exceeded.


## Technology Stack

- Go
- Kubernetes API machinery
- Kubebuilder
- controller-runtime
- client-go
- Ginkgo and Gomega
- kind


## Development Status

Early development. APIs and implementation details are subject to change.

## Non-goals


The initial implementation is observational. It will not automatically restart, delete, or modify application workloads.

## Contributing


Contributions, suggestions, bug reports, and architectural discussions are welcome.

## License

Apache License 2.0