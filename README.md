# Univerzitetna knjižnica

Načrtovana spletna aplikacija za upravljanje univerzitetne knjižnice s šestimi mikrostoritvami, ločenimi podatkovnimi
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

Storitve so trenutno dostopne na svojih vratih. Caddy in frontend sta predvidena v projektnem načrtu.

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

Brez Dockerja `mise run dev` zažene vseh šest storitev hkrati. Za posamezno storitev uporabi npr. `mise run dev:loans`. Baze SQLite
so v mapi `build/` (v `.gitignore`).

Ostala opravila: `mise run generate` (ponovno generiranje kode ogen po spremembi `openapi.yaml`), `mise run vet`,
`mise run down`, `mise run logs`.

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
- **Avtentikacija uporabnikov** je predvidena za poznejšo nalogo. Pri lokalnem testiranju odjemalec poda `memberId`.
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
- Prijava (`POST /auth/login`, `GET /auth/me`) je odložena do naloge z JWT.
- Dodatne končne točke, da ima vsaka storitev vsaj 2× GET/POST/PUT/DELETE: members (`GET /members`,
  `PUT /members/{id}/password`, `DELETE /members/{id}`, `DELETE /members?status=...`), catalog (`PUT`/`DELETE /books/{id}`, CRUD za žanre),
  inventory (`GET/POST /copies`, `PUT`/`DELETE /copies/{id}`, CRUD za lokacije).
- Loans pokriva zapadlost in opombo, Reservations opombo za prevzem in nastavitev obveščanja, Reviews pa prijavo ocene.
  Obveščanje za zdaj shrani samo uporabnikovo nastavitev.
