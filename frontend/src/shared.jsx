import { Image as ImageIcon } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';

export function useTitle(title) {
  useEffect(() => {
    document.title = `${title} | Mart`;
  }, [title]);
}

export function LoadError({ children, retry }) {
  return (
    <div className="empty" role="alert">
      <p>{children}</p>
      {retry && (
        <button type="button" className="button outline" onClick={retry}>
          Try again
        </button>
      )}
    </div>
  );
}

export function ProductPhoto({ product, eager = false }) {
  const [failedPath, setFailedPath] = useState(null);
  if (!product.image_path || failedPath === product.image_path) {
    return (
      <div className="photo-placeholder">
        <ImageIcon size={24} aria-hidden="true" />
        <span>Image unavailable</span>
      </div>
    );
  }
  return (
    <img
      src={product.image_path}
      alt={product.name}
      loading={eager ? 'eager' : 'lazy'}
      onError={() => setFailedPath(product.image_path)}
    />
  );
}

export function MissingPage() {
  useTitle('Page unavailable');
  return (
    <div className="empty page-section">
      <h1>This page is unavailable.</h1>
      <Link to="/" className="button primary">
        Go to the catalog
      </Link>
    </div>
  );
}
