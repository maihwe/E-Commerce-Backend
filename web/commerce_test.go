package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"e-commerce-backend/database/testdb"
	"e-commerce-backend/handlers"
	"e-commerce-backend/models"
	"e-commerce-backend/services"
	"e-commerce-backend/storage"
	"e-commerce-backend/utils"

	"github.com/jackc/pgx/v5/pgxpool"
)

type browserFixture struct {
	pool                           *pgxpool.Pool
	mux                            *http.ServeMux
	buyer, seller, admin, outsider models.User
	product                        models.Product
	cookies                        map[int]*http.Cookie
}

func newBrowserFixture(t *testing.T, payment *services.PaystackClient) browserFixture {
	t.Helper()
	f := browserFixture{pool: testdb.Pool(t), mux: http.NewServeMux(), cookies: make(map[int]*http.Cookie)}
	makeUser := func(email, role string) models.User {
		user, err := storage.CreateUserInDB(f.pool, models.User{Name: role, Email: email, Role: role, PasswordHash: "test"})
		if err != nil {
			t.Fatal(err)
		}
		recorder := httptest.NewRecorder()
		if err := handlers.StartSession(recorder, user.ID); err != nil {
			t.Fatal(err)
		}
		f.cookies[user.ID] = recorder.Result().Cookies()[0]
		t.Cleanup(func() { storage.DeleteSessionsForUser(user.ID) })
		return user
	}
	f.buyer = makeUser("buyer@browser.test", models.RoleBuyer)
	f.seller = makeUser("seller@browser.test", models.RoleSeller)
	f.admin = makeUser("admin@browser.test", models.RoleAdmin)
	f.outsider = makeUser("outsider@browser.test", models.RoleBuyer)
	category, err := storage.CreateCategoryInDB(f.pool, models.Category{Name: "Browser", Slug: "browser"})
	if err != nil {
		t.Fatal(err)
	}
	f.product, err = storage.CreateProductInDB(f.pool, models.Product{SellerID: f.seller.ID, CategoryID: category.ID, Name: "Browser Widget", Slug: "browser-widget", Price: 10, Currency: "NGN", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	_, err = storage.AddInventoryMovementInDB(f.pool, models.InventoryMovement{ProductID: f.product.ID, QuantityChange: 10, Reason: models.MovementRestock})
	if err != nil {
		t.Fatal(err)
	}
	if payment == nil {
		payment = &services.PaystackClient{}
	}
	if err := RegisterWebRoutes(f.mux, f.pool, payment, services.NewHub(), nil); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f browserFixture) request(t *testing.T, user models.User, method, path string, values url.Values) *httptest.ResponseRecorder {
	t.Helper()
	if values == nil {
		values = url.Values{}
	}
	req := httptest.NewRequest(method, path, nil)
	if cookie := f.cookies[user.ID]; cookie != nil {
		req.AddCookie(cookie)
	}
	if method == http.MethodPost {
		values.Set("csrf_token", csrfToken(req))
		req.Body = http.NoBody
		req = httptest.NewRequest(method, path, strings.NewReader(values.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if cookie := f.cookies[user.ID]; cookie != nil {
			req.AddCookie(cookie)
		}
	}
	recorder := httptest.NewRecorder()
	f.mux.ServeHTTP(recorder, req)
	return recorder
}

func requireStatus(t *testing.T, response *httptest.ResponseRecorder, want int) {
	t.Helper()
	if response.Code != want {
		t.Fatalf("HTTP %d, want %d: %s", response.Code, want, response.Body.String())
	}
}

func (f browserFixture) placeOrder(t *testing.T) models.Order {
	t.Helper()
	response := f.request(t, f.buyer, "POST", "/shop/cart/items", url.Values{"product_id": {strconv.Itoa(f.product.ID)}, "quantity": {"1"}})
	requireStatus(t, response, 303)
	response = f.request(t, f.buyer, "POST", "/shop/cart/checkout", nil)
	requireStatus(t, response, 303)
	id, err := strconv.Atoi(strings.TrimPrefix(response.Header().Get("Location"), "/shop/orders/"))
	if err != nil {
		t.Fatal(err)
	}
	order, err := storage.GetOrderByIDFromDB(f.pool, id)
	if err != nil {
		t.Fatal(err)
	}
	return order
}

func TestBrowserCartCheckoutAndOrderOwnership(t *testing.T) {
	f := newBrowserFixture(t, nil)
	requireStatus(t, f.request(t, models.User{}, "GET", "/shop/cart", nil), 303)
	requireStatus(t, f.request(t, f.buyer, "POST", "/shop/cart/items", url.Values{"product_id": {fmt.Sprint(f.product.ID)}, "quantity": {"0"}}), 400)
	order := f.placeOrder(t)
	if order.Total != 10 || len(order.Items) != 1 || order.Items[0].Quantity != 1 {
		t.Fatalf("unexpected order: %+v", order)
	}
	path := fmt.Sprintf("/shop/orders/%d", order.ID)
	response := f.request(t, f.buyer, "GET", path, nil)
	requireStatus(t, response, 200)
	if !strings.Contains(response.Body.String(), "Online payment is not available yet") {
		t.Fatal("unconfigured payments should be explained")
	}
	requireStatus(t, f.request(t, f.outsider, "GET", path, nil), 404)
	requireStatus(t, f.request(t, f.outsider, "POST", path+"/cancel", nil), 404)
	requireStatus(t, f.request(t, f.buyer, "POST", path+"/ship", nil), 403)
	requireStatus(t, f.request(t, f.seller, "POST", path+"/ship", nil), 409)
	requireStatus(t, f.request(t, f.buyer, "POST", path+"/cancel", nil), 303)
	updated, err := storage.GetOrderByIDFromDB(f.pool, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.OrderCancelled {
		t.Fatal("cancellation not persisted")
	}
	stock, err := storage.GetProductStockFromDB(f.pool, f.product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stock != 10 {
		t.Fatal("unpaid order changed stock")
	}
}

func TestBrowserFormsRejectMissingTokenAndForeignOrigin(t *testing.T) {
	f := newBrowserFixture(t, nil)
	for _, test := range []struct{ name, origin, token string }{
		{"missing token", "", ""}, {"foreign origin", "https://another.example", "valid"},
	} {
		t.Run(test.name, func(t *testing.T) {
			probe := httptest.NewRequest("POST", "/shop/cart/items", nil)
			probe.AddCookie(f.cookies[f.buyer.ID])
			token := ""
			if test.token == "valid" {
				token = csrfToken(probe)
			}
			form := url.Values{"product_id": {fmt.Sprint(f.product.ID)}, "quantity": {"1"}, "csrf_token": {token}}
			req := httptest.NewRequest("POST", "/shop/cart/items", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.AddCookie(f.cookies[f.buyer.ID])
			req.Header.Set("Origin", test.origin)
			recorder := httptest.NewRecorder()
			f.mux.ServeHTTP(recorder, req)
			requireStatus(t, recorder, 403)
		})
	}
	cartID, err := storage.GetOrCreateCartInDB(f.pool, f.buyer.ID)
	if err != nil {
		t.Fatal(err)
	}
	cart, err := storage.GetCartFromDB(f.pool, cartID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cart.Items) != 0 {
		t.Fatal("rejected form modified cart")
	}
}

func TestBrowserCouponPreviewKeepsTheCartUsable(t *testing.T) {
	f := newBrowserFixture(t, nil)
	requireStatus(t, f.request(t, f.buyer, "POST", "/shop/cart/items", url.Values{"product_id": {fmt.Sprint(f.product.ID)}, "quantity": {"1"}}), 303)
	response := f.request(t, f.buyer, "GET", "/shop/cart?coupon=DOESNOTEXIST", nil)
	requireStatus(t, response, 200)
	if !strings.Contains(response.Body.String(), "That coupon code is not valid") || !strings.Contains(response.Body.String(), "Browser Widget") {
		t.Fatal("invalid coupon should leave the cart visible with an explanation")
	}
	if _, err := storage.CreateCouponInDB(f.pool, models.Coupon{Code: "SAVE2", DiscountType: models.DiscountFixed, DiscountValue: 2, IsActive: true}); err != nil {
		t.Fatal(err)
	}
	response = f.request(t, f.buyer, "GET", "/shop/cart?coupon=save2", nil)
	requireStatus(t, response, 200)
	if !strings.Contains(response.Body.String(), "₦8.00") {
		t.Fatal("valid coupon should preview the discounted total")
	}
	response = f.request(t, f.buyer, "POST", "/shop/cart/checkout", url.Values{"coupon_code": {"SAVE2"}})
	requireStatus(t, response, 303)
	id, err := strconv.Atoi(strings.TrimPrefix(response.Header().Get("Location"), "/shop/orders/"))
	if err != nil {
		t.Fatal(err)
	}
	order, err := storage.GetOrderByIDFromDB(f.pool, id)
	if err != nil {
		t.Fatal(err)
	}
	if order.Total != 8 || order.DiscountAmount != 2 || order.CouponCode != "SAVE2" {
		t.Fatalf("discounted order does not match the preview: %+v", order)
	}
}

func TestBrowserCanSaveAnOutOfStockProduct(t *testing.T) {
	f := newBrowserFixture(t, nil)
	product, err := storage.CreateProductInDB(f.pool, models.Product{SellerID: f.seller.ID, CategoryID: f.product.CategoryID, Name: "Out of stock widget", Slug: "out-of-stock-widget", Price: 10, Currency: "NGN", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	response := f.request(t, f.buyer, "GET", fmt.Sprintf("/shop/products/%d", product.ID), nil)
	requireStatus(t, response, 200)
	if !strings.Contains(response.Body.String(), "Save for later") || strings.Contains(response.Body.String(), `action="/shop/cart/items"`) {
		t.Fatal("out-of-stock products should be saveable without offering purchase")
	}
	requireStatus(t, f.request(t, f.buyer, "POST", "/shop/wishlist/items", url.Values{"product_id": {fmt.Sprint(product.ID)}}), 303)
	response = f.request(t, f.buyer, "GET", "/shop/wishlist", nil)
	requireStatus(t, response, 200)
	if !strings.Contains(response.Body.String(), "Out of stock widget") {
		t.Fatal("saved product is missing")
	}
}

func TestBrowserPaymentFulfilmentAndVerifiedReview(t *testing.T) {
	var mu sync.Mutex
	var reference string
	initializations := 0
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path == "/transaction/initialize" {
			initializations++
			var request services.InitializeTransactionRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				w.WriteHeader(400)
				return
			}
			if request.Amount != 1000 {
				t.Errorf("payment amount %d, want 1000", request.Amount)
			}
			reference = request.Reference
			json.NewEncoder(w).Encode(map[string]any{"status": true, "data": map[string]any{"reference": reference, "authorization_url": "https://checkout.paystack.com/browser-test"}})
		} else {
			json.NewEncoder(w).Encode(map[string]any{"status": true, "data": map[string]any{"reference": reference, "amount": 1000, "currency": "NGN", "status": "success"}})
		}
	}))
	defer provider.Close()
	client := &services.PaystackClient{SecretKey: "test", BaseURL: provider.URL, HTTPClient: provider.Client()}
	f := newBrowserFixture(t, client)
	order := f.placeOrder(t)
	path := fmt.Sprintf("/shop/orders/%d", order.ID)
	responses := make(chan *httptest.ResponseRecorder, 2)
	for i := 0; i < 2; i++ {
		go func() { responses <- f.request(t, f.buyer, "POST", path+"/pay", nil) }()
	}
	for i := 0; i < 2; i++ {
		response := <-responses
		requireStatus(t, response, 303)
		if response.Header().Get("Location") != "https://checkout.paystack.com/browser-test" {
			t.Fatal("wrong payment redirect")
		}
	}
	mu.Lock()
	count := initializations
	mu.Unlock()
	if count != 1 {
		t.Fatalf("payment initialized %d times, want once", count)
	}
	requireStatus(t, f.request(t, f.buyer, "POST", path+"/verify", nil), 303)
	requireStatus(t, f.request(t, f.seller, "POST", path+"/ship", nil), 303)
	requireStatus(t, f.request(t, f.buyer, "POST", path+"/deliver", nil), 303)
	requireStatus(t, f.request(t, f.buyer, "POST", fmt.Sprintf("/shop/products/%d/reviews", f.product.ID), url.Values{"rating": {"5"}, "title": {"Good widget"}, "body": {"Arrived safely"}}), 303)
	review, err := storage.GetReviewByUserAndProductFromDB(f.pool, f.buyer.ID, f.product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !review.VerifiedPurchase {
		t.Fatal("delivered purchase should be verified")
	}
	response := f.request(t, f.buyer, "GET", fmt.Sprintf("/shop/products/%d", f.product.ID), nil)
	requireStatus(t, response, 200)
	if !strings.Contains(response.Body.String(), "Verified purchase") || !strings.Contains(response.Body.String(), "Arrived safely") {
		t.Fatal("review missing from product page")
	}
	stock, err := storage.GetProductStockFromDB(f.pool, f.product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stock != 9 {
		t.Fatalf("stock %d, want 9", stock)
	}
}

func TestBrowserSellerAdminAndWishlist(t *testing.T) {
	f := newBrowserFixture(t, nil)
	for _, path := range []string{"/shop/seller", "/shop/admin"} {
		requireStatus(t, f.request(t, f.buyer, "GET", path, nil), 403)
	}
	requireStatus(t, f.request(t, f.seller, "GET", "/shop/admin", nil), 403)
	requireStatus(t, f.request(t, f.seller, "GET", "/shop/seller", nil), 200)
	requireStatus(t, f.request(t, f.admin, "GET", "/shop/admin", nil), 200)
	response := f.request(t, f.seller, "POST", "/shop/seller/products", url.Values{"name": {"New Browser Widget"}, "price": {"12.50"}, "category_id": {fmt.Sprint(f.product.CategoryID)}, "is_active": {"true"}, "description": {"Made for browsing"}})
	requireStatus(t, response, 303)
	edit := response.Header().Get("Location")
	requireStatus(t, f.request(t, f.seller, "GET", edit, nil), 200)
	idText := strings.TrimSuffix(strings.TrimPrefix(edit, "/shop/seller/products/"), "/edit")
	requireStatus(t, f.request(t, f.seller, "POST", "/shop/seller/products/"+idText+"/restock", url.Values{"quantity": {"5"}}), 303)
	id, err := strconv.Atoi(idText)
	if err != nil {
		t.Fatal(err)
	}
	stock, err := storage.GetProductStockFromDB(f.pool, id)
	if err != nil {
		t.Fatal(err)
	}
	if stock != 5 {
		t.Fatal("restock did not persist")
	}
	requireStatus(t, f.request(t, f.buyer, "POST", "/shop/wishlist/items", url.Values{"product_id": {idText}}), 303)
	response = f.request(t, f.buyer, "GET", "/shop/wishlist", nil)
	requireStatus(t, response, 200)
	if !strings.Contains(response.Body.String(), "New Browser Widget") {
		t.Fatal("wishlist missing product")
	}
	requireStatus(t, f.request(t, f.buyer, "POST", "/shop/wishlist/items/"+idText+"/remove", nil), 303)
	requireStatus(t, f.request(t, f.seller, "POST", "/shop/seller/products/"+idText+"/archive", nil), 303)
	requireStatus(t, f.request(t, f.buyer, "GET", "/shop/products/"+idText, nil), 404)
	requireStatus(t, f.request(t, f.admin, "POST", "/shop/admin/categories", url.Values{"name": {"Tools"}}), 303)
	requireStatus(t, f.request(t, f.admin, "POST", "/shop/admin/coupons", url.Values{"code": {"BROWSER10"}, "discount_type": {"percentage"}, "discount_value": {"10"}, "max_uses": {"1"}}), 303)
	coupon, err := storage.GetCouponByCodeFromDB(f.pool, "BROWSER10")
	if err != nil {
		t.Fatal(err)
	}
	requireStatus(t, f.request(t, f.admin, "POST", fmt.Sprintf("/shop/admin/coupons/%d/active", coupon.ID), url.Values{"is_active": {"false"}}), 303)
	order := f.placeOrder(t)
	if _, err := storage.SetOrderPaymentReferenceInDB(f.pool, order.ID, f.buyer.ID, "external-refund-test"); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.ConfirmPaymentByReferenceInDB(f.pool, "external-refund-test", utils.ToKobo(order.Total), "test payment"); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/shop/admin/orders/%d/refund", order.ID)
	requireStatus(t, f.request(t, f.admin, "POST", path, url.Values{"reason": {"Returned"}}), 400)
	requireStatus(t, f.request(t, f.admin, "POST", path, url.Values{"reason": {"Returned"}, "completed": {"true"}}), 303)
	updated, err := storage.GetOrderByIDFromDB(f.pool, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.OrderRefunded {
		t.Fatal("external refund not recorded")
	}
	var count int
	if err := f.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM inventory_movements WHERE order_id=$1 AND reason='refund'`, order.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("refund stock movement missing")
	}
}
