# edge-agent

Responsable : R2

Application de démonstration de FleetCI. Elle simule un service Edge qui produit des mesures de capteur. C'est elle que la chaîne construit, signe, déploie par vagues et fait échouer volontairement pour démontrer le rollback.

Aucune dépendance externe : uniquement la bibliothèque standard de Go.

## Routes (port 8080)

| Route | Rôle |
|-|-|
| `GET /data` | Mesure simulée au format JSON (nœud, version, valeur, horodatage) |
| `GET /healthz` | État du service, utilisé par les sondes Kubernetes |
| `GET /metrics` | Métriques au format Prometheus |

## Métriques

| Métrique | Contenu |
|-|-|
| `app_build_info{version}` | Version qui tourne sur le nœud |
| `http_requests_total{code}` | Requêtes servies par `/data`, par code HTTP |
| `http_request_duration_seconds` | Histogramme de latence de `/data` |

Seule la route `/data` est mesurée. Les sondes `/healthz` et le scraping `/metrics` fausseraient le taux d'erreur et le p99 qui décident du rollback.

## Versions défaillantes

Le mode de défaillance est fixé au build (`--build-arg FAULT=...`) et peut être forcé par la variable `FAULT_MODE`.

| Mode | Effet | Réglage (variable, défaut) |
|-|-|-|
| `erreur` | Une partie des réponses de `/data` renvoie 500 | `FAULT_ERROR_RATE`, 0.3 |
| `lente` | Chaque réponse de `/data` est retardée | `FAULT_DELAY_MS`, 300 |
| `gourmande` | Alloue de la mémoire et occupe un cœur | `FAULT_MEMORY_MB`, 256 |
| `crash` | Le processus s'arrête après un délai | `FAULT_CRASH_AFTER_S`, 30 |

Autres variables : `PORT` (8080), `NODE_NAME` (nom de la machine par défaut).

## Images publiées par la CI

À chaque commit sur `main`, pour amd64 et arm64 :

* `ghcr.io/thevladm/edge-agent:<commit>` : version stable ;
* `ghcr.io/thevladm/edge-agent:<commit>-erreur`, `-lente`, `-gourmande`, `-crash` : versions défaillantes.

## Commandes utiles

```bash
go test -v ./...                     # tests unitaires et test de temps (p99 < 20 ms)
go run .                             # lance l'application en local
FAULT_MODE=lente go run .            # lance une version défaillante
docker build -t edge-agent:local .   # construit l'image pour votre machine
```
