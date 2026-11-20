package web

import (
	"fmt"
	"net/http"
	"net/url"

	"e-commerce-backend/handlers"
	"e-commerce-backend/models"
	"e-commerce-backend/storage"
	"e-commerce-backend/utils"
)

func registerCommercePages(mux *http.ServeMux, s *Site) {
	mux.HandleFunc("GET /shop/cart", s.cartPage)
	mux.HandleFunc("GET /shop/orders", s.ordersPage)
	mux.HandleFunc("GET /shop/orders/{id}", s.orderPage)
	mux.HandleFunc("GET /shop/wishlist", s.wishlistPage)
	cart := func(*http.Request) string { return "/shop/cart" }
	wishlist := func(*http.Request) string { return "/shop/wishlist" }
	product := func(r *http.Request) string { return "/shop/products/" + r.PathValue("id") }
	order := func(r *http.Request) string { return "/shop/orders/" + r.PathValue("id") }
	empty := func(*http.Request) any { return nil }
	mux.HandleFunc("POST /shop/cart/items", s.action(handlers.AddCartItemHandler(s.pool), func(r *http.Request) any {
		return models.CartAddRequest{ProductID: formInt(r, "product_id"), Quantity: formInt(r, "quantity")}
	}, cart))
	mux.HandleFunc("POST /shop/cart/items/{productID}/update", s.action(handlers.UpdateCartItemHandler(s.pool), func(r *http.Request) any {
		return models.CartUpdateRequest{Quantity: formInt(r, "quantity")}
	}, cart))
	mux.HandleFunc("POST /shop/cart/items/{productID}/remove", s.action(handlers.RemoveCartItemHandler(s.pool), empty, cart))
	mux.HandleFunc("POST /shop/cart/clear", s.action(handlers.ClearCartHandler(s.pool), empty, cart))
	mux.HandleFunc("POST /shop/cart/checkout", s.formGuard(s.checkout))
	mux.HandleFunc("POST /shop/wishlist/items", s.action(handlers.AddWishlistItemHandler(s.pool), func(r *http.Request) any {
		return models.WishlistAddRequest{ProductID: formInt(r, "product_id")}
	}, wishlist))
	mux.HandleFunc("POST /shop/wishlist/items/{productID}/remove", s.action(handlers.RemoveWishlistItemHandler(s.pool), empty, wishlist))
	mux.HandleFunc("POST /shop/orders/{id}/cancel", s.action(handlers.CancelOrderHandler(s.pool, s.hub), empty, order))
	mux.HandleFunc("POST /shop/orders/{id}/ship", s.action(handlers.ShipOrderHandler(s.pool, s.hub), empty, order))
	mux.HandleFunc("POST /shop/orders/{id}/deliver", s.action(handlers.DeliverOrderHandler(s.pool, s.hub), empty, order))
	mux.HandleFunc("POST /shop/orders/{id}/pay", s.formGuard(s.payOrder))
	mux.HandleFunc("POST /shop/orders/{id}/verify", s.formGuard(s.verifyOrder))
	review := func(r *http.Request) any {
		return models.ReviewRequest{Rating: formInt(r, "rating"), Title: r.PostForm.Get("title"), Body: r.PostForm.Get("body")}
	}
	mux.HandleFunc("POST /shop/products/{id}/reviews", s.action(handlers.CreateReviewHandler(s.pool), review, product))
	mux.HandleFunc("POST /shop/products/{id}/reviews/update", s.action(handlers.UpdateReviewHandler(s.pool), review, product))
	mux.HandleFunc("POST /shop/products/{id}/reviews/remove", s.action(handlers.DeleteReviewHandler(s.pool), empty, product))
}

type cartView struct {
	base
	Cart        models.Cart
	Coupon      string
	CouponInput string
	Discount    float64
	Total       float64
}

func (s *Site) cartPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	data := cartView{base: s.baseFor(r, "Your cart", "cart")}
	if !s.api(w, r, handlers.GetCartHandler(s.pool), nil, &data.Cart) {
		return
	}
	data.Total = data.Cart.Subtotal
	data.CouponInput = r.URL.Query().Get("coupon")
	if code := data.CouponInput; code != "" {
		var preview struct {
			Valid     bool    `json:"valid"`
			Code      string  `json:"code"`
			Reason    string  `json:"reason"`
			Discount  float64 `json:"discount_amount"`
			TotalKobo int64   `json:"total_kobo"`
		}
		failure := callAPI(r, handlers.ValidateCouponHandler(s.pool), map[string]string{"code": code}, &preview)
		if failure != nil {
			if failure.Status >= 500 {
				s.fail(w, r, failure.Status, failure.Message)
				return
			}
			data.Error = failure.Message
		} else if preview.Valid {
			data.Coupon, data.Discount, data.Total = preview.Code, preview.Discount, utils.FromKobo(preview.TotalKobo)
			data.CouponInput = preview.Code
		} else {
			data.Error = preview.Reason
		}
	}
	s.render(w, http.StatusOK, cartFile, data)
}

