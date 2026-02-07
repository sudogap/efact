build:
	docker-compose build

up:
	docker-compose up

down:
	docker-compose down

clean:
	docker-compose down -v

logs-ms1:
	docker logs -f ms1_documents

logs-ms2:
	docker logs -f ms2_validation

restart:
	docker-compose restart

test-create:
	curl -X POST http://localhost:5000/documents \
		-H "Content-Type: application/json" \
		-d '{"issuer_ruc":"20123456789","receiver_ruc":"20987654321","items":[{"description":"Producto A","unit_price":100.00,"quantity":2}]}'

test-list:
	curl http://localhost:5000/documents

.PHONY: build up down clean logs-ms1 logs-ms2 restart test-create test-list
