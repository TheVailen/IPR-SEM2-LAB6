# User Registry App

Приложение для лабораторной работы №6. В этом каталоге находятся только frontend и backend, а PostgreSQL вынесен в отдельный каталог `../user-registry-infra`.

## Что здесь лежит

- `backend/` — Go API, читает `DATABASE_URL` из окружения
- `frontend/` — React + Nginx
- `k8s/kustomization/` — base + overlays для Kubernetes
- `k8s/helm/user-registry-app/` — Helm chart приложения

## Контракт с инфраструктурой

Backend ожидает переменную:

```text
DATABASE_URL=postgres://<user>:<password>@<host>:5432/<db>?sslmode=disable
```

Для `dev` используется короткий DNS внутри namespace:

```text
postgres://app_user:devpassword@postgres-0.postgres:5432/support_bot?sslmode=disable
```

Для `prod` показан меж-namespace контракт через FQDN:

```text
postgres://app_user:prodpassword@postgres-0.postgres.user-registry-data.svc.cluster.local:5432/support_bot?sslmode=disable
```

## Kustomize

```bash
kubectl kustomize k8s/kustomization/overlays/dev
kubectl apply -k k8s/kustomization/overlays/dev
```

## Helm

```bash
helm template user-registry-app ./k8s/helm/user-registry-app \
  --namespace user-registry-demo \
  -f ./k8s/helm/user-registry-app/values-dev.yaml

helm upgrade --install user-registry-app ./k8s/helm/user-registry-app \
  --namespace user-registry-demo --create-namespace \
  -f ./k8s/helm/user-registry-app/values-dev.yaml
```
