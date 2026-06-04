BIN = bin

.PHONY: all clean \
	$(BIN)/detect-all \
	$(BIN)/detect-weather \
	$(BIN)/detect-moon \
	$(BIN)/detect-sysinfo \
	$(BIN)/detect-iss

all: \
	$(BIN)/detect-all \
	$(BIN)/detect-weather \
	$(BIN)/detect-moon \
	$(BIN)/detect-sysinfo \
	$(BIN)/detect-iss

$(BIN):
	mkdir -p $@

$(BIN)/detect-all: | $(BIN)
	go build -o $@ .

$(BIN)/detect-weather: | $(BIN)
	go build -o $@ ./cmd/detect-weather/

$(BIN)/detect-moon: | $(BIN)
	go build -o $@ ./cmd/detect-moon/

$(BIN)/detect-sysinfo: | $(BIN)
	go build -o $@ ./cmd/detect-sysinfo/

$(BIN)/detect-iss: | $(BIN)
	go build -o $@ ./cmd/detect-iss/

clean:
	rm -rf $(BIN)
