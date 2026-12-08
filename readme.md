# Enrollment Service — CampusConnect

Microservice de gestion des inscriptions aux cours (`enrollment_db`), développé en **Go (Gin + GORM)** selon les principes **SOLID** et les patrons de conception (**Facade**, **Strategy**, **State**, **Repository**, **Adapter + Circuit Breaker**).

---

## 1. Paramètres techniques

* **Langage :** Go 1.22+
* **Port HTTP :** `8004`
* **Nom Eureka :** `enrollment-service`
* **Base de données PostgreSQL :** `enrollment_db` (port hôte `5436` / port Docker `5432`)
* **Routes API Gateway :** `/api/enrollments/**` et `/enrollments/**`
* **Topics Kafka :**
  * Consomme : `payment.completed` (idempotence garantie via la table `processed_events`)
  * Publie : `enrollment.created`, `enrollment.confirmed`

---

## 2. Installation des dépendances et compilation

Pour télécharger les dépendances du module Go, on exécute :

```bash
go mod tidy
```

Pour compiler le binaire du service en local, on utilise la commande :

```bash
go build -o enrollment-service ./cmd/api
```

---

## 3. Démarrage du service

### En local (mode développement)

Pour démarrer le serveur HTTP et le consommateur Kafka en local, on lance :

```bash
go run ./cmd/api/main.go
```

### Avec Docker Compose

Pour construire l'image et démarrer le conteneur avec sa base PostgreSQL sur le réseau `campus-net`, on exécute :

```bash
docker compose up -d --build postgres-enrollment enrollment-service
```

---

## 4. Exécution des tests unitaires et génération du rapport de couverture

Pour lancer l'ensemble des tests unitaires et enregistrer le profil de couverture, on exécute :

```bash
go test -v -coverprofile=coverage.out ./internal/...
```

Pour afficher le pourcentage détaillé de couverture fonction par fonction dans le terminal, on utilise :

```bash
go tool cover -func=coverage.out
```

Pour générer le rapport visuel HTML à joindre au dossier final, on lance :

```bash
go tool cover -html=coverage.out -o rapport_couverture_enrollment.html
```