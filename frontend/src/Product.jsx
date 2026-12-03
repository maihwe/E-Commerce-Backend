import { ArrowLeft, ArrowRight, ShoppingBag, Star } from 'lucide-react';
import { useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { money, useResource } from './api.js';
import { LoadError, MissingPage, ProductPhoto, useTitle } from './shared.jsx';

function ProductDetails({
  product,
  category,
  user,
  cart,
  changeCart,
  updatingCart,
}) {
  const [notice, setNotice] = useState(null);
  const available = product.is_active && product.stock_available > 0;
  const bagQuantity =
    cart?.items?.find((item) => item.product_id === product.id)?.quantity ?? 0;
  const bagHasAllStock = bagQuantity >= product.stock_available;
  useTitle(product.name);

  async function addToCart() {
    setNotice(null);
    try {
      await changeCart('/cart/items', {
        method: 'POST',
        body: { product_id: product.id, quantity: 1 },
      });
      setNotice({ added: true });
    } catch (error) {
      setNotice({ error: error.message });
    }
  }

  return (
    <div className="page-section">
      <Link className="back-link" to="/">
        <ArrowLeft size={18} aria-hidden="true" /> Back to catalog
      </Link>
      <article className="product-detail">
        <div className="detail-photo">
          <ProductPhoto product={product} eager />
        </div>
        <div className="detail-copy">
          {category && (
            <Link
              className="product-category"
              to={`/?${new URLSearchParams({ category_slug: category.slug })}`}
            >
              {category.name}
            </Link>
          )}
          <h1>{product.name}</h1>
          <p className="detail-price">
            {money(product.price, product.currency)}
          </p>
          {product.description && (
            <p className="product-description">{product.description}</p>
          )}
          <p className={`availability ${available ? 'in-stock' : ''}`}>
            <span aria-hidden="true" />{' '}
            {available
              ? `${product.stock_available} in stock`
              : 'Currently unavailable'}
          </p>
          {available &&
            (user ? (
              bagHasAllStock ? (
                <Link className="button outline" to="/cart">
                  View bag <ArrowRight size={17} aria-hidden="true" />
                </Link>
              ) : (
                <button
                  className="button primary"
                  disabled={updatingCart}
                  onClick={addToCart}
                >
                  <ShoppingBag size={18} aria-hidden="true" />{' '}
                  {updatingCart ? 'Adding…' : 'Add to bag'}
                </button>
              )
            ) : (
              <Link
                className="button primary"
                to="/account"
                state={{ returnTo: `/products/${product.id}` }}
              >
                <ShoppingBag size={18} aria-hidden="true" /> Sign in to add to
                bag
              </Link>
            ))}
          {notice?.added && (
            <p className="inline-status" role="status">
              Added to your bag.{' '}
              <Link to="/cart">
                View bag <ArrowRight size={15} aria-hidden="true" />
              </Link>
            </p>
          )}
          {notice?.error && (
            <p className="form-error" role="alert">
              {notice.error}
            </p>
          )}
          <a className="reviews-link" href={`/shop/products/${product.id}`}>
            <Star size={18} aria-hidden="true" />
            {product.review_count > 0
              ? `${product.average_rating.toFixed(1)} / 5 · ${product.review_count} reviews`
              : 'View reviews'}
            <ArrowRight size={15} aria-hidden="true" />
          </a>
        </div>
      </article>
    </div>
  );
}

export default function Product({ categories, ...props }) {
  const { id } = useParams();
  const validID = /^[1-9][0-9]*$/.test(id);
  const product = useResource(validID ? `/products/${id}` : null);
  useTitle('Product details');

  if (!validID || product.error?.status === 404) return <MissingPage />;
  if (product.pending)
    return (
      <p className="empty page-section" role="status">
        Loading product…
      </p>
    );
  if (product.error)
    return (
      <div className="page-section">
        <LoadError retry={product.retry}>
          The product could not be loaded.
        </LoadError>
      </div>
    );

  const category = categories.data?.find(
    (item) => item.id === product.data.category_id,
  );
  return (
    <ProductDetails
      key={id}
      product={product.data}
      category={category}
      {...props}
    />
  );
}
