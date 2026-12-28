<!--
Copyright The Shipwright Contributors

SPDX-License-Identifier: Apache-2.0
-->

<p align="center">
    <img alt="Work in Progress" src="https://img.shields.io/badge/Status-Work%20in%20Progress-informational">
    <a alt="GoReport" href="https://goreportcard.com/report/github.com/shipwright-io/build"><img src="https://goreportcard.com/badge/github.com/shipwright-io/build"></a>
    <a href="https://github.com/shipwright-io/build/blob/main/LICENSE"><img alt="License" src="https://img.shields.io/github/license/shipwright-io/build"></a>
    <a href="https://pkg.go.dev/mod/github.com/shipwright-io/build"><img src="https://img.shields.io/badge/go.dev-reference-007d9c?logo=go&logoColor=white"></a>
    <a href="https://bestpractices.dev/projects/5315"><img src="https://bestpractices.dev/projects/5315/badge" alt="openssf best practices badge"></a>
    <img src="https://api.scorecard.dev/projects/github.com/shipwright-io/build/badge" alt="openssf scorecard"/>
</p>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="./.docs/shipwright-logo-darkbg-512.png">
  <source media="(prefers-color-scheme: light)" srcset="./.docs/shipwright-logo-lightbg-512.png">
  <img alt="Shows the Shipwright logo, which is a heptagon containing a stylized ship next to the word shipwright." src="./.docs/shipwright-logo-lightbg-512.png">
</picture>

Shipwright is an extensible framework for building container images on Kubernetes.

## Why?

With Shipwright, developers get a simplified approach for building container images, by defining a minimal YAML that does not require
any previous knowledge of containers or container tooling. All you need is your source code in git and access to a container registry.

Shipwright supports any tool that can build container images in Kubernetes clusters, such as:

