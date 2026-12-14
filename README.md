# Univerzitetna knjižnica

Spletna aplikacija za upravljanje univerzitetne knjižnice s šestimi mikrostoritvami, ločenimi podatkovnimi
bazami, API prehodom in skupnim spletnim vmesnikom. Zasnova je opisana v
[projektnem načrtu](docs/Univerzitetna_knjiznica_SUA_oddaja_brez_uporabljenih_gradiv.pdf).

Vseh šest mikrostoritev deluje v lokalnem Docker Compose okolju.

## Obvezne zahteve naloge

- vsak član skupine implementira najmanj tri mikrostoritve;
- vsaka mikrostoritev ima svojo podatkovno bazo, Dockerfile in lastno OpenAPI dokumentacijo;
- vsaka mikrostoritev ponuja najmanj 2× GET, 2× POST, 2× PUT in 2× DELETE;
- vsaka mikrostoritev se povezuje z najmanj eno drugo mikrostoritvijo;
- skupina uporabi najmanj tri različna ogrodja;
- celoten sistem se preizkusi lokalno z Dockerjem, vključno z medstoritvenimi povezavami.

## Razdelitev dela

| Storitev     | Avtor  | HTTP sklad    | Vrata | Kliče              |
| ------------ | ------ | ------------- | ----- | ------------------ |
| members      | Georgi | ogen          | 8081  | —                  |
| catalog      | Georgi | ogen          | 8082  | —                  |
| inventory    | Georgi | ogen          | 8083  | Catalog            |
| loans        | Matej  | ogen          | 8084  | Members, Inventory |
| reservations | Matej  | ogen          | 8085  | Catalog, Inventory |
| reviews      | Matej  | ogen          | 8086  | Loans              |
| logs         | Georgi | ogen          | 8087  | RabbitMQ           |

