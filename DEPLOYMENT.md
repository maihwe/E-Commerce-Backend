# Deploy Mart on Render

The Blueprint creates a Docker web service and a private PostgreSQL database.
The configured plans cost about **$13 per month plus database storage**. Check
Render’s estimate before creating the resources. [Render pricing](https://render.com/pricing)

## Create the deployment

1. Wait for the GitHub CI run on `main` to pass. [GitHub Actions](https://github.com/maihwe/E-Commerce-Backend/actions)
2. Sign in to Render, connect the GitHub repository, and approve the Blueprint.
   If the service already exists, open it in your Render dashboard. [Deploy to Render](https://render.com/deploy?repo=https://github.com/maihwe/E-Commerce-Backend)
3. When the service is **Live**, copy its HTTPS origin from the dashboard.
   Open `/health` on that origin to check PostgreSQL connectivity and `/store/`
   to open the storefront.

Render applies migrations and deploys future changes after GitHub checks pass.
The Blueprint serves the storefront and API together and starts with online
payments turned off. Shoppers can still place pending orders.

## Set up the shop

The hosted database starts with categories. Import the sample products so
visitors can try the study-kit builder.

1. Open `/shop/register` on the Render site. Create a seller account with your
   own email and password.
2. From the local repository, run the following command. Enter the Render
   HTTPS origin, seller email, and password when prompted.

   ```sh
   python3 scripts/seed_remote.py
   ```

3. In Render, choose **Manual Deploy → Deploy latest commit** so the server
   attaches the 36 products’ photos at startup. Commit new photos under
   `pictures/` before redeploying. [Product photos](pictures/README.md)

The seller account can seed and manage listings. To enable admin features,
promote your own account from the Render service’s **Shell**.

```sh
/app/promote your-email@example.com
```

## Verify and share the public demo

Replace the example host with the HTTPS origin from your Render dashboard.

```sh
python3 scripts/deployment_smoke.py public https://YOUR-RENDER-HOST
```

Open `/store/` in a private browser window to check that visitors can browse the
catalog without an account. Then try **Build a study kit** and a budget of
₦60,000. Test **Install Mart** in a regular browser window. Add the verified
public `/store/` link near the top of the README as **Live demo**. [Project README](README.md)

## Enable password reset email

Verify a sending domain in Resend, create a sending API key, and set the
following environment variables on the Render web service.

| Variable | Value |
| --- | --- |
| `PUBLIC_BASE_URL` | The Render HTTPS origin, such as `https://mart.example.com`. |
| `PASSWORD_RESET_FROM` | A sender on the verified domain, such as `accounts@example.com`. |
| `RESEND_API_KEY` | The sending API key, stored as a secret in Render. |

Redeploy and test **Forgot password?** with an account you control. Links
expire in 30 minutes and work once. For local email testing, apply the latest
migrations and use `PUBLIC_BASE_URL=http://localhost:8080` with the sender and key.

## Enable online payments

For a public demo, use the Blueprint’s `PAYMENTS_ENABLED=false`. When Paystack
approves your merchant account and you have tested payment and refund flows on
staging, configure production as follows.

1. Save the approved live key in Render as the `PAYSTACK_SECRET_KEY` secret.
2. Set the Paystack webhook to `https://YOUR-RENDER-HOST/webhooks/paystack`
   and the return URL to `https://YOUR-RENDER-HOST/shop/orders`.
3. Set `PAYMENTS_ENABLED=true` on Render and redeploy.

Complete refunds in Paystack and record them in Mart. Reconcile payments made
after cancellation or after stock runs out with the payment provider.

## Operations

- Hosted deployments require a TLS connection to PostgreSQL. Session hashes
  persist in the database across restarts.
- Use one web instance for live chat. Multi-instance chat requires shared
  pub/sub. Set `CHAT_ALLOWED_ORIGINS` only for additional trusted browser origins.
- Use database backups and test restoring them before accepting live orders.
  Monitor service errors and payment discrepancies. [Render PostgreSQL docs](https://render.com/docs/postgresql-creating-connecting)
