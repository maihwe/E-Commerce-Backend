import '@fontsource-variable/dm-sans/wght.css';
import '@fontsource/instrument-serif/latin-400.css';
import '@fontsource/instrument-serif/latin-400-italic.css';
import './styles.css';

import { Search, ShoppingBag, UserRound } from 'lucide-react';
import { StrictMode, useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import {
  BrowserRouter,
  Link,
  NavLink,
  Route,
  Routes,
  useLocation,
  useNavigate,
} from 'react-router-dom';
import Account from './Account.jsx';
import Cart from './Cart.jsx';
import Catalog from './Catalog.jsx';
import Product from './Product.jsx';
import StudyKit from './StudyKit.jsx';
import { catalogParams, request, useResource } from './api.js';
import { registerStorefrontWorker, useInstallMart } from './install.js';
import { MissingPage } from './shared.jsx';

function Header({ user, itemCount }) {
  const location = useLocation();
  const navigate = useNavigate();
  const params = new URLSearchParams(
    location.pathname === '/' ? location.search : '',
  );

  function search(event) {
    event.preventDefault();
    const query = new FormData(event.currentTarget).get('q').trim();
    navigate({
      pathname: '/',
      search: catalogParams(params, { q: query, page: '' }).toString(),
    });
  }

  return (
    <header className="header">
      <div className="header-inner">
        <Link className="brand" to="/" aria-label="Mart home">
          <span className="brand-icon">
            <ShoppingBag size={22} aria-hidden="true" />
          </span>{' '}
          mart<span className="brand-period">.</span>
        </Link>
        <form className="search" onSubmit={search} role="search">
          <Search size={19} aria-hidden="true" />
          <input
            key={params.get('q')}
            name="q"
            type="search"
            placeholder="Search the catalog"
            aria-label="Search the catalog"
            defaultValue={params.get('q') ?? ''}
          />
          <button type="submit">Search</button>
        </form>
        <nav className="header-actions" aria-label="Account and bag">
          <NavLink to="/account" end>
            <UserRound size={20} aria-hidden="true" />
            <span>{user ? 'Account' : 'Sign in'}</span>
          </NavLink>
          {!user && (
            <NavLink to="/account/signup" className="header-signup">
              Sign up
            </NavLink>
          )}
          <NavLink to="/cart">
            <ShoppingBag size={20} aria-hidden="true" />
            <span>Bag</span>
            <span className="bag-count">{itemCount}</span>
          </NavLink>
        </nav>
      </div>
    </header>
  );
}

function Store({ user, setUser, session, installMart }) {
  const categories = useResource('/categories');
  const cartResource = useResource(user ? '/cart' : null);
  const [updatedCart, setUpdatedCart] = useState(null);
  const [updatingCart, setUpdatingCart] = useState(false);
  const cart = updatedCart ?? cartResource.data;
  const { pathname, hash } = useLocation();

  useEffect(() => {
    if (!hash) window.scrollTo(0, 0);
  }, [pathname, hash]);

  async function changeCart(path, options) {
    setUpdatingCart(true);
    try {
      setUpdatedCart(await request(path, options));
    } catch (error) {
      if (error.status === 401) setUser(null);
      throw error;
    } finally {
      setUpdatingCart(false);
    }
  }

  return (
    <>
      <a className="skip-link" href="#main">
        Skip to main content
      </a>
      <Header user={user} itemCount={cart?.item_count ?? 0} />
      <main id="main" className="shell" tabIndex={-1}>
        <Routes>
          <Route
            index
            element={
              <Catalog categories={categories} installMart={installMart} />
            }
          />
          <Route
            path="study-kit"
            element={
              <StudyKit
                user={user}
                changeCart={changeCart}
                updatingCart={updatingCart}
              />
            }
          />
          <Route
            path="products/:id"
            element={
              <Product
                categories={categories}
                user={user}
                cart={cart}
                changeCart={changeCart}
                updatingCart={updatingCart}
              />
            }
          />
          <Route
            path="cart"
            element={
              session.pending ? (
                <p className="empty page-section" role="status">
                  Checking your account…
                </p>
              ) : (
                <Cart
                  user={user}
                  cart={cart}
                  cartResource={cartResource}
                  changeCart={changeCart}
                  updatingCart={updatingCart}
                />
              )
            }
          />
          <Route
            path="account"
            element={
              session.pending ? (
                <p className="empty page-section" role="status">
                  Checking your account…
                </p>
              ) : (
                <Account key="signin" user={user} setUser={setUser} />
              )
            }
          />
          <Route
            path="account/signup"
            element={
              session.pending ? (
                <p className="empty page-section" role="status">
                  Checking your account…
                </p>
              ) : (
                <Account
                  key="signup"
                  user={user}
                  setUser={setUser}
                  registering
                />
              )
            }
          />
          <Route path="*" element={<MissingPage />} />
        </Routes>
      </main>
      <footer className="footer">
        <div className="footer-inner">
          <Link className="brand" to="/">
            mart<span className="brand-period">.</span>
          </Link>
          <p>Prices in Nigerian naira.</p>
          <a href="/shop">HTML storefront</a>
        </div>
      </footer>
    </>
  );
}

function App() {
  const session = useResource('/me');
  const installMart = useInstallMart();
  const [override, setUser] = useState(undefined);
  const user = override === undefined ? session.data : override;
  return (
    <Store
      key={user?.id ?? 'guest'}
      user={user}
      setUser={setUser}
      session={session}
      installMart={installMart}
    />
  );
}

registerStorefrontWorker();

createRoot(document.getElementById('root')).render(
  <StrictMode>
    <BrowserRouter basename={import.meta.env.BASE_URL}>
      <App />
    </BrowserRouter>
  </StrictMode>,
);
