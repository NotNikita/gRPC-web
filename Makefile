PROTO=proto/crypto/v1/price.proto

.PHONY: gen proto-gen tidy

proto-gen:
	buf generate

gen: proto-gen

backend-tidy:
	cd backend && go mod tidy

frontend-install:
	cd frontend && npm install

tidy: backend-tidy frontend-install
