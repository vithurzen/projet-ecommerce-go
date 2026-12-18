# DarkCart Of Death

Projet e-commerce Go : https://github.com/vithurzen/projet-ecommerce-go

## Lancer le projet

Le fichier `.env` (configuration SMTP) est fourni dans le dépôt MyGES, à placer à la racine du projet.

```
docker compose up --build
```

Le seed (produits, clients, commandes) se lance automatiquement.

## Se connecter en SSH

Interface client :

```
ssh -p 23234 client@localhost
```

Interface administrateur (`admin@ecommerce.local` / `admin1234`) :

```
ssh -p 23234 admin@localhost
```

Clients de test : `nico.lasombre@darkmail.test`, `la.taupe@darkmail.test`, `zero.cool@darkmail.test` / `Client1234!`
