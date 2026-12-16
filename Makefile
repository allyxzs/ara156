.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara156-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara156 demo

grafico:
	./bin/ara156 grafico assets/grafico.svg

serve:
	./bin/ara156 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara156 grafico .grafico-check.svg
	diff assets/grafico.svg .grafico-check.svg
	rm -f .grafico-check.svg
	./bin/ara156 demo > /dev/null
	./bin/ara156 quiz exemplo/quiz-exemplo.json > /dev/null
	./bin/ara156 frases --categoria restaurante > /dev/null
	./bin/ara156 baralho > /dev/null

clean:
	rm -f bin/.ara156-bin
