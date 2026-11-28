# Univerzitetna knjižnica

Načrtovana spletna aplikacija za upravljanje univerzitetne knjižnice s šestimi mikrostoritvami, ločenimi podatkovnimi
bazami, API prehodom in skupnim spletnim vmesnikom. Zasnova je opisana v
[projektnem načrtu](docs/Univerzitetna_knjiznica_SUA_oddaja_brez_uporabljenih_gradiv.pdf).

> **Stanje projekta:** repozitorij je trenutno v pripravljalni fazi in še ne vsebuje implementacije. Issues predstavljajo
> načrt dela. Ukazi in struktura v nadaljevanju so ciljna zasnova, dokler ni zaključeno opravilo [#2](https://github.com/Gjoce/SUA-project/issues/2).

## Obvezne zahteve naloge

- vsak član skupine implementira najmanj tri mikrostoritve;
- vsaka mikrostoritev ima svojo podatkovno bazo, Dockerfile in lastno OpenAPI dokumentacijo;
- vsaka mikrostoritev ponuja najmanj 2× GET, 2× POST, 2× PUT in 2× DELETE;
- vsaka mikrostoritev se povezuje z najmanj eno drugo mikrostoritvijo;
- skupina uporabi najmanj tri različna ogrodja;
- celoten sistem se preizkusi lokalno z Dockerjem, vključno z medstoritvenimi povezavami.

Trenutna zasnova vseh teh zahtev še ne pokriva: predvideva enoten tehnološki sklad, Members in Catalog nimata izhodnih
klicev, nekateri API-ji pa nimajo zahtevanega števila operacij. Odločitev in uskladitev sta vodeni v
[#1](https://github.com/Gjoce/SUA-project/issues/1); do takrat izbira ogrodij in dokončen API nista potrjena.

## Razdelitev dela

| Storitev | Avtor | Vrata (neposredno) | Kliče po trenutni zasnovi |
|---|---|---|---|
| members | Georgi | 8081 | nobene |
| catalog | Georgi | 8082 | nobene |
| inventory | Georgi | 8083 | Catalog `GET /books/{id}` |
| loans | Matej | 8084 | Members, Inventory |
| reservations | Matej | 8085 | Catalog, Inventory |
| reviews | Matej | 8086 | Loans |

Po implementaciji bo vsaka storitev sama izpostavila svojo dokumentacijo OpenAPI na `http://localhost:<vrata>/docs`
(Redoc) in `/openapi.yaml`.

API prehod Caddy (`gateway/Caddyfile`, usmerja `/api/*` na storitve) je Matejev del. Storitve strežejo poti brez
predpone `/api`, zato jo mora prehod odstraniti. Poti `/books/{id}/availability` (Inventory) in `/books/{id}/reviews`
(Reviews) morata imeti prednost pred splošno potjo `/books` (Catalog).

## Kloniranje

```sh
git clone https://github.com/Gjoce/SUA-project.git
cd SUA-project
```

## Predvideni zagon

Naslednji ukazi opisujejo ciljni razvojni potek in bodo uporabni po zaključku [#2](https://github.com/Gjoce/SUA-project/issues/2):

```sh
mise install          # go, ogen, hurl, node (različice so določene v mise.toml)
cp .env.example .env  # neobvezno, compose ima privzete vrednosti za razvoj
mise run up           # docker compose up --build --wait
mise run test         # integracijski testi Hurl na vratih posameznih storitev
```

Predvidena ostala opravila: `mise run generate` (ponovno generiranje kode ogen po spremembi `openapi.yaml`), `mise run vet`,
`mise run dev:members` (zagon ene storitve brez Dockerja), `mise run down`, `mise run logs`.

Začetni knjižničar (edini način za račun LIBRARIAN, poleg tega da ga ustvari drug knjižničar):
`ADMIN_EMAIL` / `ADMIN_PASSWORD`, privzeto `admin@library.si` / `admin12345`.

## Predvidena struktura Go storitve

Ta struktura velja za storitve, za katere bo v [#1](https://github.com/Gjoce/SUA-project/issues/1) potrjen Go z ogen/GORM;
storitve v drugih ogrodjih bodo sledile enakim arhitekturnim plastem, ne nujno isti razporeditvi map.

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

## Odprta odstopanja od zasnove

- dokončno je treba izbrati najmanj tri ogrodja in jih povezati s posameznimi storitvami;
- za vseh šest storitev je treba določiti najmanj 2× GET/POST/PUT/DELETE;
- Members in Catalog potrebujeta smiselno povezavo z drugo storitvijo oziroma potrjeno razlago zahteve;
- v načrtu uporabljeni `PATCH` je treba uskladiti z izrecno zahtevo po operacijah `PUT`.

Te odločitve se sprejmejo in zapišejo v [#1](https://github.com/Gjoce/SUA-project/issues/1), preden se pogodbe API
štejejo za dokončne.

## Načrt dela

- [#2](https://github.com/Gjoce/SUA-project/issues/2) – osnova repozitorija in Docker Compose;
- [#3](https://github.com/Gjoce/SUA-project/issues/3), [#4](https://github.com/Gjoce/SUA-project/issues/4), [#5](https://github.com/Gjoce/SUA-project/issues/5) – Georgijeve mikrostoritve;
- [#6](https://github.com/Gjoce/SUA-project/issues/6), [#7](https://github.com/Gjoce/SUA-project/issues/7), [#8](https://github.com/Gjoce/SUA-project/issues/8) – Matejeve mikrostoritve;
- [#9](https://github.com/Gjoce/SUA-project/issues/9) in [#10](https://github.com/Gjoce/SUA-project/issues/10) – API Gateway in frontend;
- [#11](https://github.com/Gjoce/SUA-project/issues/11) in [#12](https://github.com/Gjoce/SUA-project/issues/12) – integracijski testi in zaključna dokumentacija;
- [#13](https://github.com/Gjoce/SUA-project/issues/13) – skrbniška nastavitev zaščite veje `main`.
