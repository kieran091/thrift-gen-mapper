package mapper

import (
	"io"
	"os"

	"github.com/cloudwego/thriftgo/plugin"
)

func Run() int {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		println("Failed to get input:", err.Error())
		os.Exit(1)
	}
	req, err := plugin.UnmarshalRequest(data)
	if err != nil {
		println("Failed to unmarshal request:", err.Error())
		os.Exit(1)
	}
	res := HandleRequest(req)
	data, err = plugin.MarshalResponse(res)
	if err != nil {
		println("Failed to marshal response:", err.Error())
		return 1
	}
	_, err = os.Stdout.Write(data)
	if err != nil {
		println("Error writing response:", err.Error())
		return 1
	}
	return 0
}

func HandleRequest(req *plugin.Request) *plugin.Response {
	g := newGenerator(req)
	contents, err := g.generate()
	if err != nil {
		errStr := err.Error()
		return &plugin.Response{Error: &errStr}
	}
	return &plugin.Response{Contents: contents}
}
