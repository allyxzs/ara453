.PHONY: test demo grafico serve

test:
	go test ./...

demo:
	./bin/ara453 demo

grafico:
	./bin/ara453 grafico

serve:
	./bin/ara453 serve
