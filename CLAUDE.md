# CLAUDE.md — starfleet

Le code commun de la flotte : `audience`, `backup`, `gate`, `notify`, `antiabus`, `mail`,
plus le workflow CI réutilisable (`.github/workflows/app.yml`) que toutes les apps
appellent. Un changement commun se fait ici une fois, au lieu de dix-neuf.
**Dépôt PUBLIC.**

## Où lire
- `README.md` : les paquets, comment une app les utilise, **publier une version**, les règles.

## Commandes
- `export GOTOOLCHAIN=go1.26.8`, puis `make test lint` (lint de la CI :
  `~/.gotmp/gcl212/golangci-lint run ./...`). Deux lint en parallèle échouent.

## Livrer
1. `make test lint`, push sur `main`, CI verte.
2. `git tag vX.Y.Z && git push origin vX.Y.Z`. **Un tag publié ne se déplace jamais** :
   le proxy Go et sum.golang.org ont figé son contenu.
3. Dans chaque app : `go get github.com/floriancazals/starfleet@vX.Y.Z` (et la référence du
   workflow dans son `ci.yml` si `app.yml` a changé). Chaque push d'app la redéploie.
   Ordre habituel : les petites apps d'abord (lease), traiteur, gate et todo en dernier.

## Règles
- **Rien de secret** : ni clé, ni jeton, ni adresse interne en dur. La configuration vient
  de l'app qui importe le paquet.
- Un paquet n'entre ici que s'il est identique d'une app à l'autre.
- `backup` : le `Magic` de chaque app (`TRAIBAK1`, `LEASEBAK1`…) fait partie du format et
  ne change jamais. Aucun chemin réseau dans `backup` : l'envoi passe par
  `backup/expedition` seul.
- `notify` : `Send` envoie du texte brut, `SendHTML` du HTML. `ErrDisabled` n'est jamais
  un succès muet.
- `antiabus.ClientIP` lit `X-Real-Ip` (deux Traefik en chaîne écrasent `X-Forwarded-For`).
- `gate` : changer le format du ticket = starfleet d'abord, puis les apps, puis gate.
- Les chaînes visibles sont en français : jamais `misspell --fix` sans relire le diff.
