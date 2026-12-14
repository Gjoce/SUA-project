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

Brez Dockerja `mise run dev` zažene vseh šest storitev hkrati. Za posamezno storitev uporabi npr. `mise run dev:loans`. Baze SQLite
so v mapi `build/` (v `.gitignore`).

Ostala opravila: `mise run generate` (ponovno generiranje kode ogen po spremembi `openapi.yaml`), `mise run vet`,
`mise run down`, `mise run logs`.

## Prijava v frontendu

V Compose vpiši nastavitve v korensko datoteko `.env` in nato zaženi `docker compose up --build --wait`.
Pri razvoju z Vite uporabi `frontend/.env.local` in po spremembi nastavitve znova zaženi Vite.

- **Možnost A** uporablja `VITE_AUTH_MODE=jwt` (privzeto). Frontend pošlje `{email, password}` na
  `POST /api/auth/login` in pričakuje `{accessToken}` kot v projektnem PDF-ju. Members izda podpisan JWT s
  `sub`, `name`, `iat` in `exp`. Storitve preverijo veljavnost in pravice. Javna registracija uporablja
  `POST /api/auth/register`.
- **Možnost B** uporablja `VITE_AUTH_MODE=auth0` in nastavitve `VITE_AUTH0_DOMAIN` (domena brez `https://`),
  `VITE_AUTH0_CLIENT_ID` in `VITE_AUTH0_AUDIENCE` (identifikator skupnega knjižničnega API-ja). V Auth0 nastavi
  aplikacijo Single Page Application, vključi Refresh Token Rotation in za API vključi Allow Offline Access.
  Vpiši `http://localhost:8080/auth/callback` med Allowed Callback URLs ter `http://localhost:8080`
  med Allowed Logout URLs in Allowed Web Origins. Za Vite dodaj enake vrednosti z vrati `5173`.
  Auth0 SDK uporablja Universal Login, Authorization Code s PKCE in rotirajoče refresh tokene.
  Storitve sprejmejo Auth0 access token izbranega izdajatelja in občinstva. [Auth0 SPA SDK](https://auth0.com/docs/libraries/auth0-single-page-app-sdk)
- **Skupna pogodba** po prijavi `GET /api/auth/me` z glavo `Authorization: Bearer <token>` vrne objekt Member
  z internim številskim `id`, `name`, `email` in `role` (`MEMBER` ali `LIBRARIAN`). Pri Auth0 Members poveže
  preverjeni zunanji `sub` z internim članom. Frontend uporablja ta profil za prikaz in za `memberId` v obstoječih
  pogodbah. Zahteve prijavljenega uporabnika prek `/api` nosijo isti dostopni žeton. Za neveljaven ali potekel žeton
  naj storitve vrnejo `401`, po možnosti s kodo `invalid_token` ali `token_expired`. Pri `403` frontend izpiše
  manjkajoče dovoljenje in ohrani sejo.

Žetoni se hranijo v pomnilniku. V načinu Auth0 se dostopni žeton osveži med odprto sejo. Ob ponovnem nalaganju
strani aplikacija omogoči novo prijavo. Funkciji za prijavo in profil v Go storitvah sta še predvideni za integracijo.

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
│   └── <vir>.go     # operacije vira: klic storitve -> pretvorba v tipe ogen
├── config/          # nastavitve iz okoljskih spremenljivk (PORT, DB_PATH, ...)
├── log/             # slog logger (log.Logger), log.Fatal in middleware, ki zabeleži vsak zahtevek
├── main.go          # GORM + SQLite, AutoMigrate, povezovanje, strežnik ogen z /docs
└── Dockerfile       # gradnja z golang:alpine -> izvajanje na alpine (~35 MB)
```

Nova končna točka: uredi `openapi.yaml` → `mise run generate` → prevajalnik pove, katera metoda `Handler` manjka.

## Dogovori med storitvami

- **ID-ji** so cela števila (`int64`), ne nizi kot v primerih iz PDF-ja.
- **Avtentikacija uporabnikov** na Go storitvah še čaka na integracijo s prijavo. Trenutni integracijski testi podajo `memberId`.
  Interni klic Reviews → Loans uporablja `X-Service-Token`. Privzeti Compose token je namenjen lokalnemu testiranju.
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
