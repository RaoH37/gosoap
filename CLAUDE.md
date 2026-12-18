# Instructions pour Claude

## Projet

`gosoap` (module `github.com/RaoH37/gosoap/v2`) est un SDK Go pour les API SOAP admin et utilisateur de Zimbra et Carbonio.

Objectifs :
- exposer les appels SOAP jugés utiles ;
- gérer l'authentification (login/mot de passe, token, preauth) et les erreurs SOAP (`Fault`) ;
- dans une version à venir, gérer aussi les appels REST de Zimbra/Carbonio.

C'est une **bibliothèque** : tout ce qui est exporté fait partie de l'API publique. Ne casse pas l'API sans me le demander.

## Architecture

Les échanges se font en **SOAP sérialisé en JSON** (pas en XML), en POST sur `<url>/<NomDeLaRequête>`.

| Couche | Paquets | Rôle |
|---|---|---|
| Transport | `zimbraConnector` | Enveloppe SOAP, en-tête (`HeaderContext`), envoi HTTP, décodage des `Fault` ; appels REST (`InvokeREST` en JSON, `OpenREST` en flux) |
| Types partagés | `zimbraCommon` | Nœuds communs (`ByNode`, `AttrsNode`, `ZBool`…), `Token` |
| Requêtes/réponses | `zimbraAdmin`, `zimbraAccount`, `zimbraMail` | Structs et builders `NewXxxRequest()` par namespace (`urn:zimbraAdmin`, `urn:zimbraAccount`, `urn:zimbraMail`) |
| Clients | `zadmin` (admin, port 7071), `zmailbox` (utilisateur) | Méthodes publiques `XxxRequest(...)` |
| Client REST | `cstorage` (Carbonio Services Storage, proxy port 6071) | Quotas des comptes et des COS, types dans le paquet |
| Interne | `internal/session`, `internal/testutil` | État d'authentification partagé ; faux serveurs SOAP (`NewServer`) et REST (`NewRESTServer`) pour les tests |

- Création des clients : `zadmin.NewZAdmin(url, login, password, opts...)` et `zmailbox.New(url, opts...)`. `NewZMailbox` est déprécié.
- Erreurs : un `*zimbraConnector.Fault` expose le code Zimbra (`Code()`, ex. `account.NO_SUCH_ACCOUNT`). Côté appelant, utiliser `zimbraConnector.FaultCode(err)` ou `IsFault(err, code)`.
- Session SOAP (`zmailbox.WithSoapSession`) : l'état (ID, dernier `seq`) vit dans un `zimbraConnector.SessionTracker` branché sur le connecteur ; il complète l'en-tête de chaque appel et lit l'en-tête de réponse. Les appels de session envoient aussi le cookie `ZM_AUTH_TOKEN`, sans lequel le proxy Carbonio ne route pas vers le bon serveur et aucune session n'est créée.
- Actions mail (`ItemAction`, `MsgAction`, `FolderAction`…) : réutilise `zimbraMail.ActionSelector`, en l'embarquant dans le sélecteur propre à la requête. Les opérations négatives s'écrivent `op.Not()` (`!read`).
  Un sélecteur qui embarque `ActionSelector` redéfinit ses méthodes `With*` pour renvoyer son propre type (voir `FolderActionSelector`).

### Ajouter un appel SOAP

1. Dans le paquet du namespace, déclare `XxxRequest` / `XxxRequestContent` et `XxxResponse` : dans `structs.go`, ou dans un fichier propre au domaine quand il a ses types et helpers (`datasource.go`, `filter.go`…).
   **Le nom du type Go doit être exactement le nom de la requête Zimbra** : `getSoapRequestName` le déduit par réflexion. La balise JSON du champ `Content` doit porter le même nom.
