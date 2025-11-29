# Spécifications des Règles - Belote et Coinche

## Table des matières
1. [Règles générales](#règles-générales)
2. [Déroulement d'une partie](#déroulement-dune-partie)
3. [Phase d'enchères (Belote classique)](#phase-denchères-belote-classique)
4. [Phase d'enchères (Coinche)](#phase-denchères-coinche)
5. [Annonces](#annonces)
6. [Phase de jeu](#phase-de-jeu)
7. [Calcul des points](#calcul-des-points)
8. [Fin de partie](#fin-de-partie)
9. [Variantes](#variantes)
10. [Gestion des edge cases](#gestion-des-edge-cases)

---

## Règles générales

### Configuration de base
- **Joueurs** : 4 joueurs organisés en 2 équipes de 2 (Nord/Sud vs Est/Ouest)
- **Jeu de cartes** : 32 cartes (7, 8, 9, 10, Valet, Dame, Roi, As) × 4 couleurs (♠️ ♥️ ♦️ ♣️)
- **Objectif** : Atteindre un score cible (généralement 501, 1000 ou 1501 points selon la variante)

### Organisation des équipes
```
        Nord (Joueur 2)
              |
Ouest ----+----+---- Est
(Joueur 3)|    |   (Joueur 4)
          Sud (Joueur 1)
```
- Nord/Sud = Équipe 1
- Est/Ouest = Équipe 2

---

## Déroulement d'une partie

### 1. Distribution des cartes

#### Premier tour
- Le donneur est tiré au sort pour la première donne
- Distribution : 3 cartes à chaque joueur, puis 2 cartes, puis encore 3 cartes (mode 3-2-3)
- **Variante** : Distribution 2-3-3 ou 3-3-2 (à spécifier dans les paramètres de partie)
- Une carte est retournée face visible (la "retourne") pour la phase d'enchères en Belote classique
- **Rotation** : Le donneur change dans le sens horaire à chaque manche

#### Edge case - Distribution interrompue
- Si la distribution est interrompue avant sa finalisation :
  - **Avant toute carte distribuée** : Reprendre la distribution normalement
  - **Après distribution partielle** : Annuler la manche, redistribuer avec le même donneur
  - Les cartes déjà vues sont journalisées pour la sécurité

---

## Phase d'enchères (Belote classique)

### Tour 1 : Proposition sur la retourne

Le joueur à droite du donneur parle en premier, puis tour de table dans le sens horaire.

#### Options disponibles
1. **"Je prends"** : Accepter la couleur de la retourne comme atout
2. **"Passe"** : Refuser

#### Règles
- Si un joueur prend, la couleur de la retourne devient atout
- Le preneur devient le "preneur" (déclarant)
- La retourne est donnée au donneur qui l'ajoute à sa main
- Si tous passent, on passe au Tour 2

### Tour 2 : Proposition libre

Si tous ont passé au Tour 1, second tour d'enchères.

#### Options disponibles
1. **"Je prends à [couleur]"** : Choisir une couleur d'atout (différente de la retourne)
2. **"Passe"**

#### Règles
- La couleur choisie ne peut pas être celle de la retourne
- Si tous passent au Tour 2, la donne est annulée et redistribuée par le joueur suivant

### Cas particulier : "Coinchette" en Belote classique
Certaines variantes permettent de "coincher" en Belote classique :
- Un adversaire peut "coincher" pour doubler les points
- Le partenaire du coincheur peut "surcoincher" pour quadrupler
- **Paramètre** : `allowCoincheInBelote` (boolean, default: false)

---

## Phase d'enchères (Coinche)

### Principe général
Système d'enchères par paliers, sans carte retournée.

### Enchères possibles

#### Types d'enchères
1. **Enchère de couleur** : 80, 90, 100, 110, 120, 130, 140, 150, 160 (+ paliers de 10 jusqu'à 250+)
   - Associée à une couleur d'atout (♠️ ♥️ ♦️ ♣️)
   
2. **Sans-Atout (SA)** : Mêmes paliers, valeur supérieure à atout à points égaux

3. **Tout-Atout (TA)** : Mêmes paliers, valeur supérieure à SA à points égaux

4. **Capot** : Engagement à faire tous les plis (250 points + bonus)

5. **Générale** : Engagement à faire tous les plis avec obligation que le déclarant fasse le premier pli
   - Valeur : 500 points (à spécifier selon variante)

#### Actions possibles
- **Enchérir** : Proposer un contrat supérieur au précédent
- **Passer** : Ne pas enchérir (peut enchérir à nouveau si les autres relancent)
- **Coincher** : Doubler les points du contrat adverse (uniquement les adversaires)
- **Surcoincher** : Quadrupler les points si un partenaire a été coinché

### Règles de progression
- Chaque nouvelle enchère doit être strictement supérieure à la précédente
- Hiérarchie à valeur égale : Couleur < Sans-Atout < Tout-Atout < Capot < Générale
- Une fois coinché, l'équipe coinchée peut :
  - Surcoincher
  - Relancer avec une enchère supérieure (annule la coinche)
  - Passer et accepter le contrat coinché

### Fin des enchères
- Les enchères se terminent quand 3 joueurs consécutifs passent après une enchère valide
- L'équipe du dernier enchérisseur doit réaliser le contrat

### Edge case - Tous passent d'entrée
- Si les 4 joueurs passent sans aucune enchère :
  - La donne est annulée
  - Redistribution par le joueur suivant
  - **Variante** : "Belote aux enchères" - forcer une enchère minimale de 80

---

## Annonces

### Types d'annonces

#### 1. Belote-Rebelote
- **Condition** : Posséder le Roi ET la Dame d'atout
- **Moment** : Annoncée lors de la pose de la première carte (Roi ou Dame), confirmée lors de la pose de la seconde
- **Valeur** : 20 points
- **Règle** : Doit être annoncée verbalement/visuellement "Belote" puis "Rebelote"
- **Non cumulable** : Si oubliée avant la fin du pli, elle est perdue

#### 2. Annonces de combinaisons (Tierces, Cinquantes, Carrés)

##### Tierces et suites
- **Tierce** : 3 cartes consécutives de la même couleur = 20 points
- **Cinquante (Quarte)** : 4 cartes consécutives = 50 points
- **Cent** : 5 cartes consécutives ou plus = 100 points

##### Ordre des cartes pour les suites
- **À l'atout** : 7, 8, 9, J, Q, K, 10, A
- **Hors atout** : 7, 8, 9, 10, J, Q, K, A

**Remarque importante** : Le 10 d'atout se place entre le Roi et l'As pour les suites

##### Carrés
- **Carré de Valets** : 200 points
- **Carré de 9** : 150 points
- **Carré d'As, 10, Rois, Dames** : 100 points
- **Carré de 8 et 7** : Non comptabilisés (0 points)

### Règles de déclaration des annonces

#### Moment de déclaration
1. Les annonces sont déclarées **avant le premier pli**, dans l'ordre :
   - Le joueur à droite du donneur annonce en premier
   - Tour de table dans le sens horaire

2. Chaque joueur annonce :
   - La valeur de sa meilleure combinaison (sans dévoiler les cartes)
   - Type : "Tierce", "Cinquante", "Carré de...", etc.

#### Règles de comparaison

##### Pour les suites (Tierces, Cinquante, Cent)
1. **Priorité 1** : La suite la plus longue l'emporte
2. **Priorité 2** : À longueur égale, la suite avec la carte la plus haute l'emporte
3. **Priorité 3** : À hauteur égale, la suite à l'atout l'emporte
4. **Priorité 4** : Si égalité totale, l'équipe qui parle en premier l'emporte

##### Pour les carrés
- Le carré de plus haute valeur l'emporte (voir barème ci-dessus)
- Les carrés ne se comparent pas avec les suites

#### Système de validation
1. Chaque joueur annonce sa meilleure combinaison
2. Comparaison des annonces entre tous les joueurs
3. **Règle de l'équipe** : Seule l'équipe ayant la meilleure annonce marque ses points
4. L'équipe gagnante doit montrer la combinaison gagnante
5. Une fois validée, l'équipe peut compter **toutes** ses autres annonces valides

#### Exemple de séquence d'annonces
```
Joueur 1 (Est) : "Cinquante"
Joueur 2 (Sud) : "Tierce"
Joueur 3 (Ouest) : "Cinquante au Roi"
Joueur 4 (Nord) : "Rien"

→ Comparaison : Est vs Ouest (tous deux Cinquante)
→ Question : "À quelle hauteur ?" 
   Est : "Au 10"
   Ouest : "Au Roi"
→ Ouest gagne, l'équipe Est/Ouest compte toutes ses annonces
```

### Edge cases - Annonces

#### Annonce oubliée
- **Belote-Rebelote** : Si non annoncée lors de la pose de la première carte (R ou D), elle est définitivement perdue
- **Combinaisons** : Si non déclarées avant le premier pli, elles sont perdues
- **Log** : L'application doit enregistrer l'horodatage des annonces pour arbitrage

#### Annonce erronée
- Si un joueur déclare une annonce qu'il ne possède pas (bluff ou erreur) :
  - **Détection en cours de jeu** : Pénalité de 50 points (paramétrable)
  - **Détection en fin de manche** : Annonce annulée, points retirés
  - **Variante stricte** : Capot automatique pour l'équipe adverse

#### Reconnexion pendant les annonces
- **Avant sa déclaration** : Le joueur peut déclarer normalement à son tour
- **Pendant sa déclaration** : Timer en pause, reprise à la reconnexion (délai max : 2 minutes)
- **Après sa déclaration** : Aucune modification possible

---

## Phase de jeu

### Ordre de jeu
1. Le joueur à droite du donneur joue en premier
2. Les autres joueurs jouent dans le sens horaire
3. Le gagnant du pli joue en premier au pli suivant

### Obligations de jeu

#### Cas général (carte non-atout demandée)
1. **Fournir la couleur demandée** si possible
2. Si impossible :
   - **Couper** (jouer atout) si le partenaire ne maîtrise pas le pli
   - **Sous-couper** possible si pas d'atout plus fort
   - **Pisser** (défausser une autre couleur) si pas d'atout ou si le partenaire maîtrise

#### Cas de l'atout demandé
1. **Fournir un atout**
2. **Monter** (jouer un atout supérieur) si possible
3. Si impossible de monter :
   - Jouer un atout inférieur (sous-couper)
4. Si aucun atout : pisser

#### Cas spécial : Partenaire maître
- Si le partenaire est maître du pli (a joué la plus forte carte jusqu'ici) :
  - **Obligation de fournir la couleur** si possible
  - **Pas d'obligation de couper** si on n'a pas la couleur
  - Peut pisser librement

### Valeurs des cartes

#### Atout
| Carte | Valeur | Ordre |
|-------|--------|-------|
| Valet | 20     | 1 (plus fort) |
| 9     | 14     | 2     |
| As    | 11     | 3     |
| 10    | 10     | 4     |
| Roi   | 4      | 5     |
| Dame  | 3      | 6     |
| 8     | 0      | 7     |
| 7     | 0      | 8     |

#### Non-atout
| Carte | Valeur | Ordre |
|-------|--------|-------|
| As    | 11     | 1 (plus fort) |
| 10    | 10     | 2     |
| Roi   | 4      | 3     |
| Dame  | 3      | 4     |
| Valet | 2      | 5     |
| 9     | 0      | 6     |
| 8     | 0      | 7     |
| 7     | 0      | 8     |

#### Sans-Atout (SA)
Toutes les couleurs suivent l'ordre non-atout (pas d'atout).

#### Tout-Atout (TA)
Toutes les couleurs suivent l'ordre atout.

### Dix de der
- **Règle** : L'équipe qui remporte le dernier pli gagne 10 points supplémentaires
- **Exception** : Pas de "dix de der" en cas de capot (intégré dans le bonus de capot)

---

## Calcul des points

### Points de base

#### Total des points en jeu (avec atout)
- Cartes : 152 points
- Belote-Rebelote : 20 points (si applicable)
- Dix de der : 10 points
- **Total** : 162 points (+ annonces)

### Contrat réussi ou chuté

#### Belote classique
L'équipe preneuse doit réaliser au minimum **82 points** (majorité stricte avec le dix de der).

**Si contrat réussi** :
- Équipe preneuse : Totalité de ses points (cartes + annonces + belote + dix de der)
- Équipe défense : Totalité de ses points

**Si contrat chuté** :
- Équipe preneuse : 0 point (perd tout, y compris annonces)
- Équipe défense : 162 points + toutes les annonces des deux équipes

#### Coinche
L'équipe preneuse doit réaliser **au minimum le montant de son contrat**.

**Si contrat réussi** :
- Équipe preneuse : Montant du contrat + annonces + (points de cartes si supérieurs au contrat)*
- Équipe défense : Ses points de cartes + ses annonces

*Selon variante : certains modes ne comptent que le contrat, d'autres additionnent.

**Si contrat chuté** :
- Équipe preneuse : 0 point
- Équipe défense : Montant du contrat + 162 points + toutes les annonces

**Avec coinche** :
- Tous les points sont multipliés par 2

**Avec surcoinche** :
- Tous les points sont multipliés par 4

### Bonus spéciaux

#### Capot (tous les plis)
- **Belote classique** : 
  - +90 points bonus (soit 252 points au total : 162 + 90)
  - Annulé si le capot était annoncé et échoué
  
- **Coinche avec capot annoncé réussi** :
  - 250 points + annonces (+ multiplicateurs coinche/surcoinche)
  
- **Coinche avec capot annoncé échoué** :
  - 250 points + 162 pour l'équipe adverse

#### Générale (tous les plis + premier pli obligatoire par le déclarant)
- **Réussie** : 500 points (+ annonces si variante l'autorise)
- **Échouée** : 500 + 162 points pour l'adversaire

### Cas particuliers

#### Belote classique : Litige
Si l'équipe preneuse fait exactement 81 points :
- **Variante 1** : Contrat chuté (défaut)
- **Variante 2** : Match nul, les points sont "en attente" et attribués au vainqueur de la manche suivante
- **Paramètre** : `tiebreakRule` : "defenderWins" | "pointsDeferred"

#### Coinche : Points de cartes vs Contrat
**Paramètre** : `coinchePointsMode`
- **Mode "contrat seul"** : Seul le montant du contrat est compté (+ annonces)
- **Mode "cumul"** : Contrat + points de cartes excédentaires

---

## Fin de partie

### Condition de victoire
- La première équipe à atteindre ou dépasser le score cible gagne
- **Scores cibles courants** : 501, 1000, 1501 points

### Cas d'égalité
Si les deux équipes dépassent le score cible simultanément :
1. **Défaut** : L'équipe avec le score le plus élevé gagne
2. **Variante** : Manche supplémentaire jusqu'à départage
- **Paramètre** : `tiebreakMode` : "highestScore" | "extraRound"

### Partie en plusieurs manches
- Chaque manche est jouée jusqu'à son terme (8 plis)
- Les scores sont cumulés entre les manches
- L'historique des manches est conservé pour consultation

---

## Variantes

### Variante 1 : Belote contrée
- Identique à la Belote classique
- Ajout de la possibilité de "contrer" (coincher) après la prise
- Multiplicateur ×2 (contré) ou ×4 (surcontré)

### Variante 2 : Belote coinchée (différente de la Coinche)
- Système d'enchères par paliers mais avec carte retournée
- Hybride entre Belote classique et Coinche

### Variante 3 : Coinche moderne
- Sans annonces (tierces, carrés) - uniquement belote-rebelote
- Jeu plus rapide et stratégique
- **Paramètre** : `allowAnnouncements` : boolean

### Variante 4 : Belote découverte
- Toutes les cartes sont visibles par tous les joueurs
- Mode entraînement ou fun
- **Paramètre** : `openHands` : boolean

### Variante 5 : Coinche à 3 joueurs (mort)
- 1 joueur seul contre une équipe de 2
- Distribution : le joueur seul reçoit 12 cartes, les autres 10 chacun
- Rare, complexe

### Paramètres configurables

```json
{
  "gameMode": "belote" | "coinche",
  "targetScore": 501 | 1000 | 1501,
  "distributionPattern": "3-2-3" | "2-3-3" | "3-3-2",
  "allowCoincheInBelote": false,
  "allowAnnouncements": true,
  "tiebreakRule": "defenderWins" | "pointsDeferred",
  "tiebreakMode": "highestScore" | "extraRound",
  "coinchePointsMode": "contractOnly" | "cumulative",
  "openHands": false,
  "falseAnnouncementPenalty": 50,
  "reconnectionTimeout": 120
}
```

---

## Gestion des edge cases

### 1. Déconnexion / Reconnexion

#### Pendant la distribution
- **État** : Distribution interrompue
- **Action** : 
  - Annuler la distribution en cours
  - Attendre la reconnexion (timeout : 2 minutes par défaut)
  - Redistribuer avec le même donneur si reconnexion réussie
  - Remplacer par un bot ou déclarer forfait si timeout écoulé

#### Pendant les enchères
- **État** : Tour d'enchère en attente
- **Action** :
  - Pause du timer d'enchère
  - Attendre reconnexion (timeout : 2 minutes)
  - Si reconnexion : reprendre le tour d'enchère avec timer réinitialisé
  - Si timeout : passe automatique

#### Pendant les annonces
- **État** : Tour d'annonce en attente
- **Action** :
  - Similaire aux enchères
  - Si timeout : "Rien" automatique (pas d'annonce)

#### Pendant le jeu (pli en cours)
- **État** : Attente de la carte du joueur déconnecté
- **Action** :
  - Pause du timer
  - Attendre reconnexion (timeout : 2 minutes)
  - Si reconnexion : reprendre le jeu normalement
  - Si timeout : carte jouée automatiquement (carte la plus faible légale)

#### Recommandation technique
- **État persisté** : 
  - Main de chaque joueur
  - État des enchères
  - Plis joués
  - Annonces déclarées
  - Score
  - Position du donneur
- **Synchronisation** : Renvoyer l'état complet au joueur reconnecté
- **Log d'audit** : Historique complet des actions pour prévenir la triche

### 2. Timers et timeout

#### Timer par action
- **Enchère** : 30 secondes (paramétrable)
- **Annonce** : 20 secondes
- **Jouer une carte** : 30 secondes

#### Action par défaut au timeout
- **Enchère** : Passe
- **Annonce** : Rien
- **Carte** : Carte légale la plus faible

#### Extension de timer
- **Paramètre** : `allowTimeExtension` : boolean
- Si activé : 1 extension de 30 secondes par manche (bouton "Temps supplémentaire")

### 3. Abandon / Forfait

#### Abandon volontaire
- **En cours de manche** :
  - La manche en cours est perdue pour l'équipe du joueur ayant abandonné
  - L'équipe adverse marque 162 points + annonces + bonus capot (si applicable)
  - **Variante** : Pénalité supplémentaire de 100 points

- **Avant le début d'une manche** :
  - Partie annulée si moins de 5 manches jouées
  - Victoire par forfait pour l'équipe adverse sinon

#### Abandon automatique (déconnexions répétées)
- **Seuil** : 3 déconnexions dans la même partie
- **Action** : Forfait automatique

### 4. Triche / Anomalies détectées

#### Détection d'anomalies
- **Carte jouée illégale** :
  - Vérification côté serveur de la légalité de chaque carte
  - Si illégale : rejet + demande de rejouer
  - Si répétée : pénalité ou exclusion

- **Temps de réponse anormal** :
  - Flag si réponse systématiquement < 1 seconde (bot suspect)
  - Analyse comportementale

- **Communication entre partenaires** :
  - Interdiction de chat en partie classée
  - Détection de patterns suspects (tempo identique, etc.)

#### Actions correctives
1. **Avertissement** : Premier incident
2. **Pénalité de points** : -100 points
3. **Exclusion de la partie** : Forfait
4. **Ban temporaire/permanent** : Selon gravité

### 5. Erreurs de calcul de score

#### Validation des scores
- **Double calcul** : Serveur + vérification client
- **Historique immuable** : Chaque calcul est enregistré avec sa justification
- **Contestation** : 
  - Possibilité de demander un recalcul dans les 24h
  - Examen manuel par un arbitre si nécessaire

#### En cas d'erreur avérée
- **Correction rétroactive** : Le score est corrigé
- **Notification** : Tous les joueurs sont informés
- **Compensation** : Si la partie est terminée, possibilité de rejeu

### 6. Synchronisation multi-device

#### Connexion simultanée
- **Autorisé** : Un joueur peut être connecté sur plusieurs appareils
- **Gestion** : 
  - Synchronisation en temps réel de l'état du jeu
  - Si action effectuée sur un device, les autres sont notifiés
  - Prévention des actions multiples simultanées (verrouillage)

#### Conflit d'action
- **Cas** : Deux devices envoient une action différente simultanément
- **Résolution** : Ordre chronologique serveur (timestamp), la première est prise en compte

### 7. Parties privées vs publiques

#### Partie privée
- **Accès** : Par invitation (code unique)
- **Paramètres** : Personnalisables par l'hôte
- **Variantes** : Toutes autorisées
- **Classement** : Ne compte pas pour le ranking (sauf option)

#### Partie publique
- **Accès** : Matchmaking automatique
- **Paramètres** : Standard (configuration par défaut)
- **Classement** : Comptabilisé dans le ranking
- **Anti-triche** : Surveillance renforcée

### 8. Spectateurs

#### Mode spectateur
- **Autorisé** : En partie privée (si l'hôte l'autorise)
- **Vue** : 
  - **Transparent** : Toutes les cartes visibles (mode replay)
  - **Vision d'un joueur** : Vue d'un seul joueur
- **Interaction** : Aucune (pas de chat avec les joueurs)

#### Reconnexion en tant que spectateur
- Si un joueur abandonne, possibilité de rester en spectateur

### 9. Annulation de partie

#### Conditions d'annulation
- **Avant le premier pli** : Possible si accord unanime
- **Après le premier pli** : Impossible sauf bug avéré
- **Bug technique** : 
  - Détection automatique (ex: cartes dupliquées, état incohérent)
  - Annulation + redistribution

#### Procédure
1. Demande d'annulation par un joueur
2. Vote des 3 autres joueurs (majorité requise : 3/4 ou unanimité selon paramètre)
3. Si acceptée : partie annulée, aucun point comptabilisé

### 10. Migration de serveur / Maintenance

#### Maintenance programmée
- **Notification** : 24h à l'avance
- **Parties en cours** :
  - Interdiction de nouvelles parties 10 minutes avant maintenance
  - Parties en cours : sauvegarde automatique de l'état
  - Reprise automatique après maintenance

#### Crash serveur
- **Sauvegarde** : État sauvegardé toutes les 30 secondes
- **Récupération** : 
  - Rechargement de l'état au dernier point de sauvegarde
  - Notification aux joueurs
  - Possibilité de reprendre ou d'annuler

### 11. Cas limites de règles

#### Tous les joueurs n'ont que de l'atout
- **Rare mais possible** : Les règles normales s'appliquent
- **Montée obligatoire** : Toujours en vigueur

#### Distribution anormale (ex: un joueur n'a aucun atout)
- **Valide** : C'est un risque du jeu
- **Pas de redistribution** sauf si :
  - Main complètement vide (bug technique)
  - Même carte apparaît deux fois (bug)

#### Égalité parfaite d'annonces
- **Cas** : Deux équipes ont exactement la même annonce (même suite, même hauteur)
- **Résolution** : 
  1. Priorité à l'atout
  2. Si les deux à l'atout ou hors atout : priorité à l'équipe qui parle en premier (ordre de parole)

#### Belote-Rebelote avec Dame jouée en dernier pli
- **Valide** : Les 20 points comptent si annoncée correctement
- **Affichage** : "Rebelote" doit s'afficher même sur le dernier pli

#### Capot involontaire
- **Coinche** : Si une équipe fait capot sans l'avoir annoncé :
  - Elle marque ses points normalement (contrat + 162)
  - Pas de bonus capot spécifique (sauf variante)
- **Paramètre** : `implicitCapotBonus` : boolean

### 12. Interface et UX

#### Clarté des actions possibles
- **Mise en évidence** : 
  - Cartes jouables en vert
  - Cartes illégales en gris/désactivées
- **Confirmation** : 
  - Pour les actions irréversibles (coinche, enchère haute)
  - Paramètre : `confirmActions` : boolean

#### Undo (annuler)
- **Autorisé** : Avant validation définitive (avant que les autres joueurs ne voient la carte)
- **Interdit** : Une fois la carte révélée aux autres
- **Exception** : Misclick évident détecté (< 0.5s entre sélection et validation) - demande d'undo possible

#### Historique de la partie
- **Accessible** : Historique de tous les plis
- **Consultation** : 
  - Pendant la partie (plis terminés uniquement)
  - Après la partie (tous les plis + enchères + annonces)
- **Export** : Possibilité d'exporter en JSON pour analyse

---

## Résumé des paramètres configurables

| Paramètre | Type | Valeurs | Défaut | Description |
|-----------|------|---------|--------|-------------|
| `gameMode` | string | "belote", "coinche" | "coinche" | Mode de jeu |
| `targetScore` | number | 501, 1000, 1501 | 1000 | Score à atteindre pour gagner |
| `distributionPattern` | string | "3-2-3", "2-3-3", "3-3-2" | "3-2-3" | Ordre de distribution |
| `allowCoincheInBelote` | boolean | true, false | false | Autoriser la coinche en Belote classique |
| `allowAnnouncements` | boolean | true, false | true | Autoriser les annonces (tierces, carrés) |
| `tiebreakRule` | string | "defenderWins", "pointsDeferred" | "defenderWins" | Règle en cas de 81 points pour le preneur |
| `tiebreakMode` | string | "highestScore", "extraRound" | "highestScore" | Départage en fin de partie |
| `coinchePointsMode` | string | "contractOnly", "cumulative" | "contractOnly" | Comptage des points en coinche |
| `openHands` | boolean | true, false | false | Cartes visibles par tous |
| `falseAnnouncementPenalty` | number | 0-200 | 50 | Pénalité pour annonce erronée |
| `reconnectionTimeout` | number | 30-300 | 120 | Délai de reconnexion (secondes) |
| `bidTimeout` | number | 10-60 | 30 | Temps pour enchérir (secondes) |
| `announceTimeout` | number | 10-60 | 20 | Temps pour annoncer (secondes) |
| `playTimeout` | number | 10-60 | 30 | Temps pour jouer une carte (secondes) |
| `allowTimeExtension` | boolean | true, false | true | Autoriser extension de temps |
| `abandonPenalty` | number | 0-500 | 100 | Pénalité pour abandon |
| `implicitCapotBonus` | boolean | true, false | false | Bonus pour capot non annoncé |
| `confirmActions` | boolean | true, false | true | Demander confirmation des actions |
| `allowSpectators` | boolean | true, false | true | Autoriser les spectateurs (partie privée) |
| `cancelVoteRequired` | string | "majority", "unanimous" | "unanimous" | Votes requis pour annuler |

---

## Glossaire

- **Atout** : Couleur dominante pour la manche
- **Capot** : Réaliser les 8 plis
- **Coinche/Coincher** : Doubler les points du contrat adverse
- **Contrat** : Engagement de points à réaliser
- **Couper** : Jouer un atout quand on n'a pas la couleur demandée
- **Dix de der** : 10 points bonus pour le dernier pli
- **Donneur** : Joueur qui distribue les cartes
- **Litige** : Égalité (81 points chacun)
- **Maître** : Joueur ayant joué la carte la plus forte du pli en cours
- **Monter** : Jouer un atout supérieur à celui déjà joué
- **Pisser** : Défausser une carte hors atout quand on ne peut ni fournir ni couper
- **Pli** : Ensemble de 4 cartes jouées (un tour)
- **Preneur** : Joueur/équipe qui a pris le contrat
- **Retourne** : Carte face visible en Belote classique
- **Sans-Atout (SA)** : Contrat sans couleur d'atout
- **Sous-couper** : Jouer un atout inférieur (quand impossible de monter)
- **Surcoinche/Surcoincher** : Quadrupler les points après une coinche
- **Tout-Atout (TA)** : Contrat où toutes les couleurs sont atout

---

## Conclusion

Cette spécification couvre l'ensemble des règles de la Belote et de la Coinche, avec leurs variantes et la gestion des cas limites. Elle doit servir de référence pour :

1. **Le développement** : Logique métier et règles du jeu
2. **Les tests** : Cas nominaux et edge cases à vérifier
3. **La documentation utilisateur** : Règles présentées aux joueurs
4. **L'arbitrage** : Résolution de litiges

**Note importante** : Cette spécification doit être considérée comme évolutive. Des ajustements peuvent être nécessaires suite aux retours utilisateurs et aux tests en conditions réelles.
