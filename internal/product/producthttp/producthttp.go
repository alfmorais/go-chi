package producthttp

import (
	"errors"
	"go-chi/internal/encode"
	"go-chi/internal/product/productdb"
	"go-chi/internal/product/productdecode"
	"go-chi/internal/product/productdomain/productentities"
	"net/http"

	"github.com/google/uuid"
)

// GetProductByID godoc
// @Summary Get product by ID
// @Description Returns a product by its ID
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} productentities.Product
// @Failure 400 {string} string "invalid_id"
// @Failure 404 {string} string "product_not_found"
// @Router /products/{id} [get]
func GetProductByIDHandler(w http.ResponseWriter, r *http.Request) {
	id, err := productdecode.DecodeStringIDFromURI(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	product, ok := productdb.Memory[id]
	if !ok {
		err := errors.New("product_not_found")
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	encode.WriteJsonResponse(w, product, http.StatusOK)
}

// SearchProducts godoc
// @Summary Search products by type
// @Description Returns a list of products filtered by type
// @Tags products
// @Accept json
// @Produce json
// @Param type query string true "Product Type"
// @Success 200 {array} productentities.Product
// @Router /products [get]
func SearchProductsHandler(w http.ResponseWriter, r *http.Request) {
	productType := productdecode.DecodeTypeQueryString(r)

	var matchedValues []*productentities.Product
	for _, value := range productdb.Memory {
		if value.Type == productType {
			matchedValues = append(matchedValues, value)
		}
	}

	encode.WriteJsonResponse(w, matchedValues, http.StatusOK)
}

// CreateProduct godoc
// @Summary Create a new product
// @Description Creates a product and returns it
// @Tags products
// @Accept json
// @Produce json
// @Param product body productentities.Product true "Product payload"
// @Success 201 {object} productentities.Product
// @Failure 400 {string} string "invalid_body"
// @Failure 500 {string} string "internal_error"
// @Router /products [post]
func CreateProductHandler(w http.ResponseWriter, r *http.Request) {
	product, err := productdecode.DecodeProductFromBody(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := uuid.NewUUID()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	idString := id.String()
	product.ID = idString
	productdb.Memory[idString] = product

	encode.WriteJsonResponse(w, product, http.StatusCreated)
}

// UpdateProduct godoc
// @Summary Update a product
// @Description Updates an existing product by ID
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param product body productentities.Product true "Product payload"
// @Success 200 {object} productentities.Product
// @Failure 400 {string} string "invalid_request"
// @Failure 404 {string} string "product_not_found"
// @Router /products/{id} [put]
func UpdateProductHandler(w http.ResponseWriter, r *http.Request) {
	id, err := productdecode.DecodeStringIDFromURI(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	productToUpdate, err := productdecode.DecodeProductFromBody(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	product, ok := productdb.Memory[id]
	if !ok {
		err := errors.New("product_not_found")
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	product.Type = productToUpdate.Type
	product.Quantity = productToUpdate.Quantity
	product.Name = productToUpdate.Name

	productdb.Memory[id] = product

	encode.WriteJsonResponse(w, product, http.StatusOK)
}

// DeleteProduct godoc
// @Summary Delete a product
// @Description Deletes a product by ID
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Success 204 "No Content"
// @Failure 400 {string} string "invalid_id"
// @Router /products/{id} [delete]
func DeleteProductHandler(w http.ResponseWriter, r *http.Request) {
	id, err := productdecode.DecodeStringIDFromURI(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	productdb.Memory[id] = nil

	encode.WriteJsonResponse(w, nil, http.StatusNoContent)
}
