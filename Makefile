.PHONY: run build deploy tf-init

run:
	docker compose up --build --watch

build:
	mkdir -p bin
	docker build \
		--target export \
		--build-arg TARGET=lambda \
		-o bin \
		.

tf-init:
	docker run --rm \
		-v $(PWD):/workspace \
		-v ~/.aws:/root/.aws:ro \
		-e AWS_PROFILE \
		-w /workspace/terraform \
		hashicorp/terraform:1.9 init

deploy: build
	docker run --rm \
		-v $(PWD):/workspace \
		-v ~/.aws:/root/.aws:ro \
		-e AWS_PROFILE \
		-w /workspace/terraform \
		hashicorp/terraform:1.9 apply -auto-approve
