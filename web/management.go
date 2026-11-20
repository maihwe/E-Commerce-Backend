package web

import (
	"fmt"
	"net/http"
	"strconv"

	"e-commerce-backend/handlers"
	"e-commerce-backend/models"
	"e-commerce-backend/storage"
	"e-commerce-backend/utils"
)

func registerManagementPages(mux *http.ServeMux, s *Site) {
	mux.HandleFunc("GET /shop/seller", s.sellerPage)
	mux.HandleFunc("GET /shop/seller/products/new", s.editProductPage)
	mux.HandleFunc("GET /shop/seller/products/{id}/edit", s.editProductPage)
	mux.HandleFunc("POST /shop/seller/products", s.formGuard(s.saveProduct))
	mux.HandleFunc("POST /shop/seller/products/{id}", s.formGuard(s.saveProduct))
	seller := func(*http.Request) string { return "/shop/seller" }
	empty := func(*http.Request) any { return nil }
	mux.HandleFunc("POST /shop/seller/products/{id}/archive", s.action(handlers.DeleteProductHandler(s.pool), empty, seller))
	mux.HandleFunc("POST /shop/seller/products/{id}/restock", s.action(handlers.RestockProductHandler(s.pool), func(r *http.Request) any {
		return map[string]any{"quantity": formInt(r, "quantity"), "reason": "restock"}
	}, func(r *http.Request) string { return "/shop/seller/products/" + r.PathValue("id") + "/edit" }))
	mux.HandleFunc("GET /shop/admin", s.adminPage)
	admin := func(*http.Request) string { return "/shop/admin" }
	mux.HandleFunc("POST /shop/admin/users/{id}/role", s.action(handlers.UpdateUserRoleHandler(s.pool), func(r *http.Request) any {
		return map[string]string{"role": r.PostForm.Get("role")}
	}, admin))
	mux.HandleFunc("POST /shop/admin/categories", s.action(handlers.CreateCategoryHandler(s.pool), func(r *http.Request) any {
		return map[string]string{"name": r.PostForm.Get("name"), "slug": r.PostForm.Get("slug")}
	}, admin))
	mux.HandleFunc("POST /shop/admin/coupons", s.formGuard(s.createCoupon))
	mux.HandleFunc("POST /shop/admin/coupons/{id}/active", s.action(handlers.SetCouponActiveHandler(s.pool), func(r *http.Request) any {
		return map[string]bool{"is_active": r.PostForm.Get("is_active") == "true"}
	}, admin))
	mux.HandleFunc("POST /shop/admin/orders/{id}/refund", s.formGuard(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.requireRole(w, r, models.RoleAdmin); !ok {
			return
		}
		if r.PostForm.Get("completed") != "true" {
			s.fail(w, r, 400, "Complete the payment refund and receive the returned stock before recording it.")
			return
		}
		if s.api(w, r, handlers.RefundOrderHandler(s.pool, s.hub), map[string]string{"reason": r.PostForm.Get("reason")}, nil) {
			http.Redirect(w, r, "/shop/orders/"+r.PathValue("id"), http.StatusSeeOther)
		}
	}))
}

type sellerView struct {
	base
	Page utils.Page[models.Product]
}

func (s *Site) sellerPage(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireRole(w, r, models.RoleSeller, models.RoleAdmin)
	if !ok {
		return
	}
	pagination := utils.ParsePagination(r)
	products, total, err := storage.ListProductsFromDB(s.pool, models.ProductFilter{SellerID: user.ID, IncludeInactive: true, Limit: pagination.PerPage, Offset: pagination.Offset()})
	if err != nil {
		s.fail(w, r, 500, "Your listings could not be loaded.")
		return
	}
	s.render(w, 200, sellerFile, sellerView{base: s.baseFor(r, "Your listings", "seller"), Page: utils.NewPage(products, pagination, total)})
}

type editView struct {
	base
	Product    models.Product
	Categories []models.Category
	Movements  []models.InventoryMovement
}

