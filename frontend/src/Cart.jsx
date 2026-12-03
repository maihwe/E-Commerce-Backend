import {
  ArrowLeft,
  ArrowRight,
  Minus,
  Plus,
  ShoppingBag,
  Trash2,
} from 'lucide-react';
import { useState } from 'react';
import { Link } from 'react-router-dom';
import { money } from './api.js';
import { LoadError, ProductPhoto, useTitle } from './shared.jsx';

export default function Cart({
  user,
  cart,
  cartResource,
  changeCart,
  updatingCart,
}) {
  const [error, setError] = useState('');
  useTitle('Shopping bag');

  async function updateItem(item, quantity) {
    setError('');
    try {
      await changeCart(
        `/cart/items/${item.product_id}`,
        quantity === 0
          ? { method: 'DELETE' }
          : { method: 'PATCH', body: { quantity } },
      );
    } catch (failure) {
      setError(failure.message);
    }
  }

  const items = cart?.items ?? [];
  const hasUnavailableItems = items.some(
    (item) => !item.product.is_active || item.quantity > item.stock_available,
  );
  return (
    <section className="page-section">
      <Link className="back-link" to="/">
        <ArrowLeft size={18} aria-hidden="true" /> Back to catalog
      </Link>
      <h1>Your bag</h1>
      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}
      {!user && (
        <div className="empty">
          <p>Sign in to see your saved bag.</p>
          <Link
            className="button primary"
            to="/account"
            state={{ returnTo: '/cart' }}
          >
            Sign in
          </Link>
        </div>
      )}
      {user && !cart && cartResource.pending && (
        <p className="empty" role="status">
          Loading your bag…
        </p>
      )}
      {user && !cart && cartResource.error && (
        <LoadError retry={cartResource.retry}>
          Your bag could not be loaded.
        </LoadError>
      )}
      {cart && items.length === 0 && (
        <div className="empty">
          <ShoppingBag size={26} aria-hidden="true" />
          <p>Your bag is empty.</p>
          <Link className="button primary" to="/">
            Browse the catalog
          </Link>
        </div>
      )}
      {items.length > 0 && (
        <div className="cart-layout" aria-busy={updatingCart}>
          <ul className="cart-list">
            {items.map((item) => (
              <li className="cart-item" key={item.product_id}>
                <div className="cart-photo">
                  <ProductPhoto product={item.product} />
                </div>
                <div>
                  <Link
                    className="cart-product"
                    to={`/products/${item.product_id}`}
                  >
                    {item.product.name}
                  </Link>
                  <p>{money(item.product.price, item.product.currency)} each</p>
                  {(!item.product.is_active ||
                    item.quantity > item.stock_available) && (
                    <p className="stock-warning">
                      {item.product.is_active
                        ? `Only ${item.stock_available} available`
                        : 'Listing unavailable'}
                    </p>
                  )}
                  <div className="cart-actions">
                    <div className="quantity">
                      <button
                        disabled={updatingCart || item.quantity <= 1}
                        onClick={() => updateItem(item, item.quantity - 1)}
                        aria-label={`Decrease quantity of ${item.product.name}`}
                      >
                        <Minus size={15} aria-hidden="true" />
                      </button>
                      <span aria-label="Quantity">{item.quantity}</span>
                      <button
                        disabled={
                          updatingCart ||
                          !item.product.is_active ||
                          item.quantity >= item.stock_available
                        }
                        onClick={() => updateItem(item, item.quantity + 1)}
                        aria-label={`Increase quantity of ${item.product.name}`}
                      >
                        <Plus size={15} aria-hidden="true" />
                      </button>
                    </div>
                    <button
                      className="remove"
                      disabled={updatingCart}
                      onClick={() => updateItem(item, 0)}
                      aria-label={`Remove ${item.product.name}`}
                    >
                      <Trash2 size={16} aria-hidden="true" /> Remove
                    </button>
                  </div>
                </div>
                <strong>{money(item.line_total, item.product.currency)}</strong>
              </li>
            ))}
          </ul>
          <aside className="cart-summary" aria-label="Order summary">
            <h2>Summary</h2>
            <div className="subtotal">
              <span>Subtotal</span>
              <strong>{money(cart.subtotal)}</strong>
            </div>
            {hasUnavailableItems ? (
              <p>Update unavailable items to continue to checkout.</p>
            ) : (
              <a className="button primary" href="/shop/cart">
                Continue to checkout <ArrowRight size={18} aria-hidden="true" />
              </a>
            )}
          </aside>
        </div>
      )}
    </section>
  );
}
