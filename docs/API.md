# Mart API

Use the same origin as the storefront. Send JSON with the
`Content-Type: application/json` header for requests with a JSON body. Keep
the session cookie returned by `POST /login` for signed-in requests.

## Accounts

| Method | Route | Access |
| --- | --- | --- |
| GET | `/health` | Public database connectivity check |
| POST | `/register` | Public account registration |
| POST | `/login` | Public sign-in |
| POST | `/logout` | End the current session |
| GET | `/me` | Signed-in account details |

Registration accepts `name`, `email`, `password`, and an optional `role` of
`seller`. The default role is `buyer`. Sign in with `email` and `password` after
registering. Password recovery uses browser forms at `/shop/forgot-password`
and `/shop/reset-password`. [Email configuration](../DEPLOYMENT.md#enable-password-reset-email)

## Catalog

| Method | Route | Access |
| --- | --- | --- |
| GET | `/products`, `/products/{id}`, `/categories` | Public listings and categories |
| POST | `/products` | Seller or admin |
| PUT, DELETE | `/products/{id}` | Listing owner or admin |
| POST | `/products/{id}/restock` | Listing owner or admin |
| GET | `/products/{id}/inventory` | Listing owner or admin |
| GET | `/products/{id}/reviews`, `/products/{id}/recommendations` | Public |
| POST | `/products/{id}/reviews` | Signed-in buyer with a delivered purchase |
| PUT, DELETE | `/products/{id}/reviews` | Review author |
| POST | `/categories` | Admin |

Filter `GET /products` with `q`, `category`, `category_slug`, `seller`,
`min_price`, or `max_price`. Sort with `sort` set to `newest`, `oldest`,
`price_asc`, `price_desc`, `name`, or `rating`. List responses use `page` and
`per_page` and include `data`, `page`, `per_page`, `total`, and `total_pages`.
Review bodies use `rating`, `title`, and `body`.

## Study kit

`GET /study-kit` is public. It returns ordered groups with a `key`, a `label`,
and a `products` array containing current prices and stock counts.

`POST /cart/study-kit` requires a session. Send one product ID per group in the
order returned by `GET /study-kit`, plus the budget and displayed subtotal in
kobo. Replace the IDs below with those from your catalog.

```json
{
  "product_ids": [12, 34, 56],
  "budget_kobo": 6000000,
  "subtotal_kobo": 5600000
}
```

Success returns the updated cart. A `409` means the displayed prices or stock
changed. Fetch the kit again before retrying. A repeated add keeps the
quantities of items already in the bag.

## Cart, wishlist, and orders

| Method | Route | Access |
| --- | --- | --- |
| GET, DELETE | `/cart` | Signed in |
| POST | `/cart/items` | Signed in |
| PATCH, DELETE | `/cart/items/{productID}` | Signed in |
| GET | `/wishlist` | Signed in |
| POST | `/wishlist/items` | Signed in |
| DELETE | `/wishlist/items/{productID}` | Signed in |
| POST, GET | `/orders` | Signed in |
| GET | `/orders/{id}`, `/orders/{id}/events` | Buyer, seller on the order, or admin |
| POST | `/orders/{id}/cancel`, `/orders/{id}/deliver` | Buyer or admin |
| POST | `/orders/{id}/ship` | Seller on the order or admin |
| POST | `/orders/{id}/refund` | Admin |
| GET | `/orders/{id}/chat` | Buyer, seller on the order, or admin |

Add a cart item with `product_id` and `quantity`. Update a cart item with
`quantity`. Create an order from the bag with an optional `coupon_code`. The
chat endpoint upgrades to a WebSocket and sends `message` and `order_status`
events.

## Payments, coupons, and administration

| Method | Route | Access |
| --- | --- | --- |
| POST | `/orders/{id}/pay` | Buyer |
| GET | `/payments/verify/{reference}` | Buyer or admin |
| POST | `/webhooks/paystack` | Paystack signature required |
| GET, POST | `/coupons` | Admin |
| PATCH | `/coupons/{id}` | Admin |
| POST | `/coupons/validate` | Signed in |
| GET | `/admin/users`, `/admin/orders` | Admin |
| PUT | `/admin/users/{id}/role` | Admin |
