# Univerzitetna knjižnica

Šest mikrostoritev v Go, vsaka z lastno podatkovno bazo SQLite, za API prehodom Caddy (Matej). Zasnova je opisana v
[docs/](docs/Univerzitetna_knjiznica_SUA_oddaja_brez_uporabljenih_gradiv.pdf).

| Storitev | Avtor | Vrata (neposredno) | Kliče |
|---|---|---|---|
| members | Georgi | 8081 | nobene |
| catalog | Georgi | 8082 | nobene |
| inventory | Georgi | 8083 | Catalog `GET /books/{id}` |
| loans | Matej | 8084 | Members, Inventory |
| reservations | Matej | 8085 | Catalog, Inventory |
| reviews | Matej | 8086 | Loans |

Vsaka storitev sama izpostavi svojo dokumentacijo OpenAPI na `http://localhost:<vrata>/docs` (Redoc) in `/openapi.yaml`.

API prehod Caddy (`gateway/Caddyfile`, usmerja `/api/*` na storitve) je Matejev del. Storitve strežejo poti brez
predpone `/api`, zato jo mora prehod odstraniti. Poti `/books/{id}/availability` (Inventory) in `/books/{id}/reviews`
(Reviews) morata imeti prednost pred splošno potjo `/books` (Catalog).

## Zagon

```sh
mise install          # go, ogen, hurl, node (različice so določene v mise.toml)
cp .env.example .env  # neobvezno, compose ima privzete vrednosti za razvoj
mise run up           # docker compose up --build --wait
mise run test         # integracijski testi Hurl na vratih posameznih storitev
```

Ostala opravila: `mise run generate` (ponovno generiranje kode ogen po spremembi `openapi.yaml`), `mise run vet`,
`mise run dev:members` (zagon ene storitve brez Dockerja), `mise run down`, `mise run logs`.

Začetni knjižničar (edini način za račun LIBRARIAN, poleg tega da ga ustvari drug knjižničar):
`ADMIN_EMAIL` / `ADMIN_PASSWORD`, privzeto `admin@library.si` / `admin12345`.

## Struktura storitve

```
services/<ime>/
├── openapi.yaml     # pogodba; vir resnice za poti in validacijo
├── ogen/            # generirano iz openapi.yaml, ne urejaj ročno
├── model/           # modeli GORM
├── repository/      # poizvedbe GORM, ena datoteka na model
├── service/         # poslovna pravila; vrača napake (ErrNotFound, ErrConflict, ...)
├── handler/         # EN Handler, ki implementira ogen.Handler + ogen.SecurityHandler
│   ├── handler.go   # vse operacije: avtorizacija -> klic storitve -> pretvorba v tipe ogen
│   ├── security.go  # preverjanje JWT in storitvenega žetona, klicatelj v kontekstu
│   └── errors.go    # napaka -> statusna koda HTTP, JSON {"message": ...}
├── main.go          # GORM + SQLite, AutoMigrate, povezovanje, /openapi.yaml, /docs, /healthz
└── Dockerfile       # gradnja z golang:alpine -> izvajanje na alpine (~35 MB)
```

Nova končna točka: uredi `openapi.yaml` → `mise run generate` → prevajalnik pove, katera metoda `Handler` manjka.

## Dogovori med storitvami

- **ID-ji** so cela števila (`int64`), ne nizi kot v primerih iz PDF-ja.
- **JWT** (HS256, skupni `JWT_SECRET`): `sub` = ID člana kot niz, `role` = `MEMBER` | `LIBRARIAN`, `exp`.
  Storitve ga preverijo same, klic na Members ni potreben.
- **Klici med storitvami** pošljejo glavo `X-Service-Token: $SERVICE_TOKEN`. Sprejeta je na `GET /members/{id}` (Members)
  in `PATCH /copies/{id}` (Inventory). Znotraj compose uporabi `http://members:8080`, `http://catalog:8080`, `http://inventory:8080`.
- **Status izvoda**: `available`, `on_loan`, `maintenance`, `lost`. Loans izposodi z
  `PATCH /copies/{id}` `{"status":"on_loan","expectedStatus":"available"}`; 409 pomeni, da je izvod že nekdo zasedel.
  Vračilo: `{"status":"available","expectedStatus":"on_loan"}`.
- **Napake** so vedno `{"message": "..."}` s statusnimi kodami iz poglavja 9.2 zasnove.

## Spremembe glede na zasnovo

- `PATCH /members/{id}` je postal `PUT /members/{id}` (naloga zahteva operacije PUT).
- Dodatne končne točke, da ima vsaka storitev vsaj 2× GET/POST/PUT/DELETE: members (`GET /members`,
  `DELETE /members/{id}`, `PUT /auth/me/password`, `DELETE /auth/me`), catalog (`PUT`/`DELETE /books/{id}`, CRUD za žanre),
  inventory (`GET/POST /copies`, `PUT`/`DELETE /copies/{id}`, CRUD za lokacije).
