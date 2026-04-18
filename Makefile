build:
	@docker build --network=host -t product-api .

run:
	@docker run -p 8081:8081 product-api