- [Kaniko](https://github.com/GoogleContainerTools/kaniko)
- [Cloud Native Buildpacks](https://buildpacks.io/)
- [BuildKit](https://github.com/moby/buildkit)
- [Buildah](https://buildah.io/)

## Try It!

- We assume you already have a Kubernetes cluster (v1.34+). If you don't, you can use [KinD](https://kind.sigs.k8s.io), which you can install by running [`./hack/install-kind.sh`](./hack/install-kind.sh).

- We also require a Tekton installation (v1.9+). To install the latest LTS release, run:

  ```bash
  kubectl apply --filename https://infra.tekton.dev/tekton-releases/pipeline/previous/v1.18.0/release.yaml
  ```

  If you are using OpenShift cluster refer [Running on OpenShift](#running-on-openshift) for some more configurations.

- Install the Shipwright deployment. To install the latest version, run:

  ```bash
  VERSION=$(curl -s https://api.github.com/repos/shipwright-io/build/releases/latest | jq -r .tag_name)
  kubectl apply --filename https://github.com/shipwright-io/build/releases/download/${VERSION}/release.yaml --server-side
  curl --silent --location https://raw.githubusercontent.com/shipwright-io/build/${VERSION}/hack/setup-webhook-cert.sh | bash
  curl --silent --location https://raw.githubusercontent.com/shipwright-io/build/${VERSION}/hack/storage-version-migration.sh | bash
  ```

  To install the latest nightly release, run:

  ```bash
  kubectl apply --filename "https://github.com/shipwright-io/build/releases/download/nightly/nightly-$(curl --silent --location https://github.com/shipwright-io/build/releases/download/nightly/latest.txt).yaml" --server-side
  curl --silent --location https://raw.githubusercontent.com/shipwright-io/build/main/hack/setup-webhook-cert.sh | bash
  curl --silent --location https://raw.githubusercontent.com/shipwright-io/build/main/hack/storage-version-migration.sh | bash
  ```

- Install the Shipwright strategies. To install the latest version, run:

  ```bash
  VERSION=$(curl -s https://api.github.com/repos/shipwright-io/build/releases/latest | jq -r .tag_name)
  kubectl apply --filename https://github.com/shipwright-io/build/releases/download/${VERSION}/sample-strategies.yaml --server-side
  ```

  To install the latest nightly release, run:

  ```bash
  kubectl apply --filename "https://github.com/shipwright-io/build/releases/download/nightly/nightly-$(curl --silent --location https://github.com/shipwright-io/build/releases/download/nightly/latest.txt)-sample-strategies.yaml" --server-side
  ```

- Generate a secret to access your container registry, such as one on [Docker Hub](https://hub.docker.com/) or [Quay.io](https://quay.io/):

  ```bash
  REGISTRY_SERVER=https://index.docker.io/v1/ REGISTRY_USER=<your_registry_user> REGISTRY_PASSWORD=<your_registry_password>
  kubectl create secret docker-registry push-secret \
      --docker-server=$REGISTRY_SERVER \
      --docker-username=$REGISTRY_USER \
      --docker-password=$REGISTRY_PASSWORD  \
      --docker-email=<your_email>
  ```

- Create a *Build* object, replacing `<REGISTRY_ORG>` with the registry username your `push-secret` secret have access to:

  ```bash
  REGISTRY_ORG=<your_registry_org>
  cat <<EOF | kubectl apply -f -
  apiVersion: shipwright.io/v1beta1
  kind: Build
  metadata:
    name: buildpack-nodejs-build
  spec:
    source:
      type: Git
      git:
        url: https://github.com/shipwright-io/sample-nodejs
      contextDir: source-build
    strategy:
      name: buildpacks-v3
      kind: ClusterBuildStrategy
    output:
      image: docker.io/${REGISTRY_ORG}/sample-nodejs:latest
      pushSecret: push-secret
  EOF
  ```

  To view the *Build* which you just created:

  ```bash
  $ kubectl get builds
 
  NAME                     REGISTERED   REASON      BUILDSTRATEGYKIND      BUILDSTRATEGYNAME   CREATIONTIME
  buildpack-nodejs-build   True         Succeeded   ClusterBuildStrategy   buildpacks-v3       68s
  ```  

- Submit your *BuildRun*:

  ```bash
  cat <<EOF | kubectl create -f -
  apiVersion: shipwright.io/v1beta1
  kind: BuildRun
  metadata:
    generateName: buildpack-nodejs-buildrun-
  spec:
    build:
      name: buildpack-nodejs-build
  EOF
  ```

- Wait until your *BuildRun* is completed and then you can view it as follows:

  ```bash
  $ kubectl get buildruns
  
  NAME                              SUCCEEDED   REASON      STARTTIME   COMPLETIONTIME
  buildpack-nodejs-buildrun-xyzds   True        Succeeded   69s         2s
  ```

  or

  ```bash
  kubectl get buildrun --output name | xargs kubectl wait --for=condition=Succeeded --timeout=180s
  ```

- After your *BuildRun* is completed, check your container registry, you will find the new generated image uploaded there.

### Running on OpenShift

If you are running on OpenShift and if the `pipeline` service account isn't already created,
here are the steps to create the same:

```sh
oc create serviceaccount pipeline
oc adm policy add-scc-to-user privileged -z pipeline
oc adm policy add-role-to-user edit -z pipeline
```

## Please tell us more!

Depending on your source code, you might want to build it differently with Shipwright.

To find out more on what's the best strategy or what else can Shipwright do for you, please visit our [tutorial](./docs/tutorials/README.md)!

## More information

### Read the Docs

| Version | Docs | Examples |
| ------------------------------------------------------------------------ | ---------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| HEAD | [Docs @ HEAD](docs/README.md) | [Examples @ HEAD](samples) |
| [v0.22.3](https://github.com/shipwright-io/build/releases/tag/v0.22.3)    | [Docs @ v0.22.3](https://github.com/shipwright-io/build/tree/v0.22.3/docs) | [Examples @ v0.22.3](https://github.com/shipwright-io/build/tree/v0.22.3/samples) |
| [v0.22.2](https://github.com/shipwright-io/build/releases/tag/v0.22.2)    | [Docs @ v0.22.2](https://github.com/shipwright-io/build/tree/v0.22.2/docs) | [Examples @ v0.22.2](https://github.com/shipwright-io/build/tree/v0.22.2/samples) |
| [v0.22.1](https://github.com/shipwright-io/build/releases/tag/v0.22.1)    | [Docs @ v0.22.1](https://github.com/shipwright-io/build/tree/v0.22.1/docs) | [Examples @ v0.22.1](https://github.com/shipwright-io/build/tree/v0.22.1/samples) |
| [v0.22.0](https://github.com/shipwright-io/build/releases/tag/v0.22.0)    | [Docs @ v0.22.0](https://github.com/shipwright-io/build/tree/v0.22.0/docs) | [Examples @ v0.22.0](https://github.com/shipwright-io/build/tree/v0.22.0/samples) |
| [v0.21.11](https://github.com/shipwright-io/build/releases/tag/v0.21.11)    | [Docs @ v0.21.11](https://github.com/shipwright-io/build/tree/v0.21.11/docs) | [Examples @ v0.21.11](https://github.com/shipwright-io/build/tree/v0.21.11/samples) |
| [v0.21.10](https://github.com/shipwright-io/build/releases/tag/v0.21.10)    | [Docs @ v0.21.10](https://github.com/shipwright-io/build/tree/v0.21.10/docs) | [Examples @ v0.21.10](https://github.com/shipwright-io/build/tree/v0.21.10/samples) |
| [v0.21.9](https://github.com/shipwright-io/build/releases/tag/v0.21.9)    | [Docs @ v0.21.9](https://github.com/shipwright-io/build/tree/v0.21.9/docs) | [Examples @ v0.21.9](https://github.com/shipwright-io/build/tree/v0.21.9/samples) |
| [v0.21.8](https://github.com/shipwright-io/build/releases/tag/v0.21.8)    | [Docs @ v0.21.8](https://github.com/shipwright-io/build/tree/v0.21.8/docs) | [Examples @ v0.21.8](https://github.com/shipwright-io/build/tree/v0.21.8/samples) |
| [v0.21.7](https://github.com/shipwright-io/build/releases/tag/v0.21.7)    | [Docs @ v0.21.7](https://github.com/shipwright-io/build/tree/v0.21.7/docs) | [Examples @ v0.21.7](https://github.com/shipwright-io/build/tree/v0.21.7/samples) |
| [v0.21.6](https://github.com/shipwright-io/build/releases/tag/v0.21.6)    | [Docs @ v0.21.6](https://github.com/shipwright-io/build/tree/v0.21.6/docs) | [Examples @ v0.21.6](https://github.com/shipwright-io/build/tree/v0.21.6/samples) |
| [v0.21.5](https://github.com/shipwright-io/build/releases/tag/v0.21.5)    | [Docs @ v0.21.5](https://github.com/shipwright-io/build/tree/v0.21.5/docs) | [Examples @ v0.21.5](https://github.com/shipwright-io/build/tree/v0.21.5/samples) |
| [v0.21.4](https://github.com/shipwright-io/build/releases/tag/v0.21.4)    | [Docs @ v0.21.4](https://github.com/shipwright-io/build/tree/v0.21.4/docs) | [Examples @ v0.21.4](https://github.com/shipwright-io/build/tree/v0.21.4/samples) |
| [v0.21.3](https://github.com/shipwright-io/build/releases/tag/v0.21.3)    | [Docs @ v0.21.3](https://github.com/shipwright-io/build/tree/v0.21.3/docs) | [Examples @ v0.21.3](https://github.com/shipwright-io/build/tree/v0.21.3/samples) |
| [v0.21.2](https://github.com/shipwright-io/build/releases/tag/v0.21.2)    | [Docs @ v0.21.2](https://github.com/shipwright-io/build/tree/v0.21.2/docs) | [Examples @ v0.21.2](https://github.com/shipwright-io/build/tree/v0.21.2/samples) |
| [v0.21.1](https://github.com/shipwright-io/build/releases/tag/v0.21.1)    | [Docs @ v0.21.1](https://github.com/shipwright-io/build/tree/v0.21.1/docs) | [Examples @ v0.21.1](https://github.com/shipwright-io/build/tree/v0.21.1/samples) |
| [v0.21.0](https://github.com/shipwright-io/build/releases/tag/v0.21.0)    | [Docs @ v0.21.0](https://github.com/shipwright-io/build/tree/v0.21.0/docs) | [Examples @ v0.21.0](https://github.com/shipwright-io/build/tree/v0.21.0/samples) |
| [v0.20.14](https://github.com/shipwright-io/build/releases/tag/v0.20.14) | [Docs @ v0.20.14](https://github.com/shipwright-io/build/tree/v0.20.14/docs) | [Examples @ v0.20.14](https://github.com/shipwright-io/build/tree/v0.20.14/samples) |
| [v0.20.13](https://github.com/shipwright-io/build/releases/tag/v0.20.13) | [Docs @ v0.20.13](https://github.com/shipwright-io/build/tree/v0.20.13/docs) | [Examples @ v0.20.13](https://github.com/shipwright-io/build/tree/v0.20.13/samples) |
| [v0.20.12](https://github.com/shipwright-io/build/releases/tag/v0.20.12) | [Docs @ v0.20.12](https://github.com/shipwright-io/build/tree/v0.20.12/docs) | [Examples @ v0.20.12](https://github.com/shipwright-io/build/tree/v0.20.12/samples) |
| [v0.20.11](https://github.com/shipwright-io/build/releases/tag/v0.20.11) | [Docs @ v0.20.11](https://github.com/shipwright-io/build/tree/v0.20.11/docs) | [Examples @ v0.20.11](https://github.com/shipwright-io/build/tree/v0.20.11/samples) |
| [v0.20.10](https://github.com/shipwright-io/build/releases/tag/v0.20.10) | [Docs @ v0.20.10](https://github.com/shipwright-io/build/tree/v0.20.10/docs) | [Examples @ v0.20.10](https://github.com/shipwright-io/build/tree/v0.20.10/samples) |
| [v0.20.9](https://github.com/shipwright-io/build/releases/tag/v0.20.9) | [Docs @ v0.20.9](https://github.com/shipwright-io/build/tree/v0.20.9/docs) | [Examples @ v0.20.9](https://github.com/shipwright-io/build/tree/v0.20.9/samples) |
| [v0.20.8](https://github.com/shipwright-io/build/releases/tag/v0.20.8) | [Docs @ v0.20.8](https://github.com/shipwright-io/build/tree/v0.20.8/docs) | [Examples @ v0.20.8](https://github.com/shipwright-io/build/tree/v0.20.8/samples) |
| [v0.20.7](https://github.com/shipwright-io/build/releases/tag/v0.20.7) | [Docs @ v0.20.7](https://github.com/shipwright-io/build/tree/v0.20.7/docs) | [Examples @ v0.20.7](https://github.com/shipwright-io/build/tree/v0.20.7/samples) |
| [v0.20.6](https://github.com/shipwright-io/build/releases/tag/v0.20.6) | [Docs @ v0.20.6](https://github.com/shipwright-io/build/tree/v0.20.6/docs) | [Examples @ v0.20.6](https://github.com/shipwright-io/build/tree/v0.20.6/samples) |
| [v0.20.5](https://github.com/shipwright-io/build/releases/tag/v0.20.5) | [Docs @ v0.20.5](https://github.com/shipwright-io/build/tree/v0.20.5/docs) | [Examples @ v0.20.5](https://github.com/shipwright-io/build/tree/v0.20.5/samples) |
| [v0.20.4](https://github.com/shipwright-io/build/releases/tag/v0.20.4) | [Docs @ v0.20.4](https://github.com/shipwright-io/build/tree/v0.20.4/docs) | [Examples @ v0.20.4](https://github.com/shipwright-io/build/tree/v0.20.4/samples) |
| [v0.20.3](https://github.com/shipwright-io/build/releases/tag/v0.20.3) | [Docs @ v0.20.3](https://github.com/shipwright-io/build/tree/v0.20.3/docs) | [Examples @ v0.20.3](https://github.com/shipwright-io/build/tree/v0.20.3/samples) |
| [v0.20.2](https://github.com/shipwright-io/build/releases/tag/v0.20.2) | [Docs @ v0.20.2](https://github.com/shipwright-io/build/tree/v0.20.2/docs) | [Examples @ v0.20.2](https://github.com/shipwright-io/build/tree/v0.20.2/samples) |
| [v0.20.1](https://github.com/shipwright-io/build/releases/tag/v0.20.1) | [Docs @ v0.20.1](https://github.com/shipwright-io/build/tree/v0.20.1/docs) | [Examples @ v0.20.1](https://github.com/shipwright-io/build/tree/v0.20.1/samples) |
| [v0.20.0](https://github.com/shipwright-io/build/releases/tag/v0.20.0) | [Docs @ v0.20.0](https://github.com/shipwright-io/build/tree/v0.20.0/docs) | [Examples @ v0.20.0](https://github.com/shipwright-io/build/tree/v0.20.0/samples) |
| [v0.19.8](https://github.com/shipwright-io/build/releases/tag/v0.19.8) | [Docs @ v0.19.8](https://github.com/shipwright-io/build/tree/v0.19.8/docs) | [Examples @ v0.19.8](https://github.com/shipwright-io/build/tree/v0.19.8/samples) |
| [v0.19.7](https://github.com/shipwright-io/build/releases/tag/v0.19.7) | [Docs @ v0.19.7](https://github.com/shipwright-io/build/tree/v0.19.7/docs) | [Examples @ v0.19.7](https://github.com/shipwright-io/build/tree/v0.19.7/samples) |
| [v0.19.6](https://github.com/shipwright-io/build/releases/tag/v0.19.6) | [Docs @ v0.19.6](https://github.com/shipwright-io/build/tree/v0.19.6/docs) | [Examples @ v0.19.6](https://github.com/shipwright-io/build/tree/v0.19.6/samples) |
| [v0.19.5](https://github.com/shipwright-io/build/releases/tag/v0.19.5) | [Docs @ v0.19.5](https://github.com/shipwright-io/build/tree/v0.19.5/docs) | [Examples @ v0.19.5](https://github.com/shipwright-io/build/tree/v0.19.5/samples) |
| [v0.19.4](https://github.com/shipwright-io/build/releases/tag/v0.19.4) | [Docs @ v0.19.4](https://github.com/shipwright-io/build/tree/v0.19.4/docs) | [Examples @ v0.19.4](https://github.com/shipwright-io/build/tree/v0.19.4/samples) |
| [v0.19.3](https://github.com/shipwright-io/build/releases/tag/v0.19.3) | [Docs @ v0.19.3](https://github.com/shipwright-io/build/tree/v0.19.3/docs) | [Examples @ v0.19.3](https://github.com/shipwright-io/build/tree/v0.19.3/samples) |
| [v0.19.2](https://github.com/shipwright-io/build/releases/tag/v0.19.2) | [Docs @ v0.19.2](https://github.com/shipwright-io/build/tree/v0.19.2/docs) | [Examples @ v0.19.2](https://github.com/shipwright-io/build/tree/v0.19.2/samples) |
| [v0.19.1](https://github.com/shipwright-io/build/releases/tag/v0.19.1) | [Docs @ v0.19.1](https://github.com/shipwright-io/build/tree/v0.19.1/docs) | [Examples @ v0.19.1](https://github.com/shipwright-io/build/tree/v0.19.1/samples) |
| [v0.19.0](https://github.com/shipwright-io/build/releases/tag/v0.19.0) | [Docs @ v0.19.0](https://github.com/shipwright-io/build/tree/v0.19.0/docs) | [Examples @ v0.19.0](https://github.com/shipwright-io/build/tree/v0.19.0/samples) |
| [v0.18.4](https://github.com/shipwright-io/build/releases/tag/v0.18.4) | [Docs @ v0.18.4](https://github.com/shipwright-io/build/tree/v0.18.4/docs) | [Examples @ v0.18.4](https://github.com/shipwright-io/build/tree/v0.18.4/samples) |
| [v0.18.3](https://github.com/shipwright-io/build/releases/tag/v0.18.3) | [Docs @ v0.18.3](https://github.com/shipwright-io/build/tree/v0.18.3/docs) | [Examples @ v0.18.3](https://github.com/shipwright-io/build/tree/v0.18.3/samples) |
| [v0.18.2](https://github.com/shipwright-io/build/releases/tag/v0.18.2) | [Docs @ v0.18.2](https://github.com/shipwright-io/build/tree/v0.18.2/docs) | [Examples @ v0.18.2](https://github.com/shipwright-io/build/tree/v0.18.2/samples) |
| [v0.18.1](https://github.com/shipwright-io/build/releases/tag/v0.18.1) | [Docs @ v0.18.1](https://github.com/shipwright-io/build/tree/v0.18.1/docs) | [Examples @ v0.18.1](https://github.com/shipwright-io/build/tree/v0.18.1/samples) |
| [v0.18.0](https://github.com/shipwright-io/build/releases/tag/v0.18.0) | [Docs @ v0.18.0](https://github.com/shipwright-io/build/tree/v0.18.0/docs) | [Examples @ v0.18.0](https://github.com/shipwright-io/build/tree/v0.18.0/samples) |
| [v0.17.4](https://github.com/shipwright-io/build/releases/tag/v0.17.4) | [Docs @ v0.17.4](https://github.com/shipwright-io/build/tree/v0.17.4/docs) | [Examples @ v0.17.4](https://github.com/shipwright-io/build/tree/v0.17.4/samples) |
| [v0.17.3](https://github.com/shipwright-io/build/releases/tag/v0.17.3) | [Docs @ v0.17.3](https://github.com/shipwright-io/build/tree/v0.17.3/docs) | [Examples @ v0.17.3](https://github.com/shipwright-io/build/tree/v0.17.3/samples) |
| [v0.17.2](https://github.com/shipwright-io/build/releases/tag/v0.17.2) | [Docs @ v0.17.2](https://github.com/shipwright-io/build/tree/v0.17.2/docs) | [Examples @ v0.17.2](https://github.com/shipwright-io/build/tree/v0.17.2/samples) |
| [v0.17.1](https://github.com/shipwright-io/build/releases/tag/v0.17.1) | [Docs @ v0.17.1](https://github.com/shipwright-io/build/tree/v0.17.1/docs) | [Examples @ v0.17.1](https://github.com/shipwright-io/build/tree/v0.17.1/samples) |
| [v0.17.0](https://github.com/shipwright-io/build/releases/tag/v0.17.0) | [Docs @ v0.17.0](https://github.com/shipwright-io/build/tree/v0.17.0/docs) | [Examples @ v0.17.0](https://github.com/shipwright-io/build/tree/v0.17.0/samples) |
| [v0.16.13](https://github.com/shipwright-io/build/releases/tag/v0.16.13) | [Docs @ v0.16.13](https://github.com/shipwright-io/build/tree/v0.16.13/docs) | [Examples @ v0.16.13](https://github.com/shipwright-io/build/tree/v0.16.13/samples) |
| [v0.16.12](https://github.com/shipwright-io/build/releases/tag/v0.16.12) | [Docs @ v0.16.12](https://github.com/shipwright-io/build/tree/v0.16.12/docs) | [Examples @ v0.16.12](https://github.com/shipwright-io/build/tree/v0.16.12/samples) |
| [v0.16.11](https://github.com/shipwright-io/build/releases/tag/v0.16.11) | [Docs @ v0.16.11](https://github.com/shipwright-io/build/tree/v0.16.11/docs) | [Examples @ v0.16.11](https://github.com/shipwright-io/build/tree/v0.16.11/samples) |
| [v0.16.10](https://github.com/shipwright-io/build/releases/tag/v0.16.10) | [Docs @ v0.16.10](https://github.com/shipwright-io/build/tree/v0.16.10/docs) | [Examples @ v0.16.10](https://github.com/shipwright-io/build/tree/v0.16.10/samples) |
| [v0.16.9](https://github.com/shipwright-io/build/releases/tag/v0.16.9) | [Docs @ v0.16.9](https://github.com/shipwright-io/build/tree/v0.16.9/docs) | [Examples @ v0.16.9](https://github.com/shipwright-io/build/tree/v0.16.9/samples) |
| [v0.16.8](https://github.com/shipwright-io/build/releases/tag/v0.16.8) | [Docs @ v0.16.8](https://github.com/shipwright-io/build/tree/v0.16.8/docs) | [Examples @ v0.16.8](https://github.com/shipwright-io/build/tree/v0.16.8/samples) |
| [v0.16.7](https://github.com/shipwright-io/build/releases/tag/v0.16.7) | [Docs @ v0.16.7](https://github.com/shipwright-io/build/tree/v0.16.7/docs) | [Examples @ v0.16.7](https://github.com/shipwright-io/build/tree/v0.16.7/samples) |
| [v0.16.6](https://github.com/shipwright-io/build/releases/tag/v0.16.6) | [Docs @ v0.16.6](https://github.com/shipwright-io/build/tree/v0.16.6/docs) | [Examples @ v0.16.6](https://github.com/shipwright-io/build/tree/v0.16.6/samples) |
| [v0.16.5](https://github.com/shipwright-io/build/releases/tag/v0.16.5) | [Docs @ v0.16.5](https://github.com/shipwright-io/build/tree/v0.16.5/docs) | [Examples @ v0.16.5](https://github.com/shipwright-io/build/tree/v0.16.5/samples) |
| [v0.16.4](https://github.com/shipwright-io/build/releases/tag/v0.16.4) | [Docs @ v0.16.4](https://github.com/shipwright-io/build/tree/v0.16.4/docs) | [Examples @ v0.16.4](https://github.com/shipwright-io/build/tree/v0.16.4/samples) |
| [v0.16.3](https://github.com/shipwright-io/build/releases/tag/v0.16.3) | [Docs @ v0.16.3](https://github.com/shipwright-io/build/tree/v0.16.3/docs) | [Examples @ v0.16.3](https://github.com/shipwright-io/build/tree/v0.16.3/samples) |
| [v0.16.2](https://github.com/shipwright-io/build/releases/tag/v0.16.2) | [Docs @ v0.16.2](https://github.com/shipwright-io/build/tree/v0.16.2/docs) | [Examples @ v0.16.2](https://github.com/shipwright-io/build/tree/v0.16.2/samples) |
| [v0.16.1](https://github.com/shipwright-io/build/releases/tag/v0.16.1) | [Docs @ v0.16.1](https://github.com/shipwright-io/build/tree/v0.16.1/docs) | [Examples @ v0.16.1](https://github.com/shipwright-io/build/tree/v0.16.1/samples) |
| [v0.16.0](https://github.com/shipwright-io/build/releases/tag/v0.16.0) | [Docs @ v0.16.0](https://github.com/shipwright-io/build/tree/v0.16.0/docs) | [Examples @ v0.16.0](https://github.com/shipwright-io/build/tree/v0.16.0/samples) |
| [v0.15.9](https://github.com/shipwright-io/build/releases/tag/v0.15.9) | [Docs @ v0.15.9](https://github.com/shipwright-io/build/tree/v0.15.9/docs) | [Examples @ v0.15.9](https://github.com/shipwright-io/build/tree/v0.15.9/samples) |
| [v0.15.8](https://github.com/shipwright-io/build/releases/tag/v0.15.8) | [Docs @ v0.15.8](https://github.com/shipwright-io/build/tree/v0.15.8/docs) | [Examples @ v0.15.8](https://github.com/shipwright-io/build/tree/v0.15.8/samples) |
| [v0.15.7](https://github.com/shipwright-io/build/releases/tag/v0.15.7) | [Docs @ v0.15.7](https://github.com/shipwright-io/build/tree/v0.15.7/docs) | [Examples @ v0.15.7](https://github.com/shipwright-io/build/tree/v0.15.7/samples) |
| [v0.15.6](https://github.com/shipwright-io/build/releases/tag/v0.15.6) | [Docs @ v0.15.6](https://github.com/shipwright-io/build/tree/v0.15.6/docs) | [Examples @ v0.15.6](https://github.com/shipwright-io/build/tree/v0.15.6/samples) |
| [v0.15.5](https://github.com/shipwright-io/build/releases/tag/v0.15.5) | [Docs @ v0.15.5](https://github.com/shipwright-io/build/tree/v0.15.5/docs) | [Examples @ v0.15.5](https://github.com/shipwright-io/build/tree/v0.15.5/samples) |
| [v0.15.4](https://github.com/shipwright-io/build/releases/tag/v0.15.4) | [Docs @ v0.15.4](https://github.com/shipwright-io/build/tree/v0.15.4/docs) | [Examples @ v0.15.4](https://github.com/shipwright-io/build/tree/v0.15.4/samples) |
| [v0.15.3](https://github.com/shipwright-io/build/releases/tag/v0.15.3) | [Docs @ v0.15.3](https://github.com/shipwright-io/build/tree/v0.15.3/docs) | [Examples @ v0.15.3](https://github.com/shipwright-io/build/tree/v0.15.3/samples) |
| [v0.15.2](https://github.com/shipwright-io/build/releases/tag/v0.15.2) | [Docs @ v0.15.2](https://github.com/shipwright-io/build/tree/v0.15.2/docs) | [Examples @ v0.15.2](https://github.com/shipwright-io/build/tree/v0.15.2/samples) |
| [v0.15.1](https://github.com/shipwright-io/build/releases/tag/v0.15.1) | [Docs @ v0.15.1](https://github.com/shipwright-io/build/tree/v0.15.1/docs) | [Examples @ v0.15.1](https://github.com/shipwright-io/build/tree/v0.15.1/samples) |
| [v0.15.0](https://github.com/shipwright-io/build/releases/tag/v0.15.0) | [Docs @ v0.15.0](https://github.com/shipwright-io/build/tree/v0.15.0/docs) | [Examples @ v0.15.0](https://github.com/shipwright-io/build/tree/v0.15.0/samples) |
| [v0.14.4](https://github.com/shipwright-io/build/releases/tag/v0.14.4) | [Docs @ v0.14.4](https://github.com/shipwright-io/build/tree/v0.14.4/docs) | [Examples @ v0.14.4](https://github.com/shipwright-io/build/tree/v0.14.4/samples) |
| [v0.14.3](https://github.com/shipwright-io/build/releases/tag/v0.14.3) | [Docs @ v0.14.3](https://github.com/shipwright-io/build/tree/v0.14.3/docs) | [Examples @ v0.14.3](https://github.com/shipwright-io/build/tree/v0.14.3/samples) |
| [v0.14.2](https://github.com/shipwright-io/build/releases/tag/v0.14.2) | [Docs @ v0.14.2](https://github.com/shipwright-io/build/tree/v0.14.2/docs) | [Examples @ v0.14.2](https://github.com/shipwright-io/build/tree/v0.14.2/samples) |
| [v0.14.1](https://github.com/shipwright-io/build/releases/tag/v0.14.1) | [Docs @ v0.14.1](https://github.com/shipwright-io/build/tree/v0.14.1/docs) | [Examples @ v0.14.1](https://github.com/shipwright-io/build/tree/v0.14.1/samples) |
| [v0.14.0](https://github.com/shipwright-io/build/releases/tag/v0.14.0) | [Docs @ v0.14.0](https://github.com/shipwright-io/build/tree/v0.14.0/docs) | [Examples @ v0.14.0](https://github.com/shipwright-io/build/tree/v0.14.0/samples) |
| [v0.13.0](https://github.com/shipwright-io/build/releases/tag/v0.13.0) | [Docs @ v0.13.0](https://github.com/shipwright-io/build/tree/v0.12.0/docs) | [Examples @ v0.13.0](https://github.com/shipwright-io/build/tree/v0.13.0/samples) |
| [v0.12.0](https://github.com/shipwright-io/build/releases/tag/v0.12.0) | [Docs @ v0.12.0](https://github.com/shipwright-io/build/tree/v0.12.0/docs) | [Examples @ v0.12.0](https://github.com/shipwright-io/build/tree/v0.12.0/samples) |
| [v0.11.0](https://github.com/shipwright-io/build/releases/tag/v0.11.0) | [Docs @ v0.11.0](https://github.com/shipwright-io/build/tree/v0.11.0/docs) | [Examples @ v0.11.0](https://github.com/shipwright-io/build/tree/v0.11.0/samples) |
| [v0.10.0](https://github.com/shipwright-io/build/releases/tag/v0.10.0) | [Docs @ v0.10.0](https://github.com/shipwright-io/build/tree/v0.10.0/docs) | [Examples @ v0.10.0](https://github.com/shipwright-io/build/tree/v0.10.0/samples) |
| [v0.9.0](https://github.com/shipwright-io/build/releases/tag/v0.9.0) | [Docs @ v0.9.0](https://github.com/shipwright-io/build/tree/v0.9.0/docs) | [Examples @ v0.9.0](https://github.com/shipwright-io/build/tree/v0.9.0/samples) |
| [v0.8.0](https://github.com/shipwright-io/build/releases/tag/v0.8.0) | [Docs @ v0.8.0](https://github.com/shipwright-io/build/tree/v0.8.0/docs) | [Examples @ v0.8.0](https://github.com/shipwright-io/build/tree/v0.8.0/samples) |
| [v0.7.0](https://github.com/shipwright-io/build/releases/tag/v0.7.0) | [Docs @ v0.7.0](https://github.com/shipwright-io/build/tree/v0.7.0/docs) | [Examples @ v0.7.0](https://github.com/shipwright-io/build/tree/v0.7.0/samples) |
| [v0.6.0](https://github.com/shipwright-io/build/releases/tag/v0.6.0) | [Docs @ v0.6.0](https://github.com/shipwright-io/build/tree/v0.6.0/docs) | [Examples @ v0.6.0](https://github.com/shipwright-io/build/tree/v0.6.0/samples) |
| [v0.5.1](https://github.com/shipwright-io/build/releases/tag/v0.5.1) | [Docs @ v0.5.1](https://github.com/shipwright-io/build/tree/v0.5.1/docs) | [Examples @ v0.5.1](https://github.com/shipwright-io/build/tree/v0.5.1/samples) |
| [v0.5.0](https://github.com/shipwright-io/build/releases/tag/v0.5.0) | [Docs @ v0.5.0](https://github.com/shipwright-io/build/tree/v0.5.0/docs) | [Examples @ v0.5.0](https://github.com/shipwright-io/build/tree/v0.5.0/samples) |
| [v0.4.0](https://github.com/shipwright-io/build/releases/tag/v0.4.0) | [Docs @ v0.4.0](https://github.com/shipwright-io/build/tree/v0.4.0/docs) | [Examples @ v0.4.0](https://github.com/shipwright-io/build/tree/v0.4.0/samples) |
| [v0.3.0](https://github.com/shipwright-io/build/releases/tag/v0.3.0) | [Docs @ v0.3.0](https://github.com/shipwright-io/build/tree/v0.3.0/docs) | [Examples @ v0.3.0](https://github.com/shipwright-io/build/tree/v0.3.0/samples) |
| [v0.2.0](https://github.com/shipwright-io/build/releases/tag/v0.2.0) | [Docs @ v0.2.0](https://github.com/shipwright-io/build/tree/v0.2.0/docs) | [Examples @ v0.2.0](https://github.com/shipwright-io/build/tree/v0.2.0/samples) |
| [v0.1.1](https://github.com/shipwright-io/build/releases/tag/v0.1.1) | [Docs @ v0.1.1](https://github.com/shipwright-io/build/tree/v0.1.1/docs) | [Examples @ v0.1.1](https://github.com/shipwright-io/build/tree/v0.1.1/samples) |
| [v0.1.0](https://github.com/shipwright-io/build/releases/tag/v0.1.0) | [Docs @ v0.1.0](https://github.com/shipwright-io/build/tree/v0.1.0/docs) | [Examples @ v0.1.0](https://github.com/shipwright-io/build/tree/v0.1.0/samples) |

### Dependencies

| Dependency                           | Supported versions           |
|--------------------------------------|------------------------------|
| [Kubernetes](https://kubernetes.io/) | v1.34.\*, v1.35.\*, v1.36.\*, v1.37.\* |
| [Tekton](https://tekton.dev)         | v1.9.\*, v1.12.\*, v1.15.\*, v1.18.\* |

### Platform support

We are building container images of the Shipwright Build controller for all platforms supported by the base image that we are using which is [registry.access.redhat.com/ubi10/ubi-minimal](https://catalog.redhat.com/software/containers/ubi10/ubi-minimal/66f1504a379b9c2cf23e145c). Those are:

- linux/amd64
- linux/arm64
- linux/ppc64le
- linux/s390x

All these platforms are also supported by our Tekton Pipelines dependency. Our own tests as part of our CI pipeline are all only running on and testing the linux/amd64 platform.

Our sample build strategies are all functional on linux/amd64. Their support on other platforms relies on the tools being used there to be available for other platforms. For detailed information, please see [Available ClusterBuildStrategies](docs/buildstrategies.md#available-clusterbuildstrategies).

## Want to get involved?

### Community meetings

We host weekly meetings for users, contributors, maintainers and anyone interested in the project. The weekly meetings take place on Mondays at 1pm UTC.

- [Agenda](https://docs.google.com/document/d/10tDPl_t2-7NcxmI1Iy50dIGPIRIdIUh8v6qp1iH3wLc/edit?usp=sharing)
- [Shipwright Public Calendar](https://zoom-lfx.platform.linuxfoundation.org/meetings/shipwright)

_Note:_ To have a calendar invite, you can self-register via the Public Calendar meetings.

### Want to contribute

We are so excited to have you!

- See [CONTRIBUTING.md](https://github.com/shipwright-io/.github/blob/main/CONTRIBUTING.md) for an overview of our processes.
- This community has a [Code of Conduct](https://github.com/shipwright-io/.github/blob/main/CODE_OF_CONDUCT.md), please make sure to follow it.
- See [DEVELOPMENT.md](DEVELOPMENT.md) for how to get started.
- See [HACK.md](HACK.md) for how to build, test & run
  (advanced reading material).
- Look at our
  [good first issues](https://github.com/shipwright-io/build/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22)
  and our
  [help wanted issues](https://github.com/shipwright-io/build/issues?q=is%3Aissue+is%3Aopen+label%3A%22help+wanted%22).
- Contact us:
  - Kubernetes Slack: [#shipwright](https://kubernetes.slack.com/messages/shipwright).
  - Users can discuss help, feature requests, or potential bugs at [shipwright-users Mailing List](https://lists.cncf.io/g/shipwright-users/messages).
  Click [here](https://lists.cncf.io/g/shipwright-users/join) to join.
  - Contributors can discuss active development topics at [shipwright-dev Mailing List](https://lists.cncf.io/g/shipwright-dev/messages).
  Click [here](https://lists.cncf.io/g/shipwright-dev/join) to join.

---

Shipwright is a [Cloud Native Computing Foundation (CNCF) Sandbox project](https://www.cncf.io/sandbox-projects/).