func (s *Site) checkout(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	var order models.Order
	if s.api(w, r, handlers.CreateOrderHandler(s.pool), models.OrderCreateRequest{CouponCode: r.PostForm.Get("coupon_code")}, &order) {
		http.Redirect(w, r, fmt.Sprintf("/shop/orders/%d", order.ID), http.StatusSeeOther)
	}
}

type ordersView struct {
	base
	Page    utils.Page[models.Order]
	Status  string
	Selling bool
}

func (v ordersView) PageURL(page int) string {
	query := url.Values{"page": {fmt.Sprint(page)}}
	if v.Status != "" {
		query.Set("status", v.Status)
	}
	if v.Selling {
		query.Set("selling", "true")
	}
	if v.Page.PerPage > 0 {
		query.Set("per_page", fmt.Sprint(v.Page.PerPage))
	}
	return "/shop/orders?" + query.Encode()
}

func (s *Site) ordersPage(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	data := ordersView{base: s.baseFor(r, "Orders", "orders"), Status: r.URL.Query().Get("status")}
	// Sellers also buy. The default list shows their purchases; the
	// fulfilment view is separate and shows orders containing their items.
	filter := models.OrderFilter{BuyerID: user.ID, Status: data.Status}
	if r.URL.Query().Get("selling") == "true" && (user.Role == models.RoleSeller || user.Role == models.RoleAdmin) {
		filter.BuyerID, filter.SellerID = 0, user.ID
		data.Title = "Orders to fulfil"
		data.Selling = true
	}
	if data.Status != "" && !models.IsValidOrderStatus(data.Status) {
		s.fail(w, r, 400, "Unknown order status.")
		return
	}
	pagination := utils.ParsePagination(r)
	filter.Limit, filter.Offset = pagination.PerPage, pagination.Offset()
	orders, total, err := storage.ListOrdersFromDB(s.pool, filter)
	if err != nil {
		s.fail(w, r, 500, "Your orders could not be loaded.")
		return
	}
	data.Page = utils.NewPage(orders, pagination, total)
	s.render(w, 200, ordersFile, data)
}

type orderView struct {
	base
	Order                                               models.Order
	CanCancel, CanShip, CanDeliver, CanPay, HasPayments bool
}

func (s *Site) orderPage(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	data := orderView{base: s.baseFor(r, "Order", "orders")}
	if !s.api(w, r, handlers.GetOrderHandler(s.pool), nil, &data.Order) {
		return
	}
	data.Title = fmt.Sprintf("Order #%d", data.Order.ID)
	isBuyer := data.Order.BuyerID == user.ID
	isSeller := data.IsAdmin
	for _, item := range data.Order.Items {
		if item.SellerID == user.ID {
			isSeller = true
		}
	}
	data.CanCancel = (isBuyer || data.IsAdmin) && data.Order.Status == models.OrderPending
	data.CanShip = isSeller && data.Order.Status == models.OrderPaid
	data.CanDeliver = (isBuyer || data.IsAdmin) && data.Order.Status == models.OrderShipped
	data.HasPayments = s.paystack != nil && s.paystack.HasSecretKey()
	data.CanPay = isBuyer && data.Order.Status == models.OrderPending && data.HasPayments
	s.render(w, 200, orderFile, data)
}

func (s *Site) payOrder(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	if s.paystack == nil || !s.paystack.HasSecretKey() {
		s.fail(w, r, 503, "Online payment is not available yet. Your order remains saved.")
		return
	}
	var target struct {
		AuthorizationURL string `json:"authorization_url"`
	}
	if !s.api(w, r, handlers.PayOrderHandler(s.pool, s.paystack), struct{}{}, &target) {
		return
	}
	parsed, err := url.Parse(target.AuthorizationURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		s.fail(w, r, 502, "The payment page could not be opened.")
		return
	}
	http.Redirect(w, r, parsed.String(), http.StatusSeeOther)
}

func (s *Site) verifyOrder(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r); !ok {
		return
	}
	var order models.Order
	if !s.api(w, r, handlers.GetOrderHandler(s.pool), nil, &order) {
		return
	}
	if order.PaymentReference == "" {
		s.fail(w, r, 409, "Payment has not been started for this order.")
		return
	}
	if s.paystack == nil || !s.paystack.HasSecretKey() {
		s.fail(w, r, 503, "Online payment is not available yet.")
		return
	}
	req := r.Clone(r.Context())
	req.SetPathValue("reference", order.PaymentReference)
	if s.api(w, req, handlers.VerifyPaymentHandler(s.pool, s.paystack), nil, nil) {
		http.Redirect(w, r, fmt.Sprintf("/shop/orders/%d", order.ID), http.StatusSeeOther)
	}
}

type wishlistView struct {
	base
	Items []models.WishlistItem
}

func (s *Site) wishlistPage(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	items, err := storage.ListWishlistFromDB(s.pool, user.ID)
	if err != nil {
		s.fail(w, r, 500, "Your saved products could not be loaded.")
		return
	}
	s.render(w, 200, wishlistFile, wishlistView{base: s.baseFor(r, "Saved products", "wishlist"), Items: items})
}
