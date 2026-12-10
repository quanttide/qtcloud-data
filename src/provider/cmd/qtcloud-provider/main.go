package main

import (
	"log"
	"net/http"

	"github.com/quanttide/qtcloud-data-provider/internal/api"
	"github.com/quanttide/qtcloud-data-provider/internal/config"
	"github.com/quanttide/qtcloud-data-provider/internal/provider"
	"github.com/quanttide/qtcloud-data-provider/internal/store"
)

func main() {
	cfg := config.Load()

	s, err := store.NewFromEnv()
	if err != nil {
		log.Fatalf("加载 process job store 失败: %v", err)
	}
	objs, err := store.ObjectsFromEnv()
	if err != nil {
		log.Fatalf("加载数据持久层失败: %v", err)
	}
	handler := api.Router(s, objs)

	addr := cfg.Addr
	log.Printf("量潮数据云 Provider %s 启动: http://localhost%s", provider.Version, addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
