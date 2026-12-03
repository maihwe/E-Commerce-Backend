# How Mart works

The React storefront and Go API share one origin and one account session.
PostgreSQL stores users, catalog entries, shopping bags, orders, and messages.
Go serves the React build at `/store/` and the HTML shop at `/shop`. The HTML
shop provides checkout, selling, administration, and live order chat.

```mermaid
flowchart LR
    Browser["Browser or installed Mart"]
    Go["Go HTTP server"]
    Postgres[("PostgreSQL")]
    Paystack["Paystack"]
    Resend["Resend"]
    Browser -->|"React, JSON API, HTML and WebSocket"| Go
    Go --> Postgres
    Go <-->|"Optional payments"| Paystack
    Go -->|"Optional reset email"| Resend
```

## Catalog and roles

Products link to sellers and categories. Public listing queries filter active
products and include photos, stock, and review summaries. Recommendations
use products previously bought together, with a same-category fallback.
The API checks seller ownership for listing changes and admin permissions
for account roles, categories, discounts, and refunds. [Product queries](../storage/product.go) · [Recommendations](../storage/recommendation.go)

## Study kit

The kit definition uses product slugs to group notebooks, annotation supplies,
and portable power. The API reads each active product’s price and available
quantity from the catalog. With the sample catalog loaded, the suggested kit
costs ₦56,000 before delivery. [Kit definition](../storage/study_kit.go)

The React builder keeps the budget and chosen items in the URL and carries them
through sign-in. When the suggested kit exceeds the budget, the builder starts
with the lowest-priced available options.
A shopper can swap options and see the total or shortfall in naira. Requests
use integer kobo for both the budget and the subtotal. [React builder](../frontend/src/StudyKit.jsx)

To add a kit, Go locks the bag and the selected products, then checks group
membership, live prices, and stock before writing all three items in one
transaction. A retry keeps existing quantities in the bag. Checkout checks
availability again, and payment confirmation records the sale in the stock ledger.
[Study-kit API](API.md#study-kit)

## Installable storefront

The manifest defines the start page, application icons, and a study-kit shortcut
for compatible browsers. Its scope includes the HTML checkout and operator
pages. The service worker caches and serves a reconnect screen for failed
React storefront navigation. Storefront data and session requests go to the
server. [Manifest](../frontend/public/manifest.webmanifest) · [Service worker](../frontend/public/service-worker.js)

## Orders, inventory, and payments

- Checkout locks the cart and snapshots product names, prices, and quantities
  into the order. The shopping bag continues to read current product prices.
  [Order storage](../storage/order.go)
- Discounts use integer kobo and are checked again at checkout. A transaction
  locks the coupon while checking its usage limit. [Coupon storage](../storage/coupon.go)
- Inventory is a ledger of stock movements. Checkout and payment confirmation
  lock product rows to check inventory consistently. Successful confirmation
  records sale movements and moves the order to paid in a transaction.
  [Inventory storage](../storage/inventory.go)
- Paystack webhooks verify the signature against the raw body. Unique event
  records and guarded status changes prevent a repeated callback from deducting
  stock twice. Administrators record refunds completed with the provider.
  [Webhook handler](../handlers/webhook_handler.go)
- Orders record status changes. The Go WebSocket hub sends chat messages and
  status updates to authorized buyers, sellers, and administrators. Chat
  messages are stored before broadcasting. [Order chat](../handlers/chat_handler.go)

## Accounts and configuration

Passwords are hashed with bcrypt. Go checks roles and ownership on protected
routes. Hosted sessions use secure, HttpOnly cookies and store token hashes in
PostgreSQL. Password recovery uses an emailed link with an expiring, single-use
token. A successful reset revokes existing sessions. [Account handlers](../handlers/auth.go) · [Password recovery](../handlers/password_recovery.go)

The shopping flow requires only a database. Email uses Resend, payments use
Paystack, and optional image classification uses Anthropic. These services are
configured through environment variables. [.env.example](../.env.example) · [Deployment](../DEPLOYMENT.md)

## Where to make changes

| Path | Purpose |
| --- | --- |
| `frontend/src/` | React catalog, account, bag, and study-kit pages. |
| `frontend/public/` | App manifest, service worker, and icons. |
| `main.go` and `handlers/` | Server setup and JSON endpoints. |
| `storage/` and `models/` | Database queries, transactions, and domain types. |
| `database/migrations/` | Numbered PostgreSQL schema changes. |
| `web/` | HTML storefront, operator pages, and React static file serving. |
| `seed.sh` and `stock.sh` | Import and define the sample catalog. |
| `walkthrough.sh` | Local backend exercise for checkout and payment reconciliation. |
| `scripts/deployment_smoke.py` | Check the hosted build, catalog, and installable assets. |
