# Лабораторная работа №6: Kustomize и Helm, разделение приложения и инфраструктуры

## Цель работы

В этой лабораторной работе приложение из предыдущих этапов разделено на две части:

- `examples/user-registry-app` - только frontend/backend и их Kubernetes-описание
- `examples/user-registry-infra` - только PostgreSQL как отдельная инфраструктура

Работа показывает два способа описания ресурсов:

- `Kustomize`: база + overlays `dev` / `prod`
- `Helm`: chart + `values-dev.yaml` / `values-prod.yaml`

## Структура

```text
lab6/
  README.md
  examples/
    user-registry-app/
      backend/
      frontend/
      k8s/
        kustomization/
          base/
          overlays/
            dev/
            prod/
        helm/
          user-registry-app/
    user-registry-infra/
      init.sql
      k8s/
        kustomization/
          base/
          overlays/
            dev/
            prod/
        helm/
          postgres-infra/
```

## Что изменено относительно lab5

В `lab5-kubernetes` приложение разворачивалось обычными YAML-манифестами и не работало с базой данных. В `lab6`:

- backend использует `DATABASE_URL`
- PostgreSQL вынесен в отдельный каталог инфраструктуры
- для приложения добавлены `Kustomize` и `Helm`
- для БД добавлены `StatefulSet`, `Headless Service` и `PVC`

## Сборка образов

```bash
cd examples/user-registry-app/backend
docker build -t user-registry-backend:1.0 .

cd ../frontend
docker build -t user-registry-frontend:1.0 .
```

## Часть A. Инфраструктура PostgreSQL

### Kustomize

```bash
cd examples/user-registry-infra
kubectl apply -k k8s/kustomization/overlays/dev
kubectl get pods,pvc -n user-registry-demo -l app=postgres
```

### Helm

```bash
cd examples/user-registry-infra
helm upgrade --install user-registry-db ./k8s/helm/postgres-infra \
  --namespace user-registry-demo --create-namespace \
  -f ./k8s/helm/postgres-infra/values-dev.yaml
```

### Контракт для приложения

`dev`:

```text
postgres://app_user:devpassword@postgres-0.postgres:5432/support_bot?sslmode=disable
```

`prod`:

```text
postgres://app_user:prodpassword@postgres-0.postgres.user-registry-data.svc.cluster.local:5432/support_bot?sslmode=disable
```

## Часть B. Kustomize для приложения

```bash
cd examples/user-registry-app
kubectl kustomize k8s/kustomization/overlays/dev
kubectl apply -k k8s/kustomization/overlays/dev
kubectl get all -n user-registry-demo
```

Важно: в `k8s/kustomization` приложения нет манифестов PostgreSQL.

## Часть C. Helm для приложения

```bash
cd examples/user-registry-app
helm template user-registry-app ./k8s/helm/user-registry-app \
  --namespace user-registry-demo \
  -f ./k8s/helm/user-registry-app/values-dev.yaml

helm upgrade --install user-registry-app ./k8s/helm/user-registry-app \
  --namespace user-registry-demo --create-namespace \
  -f ./k8s/helm/user-registry-app/values-dev.yaml
```

## Проверка

- backend health: `kubectl port-forward svc/backend 8080:8080 -n user-registry-demo`
- frontend: `kubectl port-forward svc/frontend 8081:80 -n user-registry-demo`
- PostgreSQL PVC: `kubectl get pvc -n user-registry-demo`