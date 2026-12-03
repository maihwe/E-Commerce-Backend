import {
  ArrowDown,
  ArrowLeft,
  ArrowRight,
  ChevronDown,
  Download,
} from 'lucide-react';
import { Link, useSearchParams } from 'react-router-dom';
import { catalogParams, money, useResource } from './api.js';
import { LoadError, ProductPhoto, useTitle } from './shared.jsx';

function ProductCard({ product, category }) {
  return (
    <article className="product-card">
      <Link
        className="product-link"
        to={`/products/${product.id}`}
        aria-label={product.name}
      >
        <div className="product-photo">
          <ProductPhoto product={product} />
        </div>
        <div className="product-card-copy">
          {category && <p className="product-category">{category}</p>}
          <h3>{product.name}</h3>
          <div className="product-card-bottom">
            <p>{money(product.price, product.currency)}</p>
            <span className="product-arrow" aria-hidden="true">
              <ArrowRight size={17} />
            </span>
          </div>
        </div>
      </Link>
    </article>
  );
}

function InstallMart({ show, install }) {
  if (!show) return null;
  if (install) {
    return (
      <button type="button" className="hero-install" onClick={install}>
        <Download size={17} aria-hidden="true" /> Install Mart
      </button>
    );
  }
  return (
    <details className="hero-install-help">
      <summary className="hero-install">
        <Download size={17} aria-hidden="true" /> Install Mart
      </summary>
      <p>
        Use your browser’s install option. On iPhone, open Mart in Safari and
        tap Share, then Add to Home Screen.
      </p>
    </details>
  );
}

export default function Catalog({ categories, installMart }) {
  const [params, setParams] = useSearchParams();
  const query = params.get('q') || '';
  const category = params.get('category_slug') || '';
  const sort = params.get('sort') || '';
  const page = params.get('page') || '';
  const filters = catalogParams('', {
    q: query,
    category_slug: category,
    sort,
    page,
    per_page: 12,
  });
  const products = useResource(`/products?${filters}`);
  const categoryList = categories.data ?? [];
  const selectedCategory = categoryList.find((item) => item.slug === category);
  const unfiltered = !query && !category;
  const heading = query
    ? `Results for “${query}”`
    : (selectedCategory?.name ?? 'Explore the catalog');

  useTitle(
    query
      ? 'Search results'
      : (selectedCategory?.name ?? 'Everyday marketplace'),
  );

  function changeFilters(changes) {
    setParams(catalogParams(params, { page: '', ...changes }));
    if (changes.page) document.getElementById('catalog').scrollIntoView();
  }

  return (
    <>
      {unfiltered && (
        <section className="hero" aria-labelledby="hero-title">
          <div className="hero-copy">
            <h1 id="hero-title">
              Good finds for <em>everyday life.</em>
            </h1>
            <p>
              From everyday tech to thoughtful touches for home, find something
              that fits your day.
            </p>
            <div className="hero-actions">
              <Link to="/study-kit" className="button primary">
                Build a study kit <ArrowRight size={17} aria-hidden="true" />
              </Link>
              <a href="#catalog" className="button outline">
                Browse the catalog <ArrowDown size={17} aria-hidden="true" />
              </a>
            </div>
            <InstallMart {...installMart} />
          </div>
          <img
            className="hero-image"
            src="/shop/static/img/hero.jpg"
            alt="Copper cookware arranged on a market stall"
            fetchPriority="high"
          />
        </section>
      )}

      <section id="catalog" className="catalog" aria-labelledby="catalog-title">
        <nav className="category-nav" aria-label="Product categories">
          <button
            className="chip"
            aria-pressed={!category}
            onClick={() => changeFilters({ category_slug: '' })}
          >
            All products
          </button>
          {categoryList.map((item) => (
            <button
              key={item.id}
              className="chip"
              aria-pressed={category === item.slug}
              onClick={() => changeFilters({ category_slug: item.slug })}
            >
              {item.name}
            </button>
          ))}
          {categories.error && (
            <button className="chip" onClick={categories.retry}>
              Reload categories
            </button>
          )}
        </nav>

        <div className="catalog-heading">
          <div>
            {unfiltered ? (
              <h2 id="catalog-title">{heading}</h2>
            ) : (
              <h1 id="catalog-title">{heading}</h1>
            )}
            {products.data && (
              <p role="status">
                {products.data.total}{' '}
                {products.data.total === 1 ? 'product' : 'products'}
              </p>
            )}
          </div>
          <label className="sort-control">
            <span>Sort by</span>
            <select
              value={sort}
              onChange={(event) => changeFilters({ sort: event.target.value })}
            >
              <option value="">Newest first</option>
              <option value="price_asc">Lowest price</option>
              <option value="price_desc">Highest price</option>
              <option value="rating">Highest rated</option>
            </select>
            <ChevronDown size={15} aria-hidden="true" />
          </label>
        </div>

        {products.pending && (
          <p className="empty" role="status">
            Loading products…
          </p>
        )}
        {products.error && (
          <LoadError retry={products.retry}>
            The catalog could not be loaded.
          </LoadError>
        )}
        {products.data && (
          <>
            {products.data.data?.length ? (
              <div className="product-grid">
                {products.data.data.map((product) => (
                  <ProductCard
                    key={product.id}
                    product={product}
                    category={
                      categoryList.find(
                        (item) => item.id === product.category_id,
                      )?.name
                    }
                  />
                ))}
              </div>
            ) : (
              <div className="empty">
                <p>
                  {query || category
                    ? 'No products match your filters.'
                    : 'There are no listings yet.'}
                </p>
                {(query || category) && (
                  <Link to="/" className="button outline">
                    Clear filters
                  </Link>
                )}
              </div>
            )}
            {(products.data.total_pages > 1 || products.data.page > 1) && (
              <nav className="pagination" aria-label="Catalog pages">
                <button
                  className="button outline"
                  disabled={products.data.page <= 1}
                  onClick={() =>
                    changeFilters({
                      page: Math.min(
                        products.data.page - 1,
                        products.data.total_pages,
                      ),
                    })
                  }
                >
                  <ArrowLeft size={17} aria-hidden="true" /> Previous
                </button>
                <span>
                  Page {products.data.page} of {products.data.total_pages}
                </span>
                <button
                  className="button outline"
                  disabled={products.data.page >= products.data.total_pages}
                  onClick={() =>
                    changeFilters({ page: products.data.page + 1 })
                  }
                >
                  Next <ArrowRight size={17} aria-hidden="true" />
                </button>
              </nav>
            )}
          </>
        )}
      </section>
    </>
  );
}
