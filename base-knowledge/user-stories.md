User Stories Techniques Groupées par Catégorie
1. Authentification et Comptes Utilisateurs
Ces stories couvrent la création de comptes et les connexions sécurisées.

En tant que nouveau joueur, je veux créer un compte avec email, identifiant et mot de passe afin de pouvoir jouer en ligne, avec hachage sécurisé des mots de passe via bcrypt en Go.
En tant que joueur existant, je veux me connecter avec mes identifiants afin d'accéder à mes parties et stats, avec validation JWT pour sessions persistantes.
En tant que joueur pressé, je veux me connecter via Google ou Facebook afin d'éviter de créer un compte manuel, en utilisant OAuth2 handlers en Go.
En tant que joueur soucieux de sécurité, je veux une réinitialisation de mot de passe via email afin de récupérer mon compte, avec tokens temporaires et expiration (e.g., 1 heure).

2. Gestion des Parties et Lobby
Pour créer, rejoindre et gérer les tables de jeu.

En tant que joueur, je veux créer une nouvelle partie de belote ou coinche afin d'inviter des amis, avec options comme "privée" (code d'invitation) ou "publique" stockées en PostgreSQL.
En tant que joueur dans le lobby, je veux voir une liste des parties disponibles afin de rejoindre rapidement, avec filtrage par type (belote/coinche) et nombre de joueurs, via API Gin endpoints.
En tant que hôte de partie, je veux lancer une partie avec moins de 4 joueurs afin que des bots comblent les places vides, avec détection automatique en Go.
En tant que joueur, je veux quitter une partie en cours afin de ne pas bloquer les autres, avec notification WebSocket aux participants restants.

3. Jeu en Temps Réel
Logique core du jeu, avec interactions synchronisées.

En tant que joueur actif, je veux distribuer et jouer des cartes en temps réel afin de suivre les règles de belote/coinche, avec validation serveur-side en Go pour éviter les triches.
En tant que joueur, je veux annoncer des mises (coinche) ou des contrats afin que les autres voient instantanément, via broadcasts WebSocket avec état synchronisé en Redis.
En tant que joueur, je veux voir l'historique des plis et scores en direct afin de suivre la partie, avec mise à jour UI Vue reactive sans rafraîchissement manuel.
En tant que joueur, je veux une interface drag-and-drop pour jouer une carte afin d'améliorer l'expérience sur mobile, implémentée avec Vue Draggable et validation backend.

4. Reconnexions et Stabilité
Focus sur votre préoccupation principale : reconnexions transparentes sans impact sur les autres.

En tant que joueur mobile, je veux une reconnexion automatique si le réseau coupe afin de reprendre la partie sans perte d'état, avec synchronisation via WebSocket (heartbeats toutes 10s) et récupération depuis Redis en <5 secondes.
En tant que joueur déconnecté temporairement, je veux voir un overlay "Reconnexion en cours" afin de ne pas paniquer, sans perturber l'expérience des coéquipiers ou adversaires (e.g., pause jeu si >20s).
En tant que coéquipier d'un joueur déconnecté, je veux que la partie continue fluidement afin de ne pas être impacté, avec un bot temporaire remplaçant le joueur absent jusqu'à reconnexion.
En tant que joueur sur un réseau instable (e.g., transports), je veux une détection offline proactive afin de minimiser les interruptions, utilisant navigator.onLine en Vue et fallbacks WebSocket.

5. Bots et IA
Pour combler les parties ou remplacer les déconnexions.

En tant que joueur seul, je veux que des bots remplissent une partie incomplète afin de pouvoir jouer immédiatement, avec niveaux de difficulté basés sur règles comportementales en Go.
En tant que joueur déconnecté, je veux qu'un bot prenne ma place temporairement afin que la partie ne s'arrête pas, avec reprise automatique à ma reconnexion et analyse des actions précédentes pour continuité.
En tant que développeur, je veux des bots avec règles adaptatives afin de simuler un jeu réaliste, e.g., bot ajuste stratégie basé sur plis adverses (implémenté comme fonctions Go testables).
En tant que joueur, je veux distinguer les bots des humains afin de savoir contre qui je joue, avec affichage UI (e.g., badge "Bot" dans Vue).

6. Stats, Historique et Profil
Pour le stockage et l'affichage des données.

En tant que joueur, je veux voir mon historique de parties afin de revoir les scores et plis, stocké en PostgreSQL et accessible via API Gin sécurisée.
En tant que joueur compétitif, je veux des statistiques personnelles (e.g., taux de victoires, meilleurs scores) afin de m'améliorer, calculées en Go et cachées en Redis pour rapidité.
En tant que joueur, je veux un profil éditable afin de changer mon pseudo ou avatar, avec mise à jour DB et synchronisation WebSocket pour parties en cours.

7. UI/UX Responsive et Accessibilité
Pour une expérience cross-device.

En tant que joueur sur smartphone, je veux une interface responsive afin de jouer confortablement, avec Tailwind CSS pour adaptations (e.g., cartes stackées sur petit écran).
En tant que joueur sur tablette ou desktop, je veux une vue optimisée afin d'utiliser l'espace écran, avec media queries Tailwind pour layouts flexibles.
En tant que joueur malvoyant, je veux une accessibilité basique afin d'utiliser l'app, e.g., ARIA labels sur cartes et contrastes élevés via Tailwind.

8. Sécurité, Stabilité et Maintenance
Stories transversales pour votre exigence de stabilité et tests.

En tant que administrateur (vous), je veux des logs d'erreurs afin de monitorer la stabilité, implémentés avec Go's log package et outils comme Sentry.
En tant que joueur, je veux une protection contre les triches afin de jouer fair-play, avec validation serveur-side en Go pour toutes actions (e.g., cartes jouées).
En tant que développeur, je veux des tests unitaires pour chaque fonction afin d'éviter les régressions, couvrant 100% du code Go et Vue (via go test et Vitest).
En tant que utilisateur, je veux une app légère et rapide afin de charger vite sur mobile, avec optimisations comme minification Vite et caching Redis.
