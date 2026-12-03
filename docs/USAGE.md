# Use Mart

Open `/store/` on your running site for the React storefront. The HTML shop
at `/shop` also gives you access to checkout, saved products, orders, selling,
and administration. Your sign-in and bag carry between the two. [Run locally](../README.md#run-locally) · [Deploy on Render](../DEPLOYMENT.md)

## Create an account

Choose **Sign up** on the React storefront to create a shopper account. To
sell, open `/shop/register` and select **Sell things** at sign-up. Use
**Forgot password?** on the sign-in page if you need a new password. Reset
emails require the shop owner to configure a sender. [Email setup](../DEPLOYMENT.md#enable-password-reset-email)

## Shop

1. Search the catalog or select a category. Open a listing to see the price,
   stock, and description. Choose **Add to bag** when signed in.
2. To buy a kit, open **Build a study kit**, enter your budget, and choose a
   notebook, annotation supplies, and a power bank. Mart updates the subtotal
   as you swap items. Choose **Add kit to bag** when all three options are in
   stock and fit the budget.
3. Open the **Bag**. Change quantities if needed, then choose **Continue to
   checkout**. Enter a discount code if you have one and select **Place order**.
4. In **Orders**, open the order to see its status, payment options, and
   conversation. Use **Pay with Paystack** when online payments are enabled.
   In demo mode, an order can stay pending and the shopper can still open its
   history and conversation.

On a product page in the HTML shop, **Save for later** adds it to **Saved**.
After an order is delivered, you can review its products from their product
pages. Use **Confirm delivery** on a shipped order to record that you received it.

## Sell

1. Open **Sell** or go to `/shop/seller`. Choose **Create listing**, select a
   category, and enter the product’s name, description, and price in naira.
2. Open **Edit / restock** after saving the listing. Enter the available units
   and choose **Add stock**. The page shows the inventory history.
3. From **Orders to fulfil**, open a paid order and choose **Mark as shipped**
   when it leaves. Use the order conversation to communicate with the buyer.
4. Choose **Withdraw** to hide a listing from the catalog. Order history
   retains the items sold under the listing.

The operator adds product photos under `pictures/` and restarts or redeploys
Mart to attach them. [Product photos](../pictures/README.md)

## Administer the shop

Sign in as an administrator, then open **Admin** at `/shop/admin`. Use
**Accounts** to update roles, **Discounts** to create or disable codes, and
**Categories** to add catalog categories. **Orders** shows orders across the
shop. To record a refund, complete it in Paystack, then open the order in Mart
and choose **Record a completed refund**.

To set up the first admin locally, create the account and run this from the
repository root with that account’s email.

```sh
. ~/ecb-env.sh
go run ./database/promote your-email@example.com
```

On Render, use the command in the web service’s Shell. [Render admin setup](../DEPLOYMENT.md#set-up-the-shop)

## Install Mart

From the React homepage, choose **Install Mart** in a compatible browser. On
iPhone, open Mart in Safari and choose **Share → Add to Home Screen**. Use the
public HTTPS address if you are installing on a different device. You can open
the HTML checkout, orders, and dashboards inside the installed app. The React
storefront shows a reconnect screen if the connection drops.
[Verify the hosted demo](../DEPLOYMENT.md#verify-and-share-the-public-demo)
