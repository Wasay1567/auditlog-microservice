✅ Goal:

Build a microservice that receives audit logs (e.g., login, data update, user deletion) via gRPC or Kafka and stores them in PostgreSQL using pgx. Logs should be queryable via API and exportable.


Process:
Setup docker compose and connect the app with postgres in a network
Setup schema using migrations
Create a http server using fiber
Connect to postgres
Create three endpoints
Fetch the messages from kafka topic
Bulk insert the messages


Schema for audit_logs table
id uuid
user_id uuid
event_type string
log_payload jsonb
ip_address text
useragent text
created_at timestamp
