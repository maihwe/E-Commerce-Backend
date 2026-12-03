import { ArrowRight } from 'lucide-react';
import { useState } from 'react';
import { NavLink, useLocation, useNavigate } from 'react-router-dom';
import { request } from './api.js';
import { useTitle } from './shared.jsx';

export default function Account({ user, setUser, registering = false }) {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState('');
  const location = useLocation();
  const navigate = useNavigate();
  const title = user ? 'Your account' : registering ? 'Sign up' : 'Sign in';
  useTitle(title);

  async function submit(event) {
    event.preventDefault();
    setError('');
    setPending(true);
    const { email, password, name } = Object.fromEntries(
      new FormData(event.currentTarget),
    );
    let registered = false;
    try {
      if (registering) {
        await request('/register', {
          method: 'POST',
          body: { email, password, name },
        });
        registered = true;
      }
      const account = await request('/login', {
        method: 'POST',
        body: { email, password },
      });
      const returnTo = location.state?.returnTo;
      setUser(account);
      if (
        typeof returnTo === 'string' &&
        (/^\/(cart|products\/[1-9][0-9]*)$/.test(returnTo) ||
          /^\/study-kit(\?[^#]*)?$/.test(returnTo))
      ) {
        navigate(returnTo, { replace: true });
      } else if (registering) {
        navigate('/account', { replace: true });
      }
    } catch (failure) {
      setError(
        registered
          ? 'Your account was created. Please sign in to continue.'
          : failure.message,
      );
    } finally {
      setPending(false);
    }
  }

  async function signOut() {
    setError('');
    setPending(true);
    try {
      await request('/logout', { method: 'POST' });
      setUser(null);
      navigate('/', { replace: true });
    } catch (failure) {
      setError(failure.message);
    } finally {
      setPending(false);
    }
  }

  return (
    <section className="account-card page-section">
      <h1>{title}</h1>
      {!user && (
        <nav className="account-nav" aria-label="Account options">
          <NavLink to="/account" end state={location.state}>
            Sign in
          </NavLink>
          <NavLink to="/account/signup" state={location.state}>
            Sign up
          </NavLink>
          <a href="/shop/forgot-password">Forgot password?</a>
        </nav>
      )}
      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}
      {user ? (
        <>
          <p className="account-name">{user.name}</p>
          <p>{user.email}</p>
          <div className="account-links">
            <a href="/shop/orders">
              Orders <ArrowRight size={16} aria-hidden="true" />
            </a>
            <a href="/shop/wishlist">
              Saved products <ArrowRight size={16} aria-hidden="true" />
            </a>
            {(user.role === 'seller' || user.role === 'admin') && (
              <a href="/shop/seller">
                Seller dashboard <ArrowRight size={16} aria-hidden="true" />
              </a>
            )}
            {user.role === 'admin' && (
              <a href="/shop/admin">
                Admin dashboard <ArrowRight size={16} aria-hidden="true" />
              </a>
            )}
          </div>
          <button
            className="button outline"
            disabled={pending}
            onClick={signOut}
          >
            {pending ? 'Signing out…' : 'Sign out'}
          </button>
        </>
      ) : (
        <form className="account-form" onSubmit={submit}>
          {registering && (
            <label>
              Name{' '}
              <input name="name" autoComplete="name" required maxLength={200} />
            </label>
          )}
          <label>
            Email{' '}
            <input
              type="email"
              name="email"
              autoComplete="email"
              maxLength={254}
              required
            />
          </label>
          <label>
            Password{' '}
            <input
              type="password"
              name="password"
              autoComplete={registering ? 'new-password' : 'current-password'}
              minLength={registering ? 8 : undefined}
              required
            />
          </label>
          <button className="button primary" type="submit" disabled={pending}>
            {pending ? 'Please wait…' : title}{' '}
            <ArrowRight size={18} aria-hidden="true" />
          </button>
        </form>
      )}
    </section>
  );
}
