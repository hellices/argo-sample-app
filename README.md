# argo-sample-app

Demo app for the Argo pipeline on AKS (`aks-argo-test`).

Push to `main` → GitHub webhook → Argo Events → Argo Workflows (`az acr build` + GitOps tag bump in
[argo-sample-gitops](https://github.com/hellices/argo-sample-gitops)) → Argo CD sync → Argo Rollouts canary via
Application Gateway for Containers.
