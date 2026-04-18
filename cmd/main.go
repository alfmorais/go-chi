package main

import (
	"go-chi/internal/docs/docshttp"
	"go-chi/internal/product/productdb"
	"go-chi/internal/product/producthttp"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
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

	r.Get("/docs", docshttp.BrunoAutomaticDocs)

	http.ListenAndServe(":8081", r)
}
