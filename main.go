package main

import (
	"os"

	mapper "github.com/kieran091/thrift-gen-mapper/mapper"
)

func main() {
	os.Exit(mapper.Run())
}
