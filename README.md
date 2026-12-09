# FleetCI

Chaîne CI/CD sécurisée pour une flotte Edge : build multi-architecture, scan, signature et déploiement progressif par vagues avec rollback automatique.

Projet Cloud, ENSPY, 2026-2027 (cours de M. Djob Mvondo). Rendu le 4 janvier 2027.

## Principe

Chaque commit sur `main` déclenche une chaîne automatique :

1. tests unitaires et tests de temps ;
2. build de l'image `edge-agent` pour amd64 et arm64 ;
3. génération du SBOM, scan des vulnérabilités et signature de l'image ;
4. déploiement sur le nœud canari, puis par vagues sur le reste de la flotte ;
5. arrêt du rollout et rollback automatique si une mesure sort du budget (taux d'erreur, latence p99, consommation) ;
6. réconciliation automatique des nœuds qui reviennent après une coupure.

Les nœuds tirent eux mêmes leur état voulu depuis ce dépôt (modèle GitOps) : aucune connexion entrante n'est nécessaire vers un nœud Edge.

## Organisation du dépôt

| Dossier | Contenu | Rôle |
|-|-|-|
| `app/edge-agent/` | Application de démonstration (Go) et ses tests | R2 |
| `.github/workflows/` | Workflows GitHub Actions | R2, R3 |
| `ci/` | Scripts appelés par les workflows | R2, R3 |
| `infra/terraform/` | Machines, réseau, règles de sécurité | R1 |
| `infra/ansible/` | Installation de k3s, Flux et des agents | R1 |
| `fleet/` | État voulu de la flotte : `canary`, `vague-1`, `vague-2` | R4 |
| `controller/` | Contrôleur de vagues (promotion et rollback) | R4 |
| `policies/` | Politiques Kyverno (images signées uniquement) | R3 |
| `observability/` | Prometheus, Grafana, alertes | R5 |
| `experiments/` | Scripts de charge et de panne, données brutes | R5 |
| `docs/` | Architecture, modèle de menace, rapport | Tous |

## Démarrage rapide

> Section à compléter au fil du projet. Objectif final : un redéploiement complet depuis une machine vierge avec une seule commande.

```bash
make deploy    # déploie toute la flotte
make demo      # déroule le scénario de démonstration
make destroy   # supprime tout
```

## Environnement de développement

Le développement se fait sous Linux (WSL2 sous Windows). Outils requis : Go, Docker, kubectl, k3d, GitHub CLI, golangci-lint.

En local, la flotte est simulée avec k3d (un cluster k3s par nœud Edge).

## Équipe

| Rôle | Responsabilité | Membre |
|-|-|-|
| R1 | Infrastructure | à compléter |
| R2 | Intégration continue | à compléter |
| R3 | Sécurité | à compléter |
| R4 | Déploiement progressif | à compléter |
| R5 | Observabilité et mesures | à compléter |

Les règles de contribution sont dans [CONTRIBUTING.md](CONTRIBUTING.md).
