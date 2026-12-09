# Règles de contribution

## Branches

* `main` est protégée : aucun push direct, tout passe par une pull request.
* Une branche par tâche, nommée `<rôle>/<sujet>`, par exemple `r2/build-multiarch` ou `r4/flux-canary`.
* Une pull request est fusionnée après au moins une relecture d'un autre membre.

## Messages de commit

Format : `type: description courte au présent`

| Type | Usage |
|-|-|
| `feat` | nouvelle fonctionnalité |
| `fix` | correction |
| `docs` | documentation |
| `test` | tests |
| `ci` | workflows et scripts de CI |
| `infra` | Terraform, Ansible, k3s |
| `chore` | maintenance |

Exemple : `feat: ajoute la route /healthz à edge-agent`

## Suivi des tâches

* Toutes les tâches sont dans le tableau GitHub Projects du dépôt.
* Une tâche est « terminée » quand son livrable fonctionne, est fusionné dans `main` et est documenté.
* Un blocage est signalé le jour même dans le groupe de l'équipe.

## Conventions communes entre les rôles

Ces noms sont fixés pour que chacun puisse avancer sans attendre les autres. Toute modification se décide en équipe.

| Élément | Convention |
|-|-|
| Image | `ghcr.io/<propriétaire>/edge-agent:<empreinte du commit>` |
| Port de l'application | `8080` |
| Routes | `/data`, `/healthz`, `/metrics` |
| Métrique de version | `app_build_info{version}` |
| Métrique de requêtes | `http_requests_total{code}` |
| Métrique de latence | `http_request_duration_seconds` |
| Étiquette de groupe d'un nœud | `fleetci/groupe` (`canary`, `vague-1`, `vague-2`) |
| Étiquette d'architecture | `fleetci/arch` (`amd64`, `arm64`) |

## Sécurité

* Aucun secret en clair dans le dépôt. Les secrets sont chiffrés avec SOPS et age.
* Les actions GitHub tierces sont épinglées par empreinte de commit complète, jamais par étiquette.
