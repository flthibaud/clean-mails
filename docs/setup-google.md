# Créer son client OAuth Google

clean-mails n'embarque aucun identifiant : chaque personne crée son propre client OAuth dans **son** projet Google Cloud. Ça prend environ 10 minutes, une seule fois.

## 1. Créer le projet et activer l'API Gmail

1. Ouvrir <https://console.cloud.google.com/> et créer un projet (par exemple `clean-mails`).
2. Aller dans **APIs & Services → Library**, chercher **Gmail API**, puis cliquer sur **Enable**.

## 2. Configurer l'écran de consentement (Google Auth Platform)

Dans **Google Auth Platform** (menu de gauche) :

1. **Branding** : renseigner le nom de l'app (`clean-mails`) et votre adresse mail pour le support et le contact développeur.
2. **Audience** : choisir le type **External**.
3. **Data access → Add or remove scopes** : ajouter les scopes suivants.
   - `https://www.googleapis.com/auth/gmail.readonly`
   - `https://www.googleapis.com/auth/gmail.modify`
   - `https://www.googleapis.com/auth/gmail.send`

   Google les signale comme *restricted* ou *sensitive*. C'est normal, et sans conséquence pour un usage personnel (voir l'étape 4).

## 3. Créer le client OAuth

1. **Clients → Create client**.
2. Type d'application : **Web application**.
3. **Authorized redirect URIs** : ajouter `http://localhost:3000/auth/gmail/callback`.
   Si vous changez `BASE_URL` dans `.env`, cette URI doit changer de la même façon.
4. Copier le **Client ID** et le **Client secret** dans `.env` :

   ```
   GOOGLE_CLIENT_ID=xxxxxxxx.apps.googleusercontent.com
   GOOGLE_CLIENT_SECRET=GOCSPX-xxxxxxxx
   ```

## 4. Passer l'app en production (important)

Tant que l'app reste en statut **Testing**, Google **invalide le refresh token au bout de 7 jours**, ce qui oblige à reconnecter le compte chaque semaine.

Dans **Audience**, cliquer sur **Publish app** pour passer en **In production**. Il n'est **pas nécessaire** de soumettre l'app à la vérification : tant qu'elle compte moins de 100 utilisateurs, Google ne l'exige pas.

Conséquence : à la connexion, Google affiche l'écran **« Google n'a pas validé cette application »**. Cliquer sur **Paramètres avancés → Accéder à clean-mails (non sécurisé)**. C'est votre propre app, qui tourne sur votre machine.

## 5. Vérifier

```sh
make up        # ou: make dev
```

Sur <http://localhost:3000>, la carte **Gmail** doit afficher « Client OAuth configuré ». La connexion du compte arrive au jalon M1.
