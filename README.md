docker build -t url_shorter_go . --no-cache

docker run -p 8080:8080 --env-file .env url_shorter_go
