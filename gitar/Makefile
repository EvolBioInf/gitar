date = $(shell bash ../scripts/getDate.sh)
version = $(shell bash ../scripts/getVersion.sh)
nw = $(shell which noweb)
exe = gitar
all : $(exe)

$(exe): $(exe).go
	go build -ldflags "-X github.com/evolbioinf/$(exe)/util.version=$(version) -X github.com/evolbioinf/$(exe)/util.date=$(date)" $(exe).go
$(exe).go: $(exe).org
	if [ "$(nw)" != "" ]; then\
		bash ../scripts/org2nw $(exe).org | notangle -R$(exe).go | gofmt > $(exe).go;\
	fi
clean:
	rm -f *.go

