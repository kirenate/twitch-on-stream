package main

import (
	"gihub.com/kirenate/twitch-on-stream/utils"
	"github.com/yutopp/go-rtmp"
)

func main() {
	server := rtmp.NewServer(nil)
	defer server.Close()

	server.Serve(utils.Cfg.URL)
}
