# Mart

[![CI](https://github.com/maihwe/E-Commerce-Backend/actions/workflows/ci.yml/badge.svg)](https://github.com/maihwe/E-Commerce-Backend/actions/workflows/ci.yml)

Mart is an installable marketplace with a React storefront, a Go REST API, and
PostgreSQL. Its study-kit builder helps students buy a notebook, annotation
supplies, and a power bank within a budget in Nigerian naira.

[Run locally](#run-locally) · [User guide](docs/USAGE.md) · [Deploy on Render](DEPLOYMENT.md) · [Implementation](docs/IMPLEMENTATION.md) · [API reference](docs/API.md)

## Use Mart

| Role | What you can do |
| --- | --- |
| Shopper | Browse and save products, build a study kit, place orders, and chat about an order. |
| Seller | Publish listings, add stock, and ship paid orders. |
| Admin | Manage accounts, categories, discount codes, and order records. |

### Try the study kit

1. On the homepage, choose **Build a study kit** and enter a budget. With the
   sample catalog, ₦60,000 gets you a suggested kit for ₦56,000 before delivery.
2. Swap items to see the subtotal change. Mart shows unavailable items and
   how much the kit is over budget.
3. Sign in or sign up, then choose **Add kit to bag**. Open the bag and choose
   **Continue to checkout** to place an order. The demo supports pending orders
   with online payments turned off.

The user guide covers sign-up, regular shopping, orders, and daily store
management. [User guide](docs/USAGE.md)

## Install Mart

Open the React homepage in a compatible browser and choose **Install Mart**.
On iPhone, open it in Safari and tap **Share → Add to Home Screen**. Installation
works on localhost and on a public HTTPS deployment. The React storefront
shows a reconnect screen if the connection drops. Shopping and checkout use
live data.

## Requirements

| Tool | When you need it |
| --- | --- |
| Go 1.26 | Run or test the backend. |
| Node.js 22.12 or later and npm | Build or develop the React storefront. |
| PostgreSQL 16 | The version used by the included database helper, CI, and the Render Blueprint. |
| `curl` and `jq` | Import the sample catalog. |
| Python 3 | Import and verify the hosted sample catalog. |

## Run locally

Run these commands from the repository root. You can clone it with
`git clone https://github.com/maihwe/E-Commerce-Backend.git`.

**Terminal 1** · Start PostgreSQL and leave it running.

```sh
go run ./database/devdb
```

The helper downloads PostgreSQL on first run, applies migrations, and writes
`~/ecb-env.sh` with the development and test URLs.

**Terminal 2** · Build the storefront and start Go.

```sh
npm ci --prefix frontend
npm run build --prefix frontend
. ~/ecb-env.sh
go run .
```

**Terminal 3** · Import the 36 sample products once per database.

```sh
sh seed.sh
```

Restart Go in terminal 2 so it attaches the sample product photos. PostgreSQL
keeps the listings. Open [the storefront](http://localhost:8080/store/) or
[go straight to the study kit](http://localhost:8080/store/study-kit).

### Development options

- For live React edits, keep Go running and start `npm run dev --prefix frontend`.
  Open `http://localhost:5173/store/`. Set `MART_API_ORIGIN` if Go uses a different
  origin. Test installation from the built storefront on port 8080.
- To use your own PostgreSQL, export `DATABASE_URL`, run
  `go run ./database/migrate --all`, then run `go run .`.
- Go reads environment variables. Set them in your shell or source your local
  environment file before starting it. [.env.example](.env.example)

| If you see this | Try this |
| --- | --- |
| `DATABASE_URL is not set` | Run `. ~/ecb-env.sh` in the same terminal as `go run .`. |
| An empty catalog or missing kit items on a fresh database | Run `sh seed.sh` against the running local shop. |
| Listings without their sample photos | Restart Go after the import. |

## Test

```sh
. ~/ecb-env.sh
go vet ./...
go test ./...
npm run build --prefix frontend
```

Database tests use temporary databases created through `TEST_DATABASE_URL`.
The role needs permission to create databases. When the variable is unset,
database tests skip. GitHub CI runs the PostgreSQL suite and checks the
production container.

## Deploy

The Render Blueprint builds the storefront and Go API into one service and
provisions PostgreSQL. The public demo URL is pending deployment. The guide
covers setup, sample catalog import, smoke testing, and optional password reset
email and payments. [Render deployment guide](DEPLOYMENT.md)

## License

The code is available under the [MIT License](LICENSE).
