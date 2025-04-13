container:
	docker build -t speedybp-dirty .

binaries:
	go build -tags=all .