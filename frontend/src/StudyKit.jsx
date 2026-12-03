import { ArrowLeft, ArrowRight, ShoppingBag } from 'lucide-react';
import { useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { money, useResource } from './api.js';
import { LoadError, ProductPhoto, useTitle } from './shared.jsx';

function toKobo(amount) {
  return Math.round(Number(amount) * 100);
}

function total(products) {
  return products.reduce(
    (sum, product) => sum + (product ? toKobo(product.price) : 0),
    0,
  );
}

function StudyKitItem({ slot, chosen, onChange, disabled }) {
  const hasStock = slot.products.some((product) => product.stock_available > 0);

  return (
    <article className="kit-item">
      <h2>
        <label htmlFor={`kit-${slot.key}`}>{slot.label}</label>
      </h2>
      <div className="kit-photo">
        {chosen ? (
          <ProductPhoto key={chosen.id} product={chosen} />
        ) : (
          <p>Item unavailable</p>
        )}
      </div>
      <select
        id={`kit-${slot.key}`}
        value={chosen?.id ?? ''}
        onChange={onChange}
        disabled={disabled || !hasStock}
      >
        {!chosen && (
          <option value="">
            {hasStock ? 'Choose a replacement' : 'Out of stock'}
          </option>
        )}
        {slot.products.map((product) => (
          <option
            key={product.id}
            value={product.id}
            disabled={product.stock_available <= 0}
          >
            {product.name} · {money(product.price)}
            {product.stock_available <= 0 ? ' · Sold out' : ''}
          </option>
        ))}
      </select>
      {chosen && <p className="kit-item-price">{money(chosen.price)}</p>}
    </article>
  );
}

export default function StudyKit({ user, changeCart, updatingCart }) {
  const kit = useResource('/study-kit');
  const [params, setParams] = useSearchParams();
  const [error, setError] = useState('');
  const [added, setAdded] = useState(false);
  const budget = params.get('budget') ?? '60000';
  const budgetValue = budget.trim();
  const budgetKobo = toKobo(budgetValue.replaceAll(',', ''));
  const validBudget =
    /^(?:\d+|\d{1,3}(?:,\d{3})+)(?:\.\d{0,2})?$/.test(budgetValue) &&
    Number.isSafeInteger(budgetKobo) &&
    budgetKobo > 0;
  const slots = kit.data ?? [];
  const choices = slots.map((slot) =>
    slot.products.filter((product) => product.stock_available > 0),
  );
  const preferred = choices.map((options) => options[0]);
  const cheapest = choices.map((options) =>
    options.reduce(
      (best, option) => (!best || option.price < best.price ? option : best),
      null,
    ),
  );
  const defaults =
    validBudget && total(preferred) > budgetKobo ? cheapest : preferred;
  const selected = slots.map((slot, index) => {
    const id = params.get(slot.key);
    return id
      ? slot.products.find((option) => String(option.id) === id)
      : defaults[index];
  });
  const missing = slots.filter(
    (_, index) => !(selected[index]?.stock_available > 0),
  );
  const complete = slots.length > 0 && missing.length === 0;
  const subtotal = total(selected);
  const cheapestTotal = total(cheapest);
  const allAvailable = cheapest.every(Boolean);
  const overBudget = validBudget && subtotal > budgetKobo;
  const canAdd = complete && validBudget && !overBudget;
  const returnTo = `/study-kit${params.size ? `?${params}` : ''}`;
  useTitle('Build a study kit');

  function updateParams(update) {
    const next = new URLSearchParams(params);
    update(next);
    setError('');
    setAdded(false);
    setParams(next, { replace: true });
  }

  async function addKit() {
    setError('');
    try {
      await changeCart('/cart/study-kit', {
        method: 'POST',
        body: {
          product_ids: selected.map((product) => product.id),
          budget_kobo: budgetKobo,
          subtotal_kobo: subtotal,
        },
      });
      setAdded(true);
    } catch (failure) {
      setError(failure.message);
      if (failure.status === 409) kit.retry();
    }
  }

  return (
    <section className="study-kit page-section">
      <Link className="back-link" to="/">
        <ArrowLeft size={18} aria-hidden="true" /> Back to the catalog
      </Link>
      <div className="kit-heading">
        <div>
          <h1>
            Build a <em>study kit.</em>
          </h1>
          <p>
            Pick a notebook, annotation supplies, and portable power within your
            budget.
          </p>
        </div>
        <label className="kit-budget" htmlFor="kit-budget">
          Your budget
          <span>
            <span aria-hidden="true">₦</span>
            <input
              id="kit-budget"
              inputMode="decimal"
              maxLength={15}
              value={budget}
              disabled={updatingCart}
              onChange={(event) =>
                updateParams((next) => next.set('budget', event.target.value))
              }
            />
          </span>
        </label>
      </div>

      {error && (
        <p role="alert" className="form-error">
          {error}
        </p>
      )}
      {kit.pending && (
        <p className="empty" role="status">
          Checking prices and stock…
        </p>
      )}
      {kit.error && (
        <LoadError retry={kit.retry}>
          The study kit could not be loaded.
        </LoadError>
      )}
      {kit.data && (
        <div className="kit-layout">
          <a className="kit-mobile-total" href="#kit-summary-title">
            <span>{complete ? 'Kit subtotal' : 'Selected items'}</span>
            <strong>
              {money(subtotal / 100)}{' '}
              <ArrowRight size={16} aria-hidden="true" />
            </strong>
          </a>
          <div className="kit-items">
            {slots.map((slot, index) => (
              <StudyKitItem
                key={slot.key}
                slot={slot}
                chosen={selected[index]}
                disabled={updatingCart}
                onChange={(event) =>
                  updateParams((next) => next.set(slot.key, event.target.value))
                }
              />
            ))}
          </div>
          <aside className="kit-summary" aria-labelledby="kit-summary-title">
            <h2 id="kit-summary-title" tabIndex={-1}>
              Your kit
            </h2>
            <div className="kit-totals" aria-live="polite">
              <div>
                <span>{complete ? 'Kit subtotal' : 'Selected items'}</span>
                <strong>{money(subtotal / 100)}</strong>
              </div>
              <p>Before delivery</p>
              {!validBudget && (
                <p className="kit-warning">Enter a valid budget in naira.</p>
              )}
              {missing.length > 0 && (
                <p className="kit-warning">
                  You still need{' '}
                  {missing.map((slot) => slot.label.toLowerCase()).join(', ')}.
                </p>
              )}
              {overBudget && (
                <p className="kit-warning">
                  {money((subtotal - budgetKobo) / 100)} over budget.
                </p>
              )}
              {validBudget && allAvailable && cheapestTotal > budgetKobo && (
                <p>
                  The lowest-priced complete kit costs{' '}
                  {money(cheapestTotal / 100)}.
                </p>
              )}
              {canAdd && (
                <p className="kit-within-budget">
                  {money((budgetKobo - subtotal) / 100)} left in your budget.
                </p>
              )}
            </div>
            {overBudget && allAvailable && cheapestTotal <= budgetKobo && (
              <button
                className="button outline"
                disabled={updatingCart}
                onClick={() =>
                  updateParams((next) => {
                    slots.forEach((slot, index) =>
                      next.set(slot.key, cheapest[index].id),
                    );
                  })
                }
              >
                Use lowest-cost options
              </button>
            )}
            {added ? (
              <>
                <p className="kit-within-budget" role="status">
                  Your kit is in the bag.
                </p>
                <Link className="button primary" to="/cart">
                  View bag <ArrowRight size={18} aria-hidden="true" />
                </Link>
              </>
            ) : canAdd && !user ? (
              <Link
                className="button primary"
                to="/account"
                state={{ returnTo }}
              >
                Sign in to add kit <ArrowRight size={18} aria-hidden="true" />
              </Link>
            ) : (
              <button
                className="button primary"
                disabled={!canAdd || updatingCart}
                onClick={addKit}
              >
                <ShoppingBag size={18} aria-hidden="true" />{' '}
                {updatingCart ? 'Adding kit…' : 'Add kit to bag'}
              </button>
            )}
          </aside>
        </div>
      )}
    </section>
  );
}
