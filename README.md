# Pomojka — Recursive file scanner

Initial version

How to run:
1. Set up .env (use .env.example)
2. `docker compose up --build -d`

Endpoints:

- stats: http://localhost:9090/
- api: http://localhost:9090/files?min_size=1
- grafana dashboard: http://localhost:3000/d/fileindexer/ (admin/GF_SECURITY_ADMIN_PASSWORD)
- prometheus metrics: http://localhost:9090/metrics