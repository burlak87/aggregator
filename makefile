# Переменные
DB_HOST = 127.0.0.1
DB_PORT = 9042
MIGRATION_FILE = cassandra.cql

.PHONY: migrate
migrate:
	@echo "Running Cassandra migrations..."
	docker exec -i cassandra-node cqlsh $(DB_HOST) $(DB_PORT) -f /$(MIGRATION_FILE) || \
	cqlsh $(DB_HOST) $(DB_PORT) -f $(MIGRATION_FILE)
	@echo "Migrations applied successfully."

# Если Cassandra запущена в Docker, сначала копируем файл внутрь
migrate-docker:
	docker cp $(MIGRATION_FILE) cassandra-node:/$(MIGRATION_FILE)
	docker exec -it cassandra-node cqlsh -f /$(MIGRATION_FILE)