2. Dans `builder.go`, ajoute `NewXxxRequest(...) (*XxxRequest, XxxResponse)`, qui renseigne l'`Urn`.
3. Dans `zadmin/request.go` ou `zmailbox/request.go`, ajoute la méthode du client, qui appelle `s.Connector.InvokeContext(s.context(), req, &resp)`. Passe `nil` comme réponse uniquement si aucune réponse n'est attendue.
4. Ajoute un test unitaire avec `internal/testutil` :
   - ``srv.Reply("XxxRequest", `{...}`)`` pour la réponse ;
   - ``srv.LastCall(t).AssertBody(t, `{...}`)`` pour vérifier le JSON envoyé.
5. Champs optionnels : `omitempty` (ou `omitzero` pour les structs et pointeurs).

## Langue

- Parle-moi en français.
- Écris en anglais le code (identifiants, messages d'erreur, logs), les commentaires et le README.

## Qualité

- Version de Go : celle indiquée dans `go.mod`.
- Suis les bonnes pratiques Go : erreurs enveloppées avec `%w`, pas de `panic` dans la bibliothèque, pas d'écriture sur stdout hors du mode debug.
- Structure : paquets publics à la racine du module. `internal/` sert uniquement au code qui ne doit pas être exposé ; pas de `cmd/` tant qu'il n'y a pas de binaire.
- Configuration des clients : options fonctionnelles (`WithXxx()`), comme dans `zadmin`.
- `context.Context` : ne change pas les signatures publiques.
  - Le contexte passe en interne via `Connector.InvokeContext(ctx, …)`. L'appelant le fournit avec `client.WithContext(ctx)`, qui renvoie une copie du client.
  - Toute méthode client appelle `InvokeContext(s.context(), …)`, jamais `Invoke` directement.
    Seule exception : un appel qui dure légitimement plus que le timeout du client (`NoOpRequest` avec `wait`) utilise `InvokeContextTimeout(s.context(), timeout, …)`.
- Concurrence : un client doit pouvoir être utilisé depuis plusieurs goroutines. Tout état partagé et modifiable (comme l'en-tête du connecteur) doit être protégé.
- Sécurité :
  - ne jamais journaliser de mot de passe, de token ou de clé de preauth ;
  - garder `InsecureSkipVerify` en option explicite, désactivée par défaut.

## Tests

- **Tests unitaires** (`*_internal_test.go`, `zimbraConnector/connector_test.go`) :
  - ils utilisent `net/http/httptest` et ne dépendent d'aucun serveur ;
  - toute logique qui ne dépend pas d'un vrai Zimbra doit en avoir : connecteur, builders, construction d'URL, `Fault`, `WithContext`.
- **Tests d'intégration** (`zadmin_test.go`, `zmailbox_test.go`, `cstorage_test.go`) :
  - ils tournent contre un vrai serveur et sont ignorés si les variables d'environnement manquent : `GOSOAP_URL`, `GOSOAP_STORAGE_URL` (proxy, pour `cstorage`), `GOSOAP_LOGIN`, `GOSOAP_PWD` ou `GOSOAP_TOKEN`, `GOSOAP_DOMAIN_NAME`, `GOSOAP_ACCOUNT_NAME`, `GOSOAP_DL_NAME`, `GOSOAP_RES_NAME`, `GOSOAP_SERVER_NAME`, `GOSOAP_SERVER_ID` ;
  - les objets créés utilisent le préfixe `unittest.` et doivent être supprimés en fin de test ;
  - ne lance jamais ces tests sans me le demander : ils modifient un vrai serveur.

## Avant de considérer un changement comme terminé

```sh
gofmt -l .          # aucune sortie
go vet ./...
go mod tidy
go test -race ./...
```

Si une étape a été sautée (par exemple, les tests d'intégration non lancés), dis-le.

## Git

- Messages de commit au format Conventional Commits : `feat:`, `fix:`, `refactor:`, `test:`, `docs:`, `chore:`.
- Branches au format `<version>/<type>/<description>` (ex. `2-2/refactor/separate-in-sub-folders`).
- N'ajoute jamais de ligne `Co-Authored-By: Claude …` (ni aucune autre mention d'IA) dans les messages de commit ou les descriptions de PR.