func (s *Site) editProductPage(w http.ResponseWriter, r *http.Request) {
	user, ok := s.requireRole(w, r, models.RoleSeller, models.RoleAdmin)
	if !ok {
		return
	}
	data := editView{base: s.baseFor(r, "New listing", "seller"), Product: models.Product{Currency: "NGN", IsActive: true}}
	if r.PathValue("id") != "" {
		if !s.api(w, r, handlers.GetProductHandler(s.pool), nil, &data.Product) {
			return
		}
		if data.Product.SellerID != user.ID && !data.IsAdmin {
			s.fail(w, r, 403, "You can only edit your own listings.")
			return
		}
		data.Title = "Edit listing"
		var inventory struct {
			Movements []models.InventoryMovement `json:"movements"`
		}
		if !s.api(w, r, handlers.ListInventoryMovementsHandler(s.pool), nil, &inventory) {
			return
		}
		data.Movements = inventory.Movements
	}
	var err error
	data.Categories, err = storage.ListCategoriesFromDB(s.pool)
	if err != nil {
		s.fail(w, r, 500, "Categories could not be loaded.")
		return
	}
	s.render(w, 200, editFile, data)
}

func (s *Site) saveProduct(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireRole(w, r, models.RoleSeller, models.RoleAdmin); !ok {
		return
	}
	price, err := strconv.ParseFloat(r.PostForm.Get("price"), 64)
	if err != nil {
		s.fail(w, r, 400, "Enter a valid price.")
		return
	}
	payload := map[string]any{"name": r.PostForm.Get("name"), "description": r.PostForm.Get("description"), "category_id": formInt(r, "category_id"), "price": price, "currency": "NGN", "is_active": r.PostForm.Get("is_active") == "true"}
	handler := handlers.CreateProductHandler(s.pool)
	if r.PathValue("id") != "" {
		handler = handlers.UpdateProductHandler(s.pool)
	}
	var product models.Product
	if s.api(w, r, handler, payload, &product) {
		http.Redirect(w, r, fmt.Sprintf("/shop/seller/products/%d/edit", product.ID), http.StatusSeeOther)
	}
}

type adminView struct {
	base
	Users      []models.User
	Coupons    []models.Coupon
	Categories []models.Category
	Orders     utils.Page[models.Order]
}

func (s *Site) adminPage(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireRole(w, r, models.RoleAdmin); !ok {
		return
	}
	data := adminView{base: s.baseFor(r, "Administration", "admin")}
	var users struct {
		Data []models.User `json:"data"`
	}
	if !s.api(w, r, handlers.ListUsersHandler(s.pool), nil, &users) {
		return
	}
	data.Users = users.Data
	if !s.api(w, r, handlers.ListCouponsHandler(s.pool), nil, &data.Coupons) {
		return
	}
	if !s.api(w, r, handlers.ListAllOrdersHandler(s.pool), nil, &data.Orders) {
		return
	}
	var err error
	data.Categories, err = storage.ListCategoriesFromDB(s.pool)
	if err != nil {
		s.fail(w, r, 500, "Categories could not be loaded.")
		return
	}
	s.render(w, 200, adminFile, data)
}

func (s *Site) createCoupon(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireRole(w, r, models.RoleAdmin); !ok {
		return
	}
	discount, err := strconv.ParseFloat(r.PostForm.Get("discount_value"), 64)
	if err != nil {
		s.fail(w, r, 400, "Enter a valid discount.")
		return
	}
	minimum := float64(0)
	if value := r.PostForm.Get("min_order_amount"); value != "" {
		minimum, err = strconv.ParseFloat(value, 64)
		if err != nil {
			s.fail(w, r, 400, "Enter a valid minimum order amount.")
			return
		}
	}
	var maxUses *int
	if r.PostForm.Get("max_uses") != "" {
		limit := formInt(r, "max_uses")
		maxUses = &limit
	}
	if s.api(w, r, handlers.CreateCouponHandler(s.pool), map[string]any{"code": r.PostForm.Get("code"), "discount_type": r.PostForm.Get("discount_type"), "discount_value": discount, "min_order_amount": minimum, "max_uses": maxUses}, nil) {
		http.Redirect(w, r, "/shop/admin", http.StatusSeeOther)
	}
}
