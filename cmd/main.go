package main

import (
	"go-chi/internal/product/productdb"
	"go-chi/internal/product/producthttp"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	_ "go-chi/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	productdb.Build()

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/products/{id}", producthttp.GetProductByIDHandler)
	r.Get("/products", producthttp.SearchProductsHandler)
	r.Post("/products", producthttp.CreateProductHandler)
	r.Put("/products/{id}", producthttp.UpdateProductHandler)
	r.Delete("/products/{id}", producthttp.DeleteProductHandler)

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	http.ListenAndServe(":8081", r)
}
