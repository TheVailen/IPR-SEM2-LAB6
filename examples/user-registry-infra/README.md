# User Registry Infra

Каталог инфраструктуры для лабораторной работы №6. Здесь лежит только PostgreSQL и всё, что относится к stateful-контуру.

## Что здесь лежит

- `k8s/helm/postgres-infra/` — Helm chart с `StatefulSet`, `Headless Service`, `PVC`
- `k8s/kustomization/` — Kustomize base + overlays
- `init.sql` — инициализация таблицы `users`

## Контракт для приложения

Приложение должно использовать:

- host: `postgres-0.postgres`
- port: `5432`
- db: `support_bot`
- user/password:
  - `dev`: `app_user` / `devpassword`
  - `prod`: `app_user` / `prodpassword`

Если приложение работает в другом namespace, используйте FQDN:

```text
postgres-0.postgres.user-registry-data.svc.cluster.local
```

## Kustomize

```bash
kubectl apply -k k8s/kustomization/overlays/dev
kubectl get pods,pvc -n user-registry-demo -l app=postgres
```

## Helm

```bash
helm upgrade --install user-registry-db ./k8s/helm/postgres-infra \
  --namespace user-registry-demo --create-namespace \
  -f ./k8s/helm/postgres-infra/values-dev.yaml
```
