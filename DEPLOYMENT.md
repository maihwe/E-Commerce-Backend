# Deploy on Render

The repository includes a production Docker image and a Render Blueprint for
one web service and one private PostgreSQL database. The same service builds and
serves the React storefront, Go API, HTML checkout, and order chat. Online
payments start disabled.

The selected compute plans currently cost about $7/month for the web service
and $6/month for PostgreSQL. Database storage is billed separately (currently
$0.30/GB/month); the Blueprint starts with 1 GB. Review Render's final estimate
before creating resources. See https://render.com/pricing.

## Create the deployment

1. Wait for all GitHub CI jobs, including the production container check, to
   pass on `main`.
2. Open https://render.com/deploy?repo=https://github.com/maihwe/E-Commerce-Backend.
3. Sign in to Render, connect the GitHub repository, and review the Blueprint.
   It creates `ecommerce-backend` and `ecommerce-db` in Frankfurt.
4. Review the paid plans and billing estimate, then approve resource creation.
5. Open the web service's URL after the deployment becomes healthy. `/health`
   checks PostgreSQL connectivity, `/store/` opens React, and `/shop` opens the
   HTML storefront.

No sudo, system PostgreSQL installation, or local Docker daemon is required.
GitHub CI builds and boots the image before Render deploys it. Future commits
deploy automatically only after CI passes.

## Set up the shop

The production database starts empty except for categories. The development
database and its demo account are not uploaded to Render.

1. Register your own account in the deployed shop using a private password.
   Choose seller if you will manage listings.
2. In the Render web service's Shell, run:

   ```sh
   /app/promote your-email@example.com
   ```

   This bootstraps the first administrator. Refresh the browser to see Admin.
3. Create real listings and stock through Sell. To import the repository's
   sample listings instead, run this from your laptop's repository:

   ```sh
   python3 scripts/seed_remote.py
   ```

   It asks for the deployed URL and your account credentials without putting
   the password into shell history. Sample prices and stock are demo values;
   review them before opening the shop to customers.
4. After importing sample products, trigger a manual redeploy in Render so the
   committed photographs attach to their matching product slugs.

Photographs are included in the Docker image and survive redeployments as
versioned files. Add new images to `pictures/` and commit them before deploying.
Files added to a running container are temporary; there is no image upload UI.

## Verify and share the public demo

After seeding and redeploying, run this check using the HTTPS origin from the
Render dashboard.

```sh
python3 scripts/deployment_smoke.py public https://YOUR-RENDER-HOST
```

The check verifies that the default page serves React, the catalog API returns
listings, a product photo loads, and direct product links open the app. Open
`/store/` in a private browser window and try search, sign-in, and adding an item
to the bag. Add the verified `/store/` URL near the top of [README.md](README.md)
as **Live demo** and set it as the GitHub repository's website.

## Enable password reset email

Verify a sending domain in Resend and create a sending API key. Add these three
environment variables to the web service and redeploy.

| Variable | Value |
| --- | --- |
| `PUBLIC_BASE_URL` | The public HTTPS origin shown by Render, without `/store/` |
| `PASSWORD_RESET_FROM` | A sender on the verified domain, such as `accounts@example.com` |
| `RESEND_API_KEY` | The sending API key, saved as a secret in Render |

Test **Forgot password?** with an account you control. The emailed link expires
after 30 minutes and can be used once. For local testing, apply the latest
migrations and set `PUBLIC_BASE_URL=http://localhost:8080` with the sender and key.

## Paystack while activation is pending

Nigeria is supported by Paystack. If the dashboard is available, use its test
credentials on a staging service to test the integration while activation is
pending. For an activation rejection, follow the dashboard's requested
corrections and contact https://support.paystack.com with the exact message.
Merchant approval happens in Paystack, independently of Render.

The production Blueprint sets `PAYMENTS_ENABLED=false`. Keep it disabled while
the account is unresolved; buyers can browse and save pending orders.

Once the account is activated:

1. Add the complete live secret key as `PAYSTACK_SECRET_KEY` in Render's secret
   environment settings. Never put it in Git or the chat.
2. Configure the webhook URL in Paystack:
   `https://YOUR-RENDER-HOST/webhooks/paystack`.
3. Configure the return URL as `https://YOUR-RENDER-HOST/shop/orders`.
4. Test payment confirmation, duplicate delivery, cancellation, stock handling,
   and your refund procedure on staging before enabling live checkout.
5. Set `PAYMENTS_ENABLED=true` on production and redeploy when ready. Production
   refuses test-key payment configuration.

Refunds and payments received after cancellation or insufficient stock require
operator reconciliation. This application records completed external refunds;
it does not automatically send refunds through Paystack.

## Operations

- Hosted cookies use Secure and HttpOnly flags. Sessions are stored as hashes in
  PostgreSQL and survive service restarts. Sign-in has account-level throttling.
- Browser chat defaults to the same origin. Set `CHAT_ALLOWED_ORIGINS` only if
  you intentionally allow additional browser origins.
- Render provides HTTPS. Hosted database connections require TLS, including
  the internal connection's self-signed certificate mode supported by Render.
- Migrations run before deployment and at hosted startup. They track completed
  files and never rebuild an existing database without migration history.
- Keep one web instance while chat broadcasting is process-local. Add shared
  pub/sub before scaling to multiple instances.
- Use Render's paid database backups and test recovery before accepting live
  orders. Monitor service errors, database storage, and payment discrepancies.
- `ANTHROPIC_API_KEY` remains optional; picture display works without it.

Official references: https://render.com/docs/blueprint-spec,
https://render.com/docs/postgresql-creating-connecting,
https://render.com/docs/free.