Vsaka storitev ima svojo SQLite bazo (GORM) in svoj Docker volumen. Trenutna izvedba uporablja ogen za vseh šest storitev.
Uskladitev zahteve glede ogrodij je odprta v [#1](https://github.com/Gjoce/SUA-project/issues/1).

Vsaka storitev sama izpostavi svojo dokumentacijo: Swagger UI na `http://localhost:<vrata>/docs/`, specifikacijo pa na
`/docs/openapi.yaml` in `/docs/openapi.json` (ogen `server/swagger_ui`, nastavljeno v `.ogen.yml` vsake storitve).
`GET /health` vrne `{"status":"ok"}` in ga uporablja Dockerjev healthcheck.

Caddy na [http://localhost:8080](http://localhost:8080) streže React frontend in posreduje zahteve `/api/*` mikrostoritvam.

## Kloniranje

```sh
git clone https://github.com/Gjoce/SUA-project.git
cd SUA-project
```

## Zagon in testiranje

```sh
mise install
mise run up           # docker compose up --build --wait
mise run test         # integracijski testi Hurl na vratih posameznih storitev
mise run test-loan-service  # sočasna izposoja in kompenzacija pri napaki zapisa
mise run down         # ustavi storitve, ohrani podatke v volumnih
```

Za razvoj frontenda z osveževanjem ob spremembah pusti Compose zagnan in v mapi `frontend/` zaženi `npm ci` ter
`npm run dev`. Vite na [http://localhost:5173](http://localhost:5173) usmerja `/api` v Caddy.

Brez Dockerja `mise run dev` zažene vse storitve hkrati. Za posamezno storitev uporabi npr. `mise run dev:loans`. Baze SQLite
so v mapi `build/` (v `.gitignore`). Za loge v RabbitMQ pri tem najprej zaženi samo posrednika: `mise run rabbitmq`.

Ostala opravila: `mise run generate` (ponovno generiranje kode ogen po spremembi `openapi.yaml`), `mise run vet`,
`mise run down`, `mise run logs`.

## Beleženje (RabbitMQ)

RabbitMQ teče v Compose (`rabbitmq`, upravljanje na [http://localhost:15672](http://localhost:15672), `library` / `library`).
Storitve objavljajo loge na exchange `library.logs` (tip `direct`, ključ `log`), ki je vezan na trajno vrsto `logs`.
Exchange, vrsto in vezavo ob povezavi deklarira vsaka storitev sama.

- **Correlation ID** pride v glavi `X-Correlation-ID` ali pa ga storitev ustvari (UUID). Vrne ga v odgovoru in ga
  posreduje naprej pri klicih drugih storitev (Inventory → Catalog), zato imajo vsi logi ene zahteve isti ID.
- **Oblika** na stdout: `<čas> <nivo> <URL> Correlation: <id> [<storitev>] - <sporočilo>`, npr.
  `2026-12-14 20:11:27,536 INFO http://localhost:8083/copies Correlation: b468ecf7-… [inventory] - POST /copies 201 (10.03ms)`.
  V RabbitMQ gre isti zapis kot JSON (`timestamp`, `level`, `url`, `correlationId`, `service`, `message`).
- **Kaj se beleži**: vsaka zahteva (metoda, pot, status, trajanje; `WARN` za 4xx, `ERROR` za 5xx), vsaka napaka z
  vzrokom in zagon storitve. `GET /health` se ne beleži.
- Objava je v ozadju. Če RabbitMQ ni dosegljiv, storitev deluje naprej, logi so le na stdout, povezava pa se obnovi sama.

Storitev **logs** (vrata 8087, samo `LIBRARIAN` JWT):

| Klic | Opis |
|---|---|
| `POST /logs` | prenese vse loge iz vrste `logs` v svojo bazo in vrne `{"imported": n}` |
| `GET /logs/{datumOd}/{datumDo}` | logi med datumoma (`2026-12-14`, oba dneva vključena), od najstarejšega |
| `DELETE /logs` | izbriše vse shranjene loge |

## Prijava v frontendu

V Compose vpiši nastavitve v korensko datoteko `.env` in nato zaženi `docker compose up --build --wait`.
Pri razvoju z Vite uporabi `frontend/.env.local` in po spremembi nastavitve znova zaženi Vite.

- **Možnost A** uporablja `VITE_AUTH_MODE=jwt` (privzeto). Frontend pošlje `{email, password}` na
  `POST /api/auth/login` in pričakuje `{accessToken}` kot v projektnem PDF-ju. Members izda JWT (HS256, velja 1 uro)
  s `sub` (ID člana), `role`, `iat` in `exp`. Storitve preverijo podpis s skupnim `JWT_SECRET` in pravice.
  Javna registracija uporablja `POST /api/auth/register` in vedno ustvari vlogo `MEMBER`.
- **Možnost B** uporablja `VITE_AUTH_MODE=auth0` in nastavitve `VITE_AUTH0_DOMAIN` (domena brez `https://`),
  `VITE_AUTH0_CLIENT_ID` in `VITE_AUTH0_AUDIENCE` (identifikator skupnega knjižničnega API-ja). V Auth0 nastavi
  aplikacijo Single Page Application, vključi Refresh Token Rotation in za API vključi Allow Offline Access.
  Vpiši `http://localhost:8080/auth/callback` med Allowed Callback URLs ter `http://localhost:8080`
  med Allowed Logout URLs in Allowed Web Origins. Za Vite dodaj enake vrednosti z vrati `5173`.
  Auth0 SDK uporablja Universal Login, Authorization Code s PKCE in rotirajoče refresh tokene.
  Members, Catalog in Inventory zaenkrat sprejmejo samo lastni JWT iz možnosti A, Auth0 žetonov še ne. [Auth0 SPA SDK](https://auth0.com/docs/libraries/auth0-single-page-app-sdk)
- **Skupna pogodba** po prijavi `GET /api/auth/me` z glavo `Authorization: Bearer <token>` vrne objekt Member
  z internim številskim `id`, `name`, `email` in `role` (`MEMBER` ali `LIBRARIAN`). Pri Auth0 Members poveže
  preverjeni zunanji `sub` z internim članom. Frontend uporablja ta profil za prikaz in za `memberId` v obstoječih
  pogodbah. Zahteve prijavljenega uporabnika prek `/api` nosijo isti dostopni žeton. Za neveljaven ali potekel žeton
  naj storitve vrnejo `401`, po možnosti s kodo `invalid_token` ali `token_expired`. Pri `403` frontend izpiše
  manjkajoče dovoljenje in ohrani sejo.

Žetoni se hranijo v pomnilniku. V načinu Auth0 se dostopni žeton osveži med odprto sejo. Ob ponovnem nalaganju
strani aplikacija omogoči novo prijavo. Prijava (`POST /auth/login`) in profil (`GET /auth/me`) sta v storitvi Members.

## Predvidena struktura Go storitve

Vse storitve uporabljajo Go, ogen in GORM. Vsaka ima svoj Go modul, Dockerfile in paket `log/` ter se z drugimi storitvami povezuje prek HTTP.

```
services/<ime>/
├── openapi.yaml     # pogodba: poti, parametri, odgovori
├── schemas/         # en model na datoteko (npr. book.yaml), sklic: schemas/book.yaml#/Book
├── .ogen.yml        # nastavitve ogen: allow_remote (za schemas/) in server/swagger_ui
├── ogen/            # generirano iz openapi.yaml, ne urejaj ročno
├── model/           # modeli GORM
├── repository/      # poizvedbe GORM, ena datoteka na model
├── service/         # poslovna pravila; vrača napake (ErrNotFound, ErrConflict, ...)
├── handler/         # EN Handler (handler.go) + ena datoteka na vir (npr. book.go, genre.go)
│   ├── handler.go   # struct Handler, NewHandler(...) in NewError (napaka -> statusna koda)
│   ├── security.go  # HandleBearerAuth (ogen) in preverjanje vlog
│   └── <vir>.go     # operacije vira: klic storitve -> pretvorba v tipe ogen
├── auth/            # preverjanje JWT in vloga v kontekstu (Members tudi izda žeton)
├── config/          # nastavitve iz okoljskih spremenljivk (PORT, DB_PATH, JWT_SECRET, ...)
├── log/             # slog logger (log.Logger), log.Fatal in middleware, ki zabeleži vsak zahtevek
├── main.go          # GORM + SQLite, AutoMigrate, povezovanje, strežnik ogen z /docs
└── Dockerfile       # gradnja z golang:alpine -> izvajanje na alpine (~35 MB)
```

Nova končna točka: uredi `openapi.yaml` → `mise run generate` → prevajalnik pove, katera metoda `Handler` manjka.

## Dogovori med storitvami

- **ID-ji** so cela števila (`int64`), ne nizi kot v primerih iz PDF-ja.
- **JWT** (HS256, skupni `JWT_SECRET`): `sub` = ID člana kot niz, `role` = `MEMBER` | `LIBRARIAN`, `exp`. Vsaka storitev
  žeton preveri sama, klic na Members ni potreben. Brez žetona `401`, z napačno vlogo `403`.
  Branje (knjige, žanri, izvodi, razpoložljivost, lokacije) je javno, spreminjanje samo za `LIBRARIAN`.
  Član vidi in ureja samo svoj račun (vloge in statusa ne more spremeniti).
- **Klici med storitvami v imenu uporabnika** posredujejo uporabnikovo glavo `Authorization`. Loans tako kliče
  `GET /members/{id}` in `PATCH /copies/{id}`. Član lahko izvod samo izposodi ali vrne
  (`available` ↔ `on_loan` z `expectedStatus`), ostale statuse nastavlja knjižničar.
- **Začetni knjižničar** se ustvari ob zagonu Members iz `ADMIN_EMAIL` / `ADMIN_PASSWORD`
  (privzeto `admin@library.si` / `admin12345`), če še ne obstaja noben `LIBRARIAN`.
- Interni klic Reviews → Loans uporablja `X-Service-Token`. Privzeti Compose token je namenjen lokalnemu testiranju.
- **Klici med storitvami**: znotraj compose uporabi `http://members:8080`, `http://catalog:8080`, `http://inventory:8080`.
- **Status izvoda**: `available`, `on_loan`, `maintenance`, `lost`. Loans izposodi z
  `PATCH /copies/{id}` `{"status":"on_loan","expectedStatus":"available"}`; 409 pomeni, da je izvod že nekdo zasedel.
  Vračilo: `{"status":"available","expectedStatus":"on_loan"}`.
- **Napake** vrnejo `{"message": "..."}` s kodami iz poglavja 9.2 zasnove: `400` neveljavni podatki, `404` vir ne obstaja,
  `409` konflikt stanja, `503` odvisna storitev nedosegljiva, `500` notranja napaka (podrobnosti samo v logu).
  Napako validacije po OpenAPI vrne ogen sam: `400` z `{"error_message": "..."}`.

## Spremembe glede na zasnovo

- `PATCH /members/{id}` je postal `PUT /members/{id}` (naloga zahteva operacije PUT).
- Dodatne končne točke, da ima vsaka storitev vsaj 2× GET/POST/PUT/DELETE: members (`GET /members`,
  `PUT /members/{id}/password`, `DELETE /members/{id}`, `DELETE /members?status=...`), catalog (`PUT`/`DELETE /books/{id}`, CRUD za žanre),
  inventory (`GET/POST /copies`, `PUT`/`DELETE /copies/{id}`, CRUD za lokacije).
- Loans pokriva zapadlost in opombo, Reservations opombo za prevzem in nastavitev obveščanja, Reviews pa prijavo ocene.
  Obveščanje za zdaj shrani samo uporabnikovo nastavitev.
