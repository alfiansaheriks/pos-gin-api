package app

import "pos-gin-api/internal/module/category"

type Container struct {
	CategoryHandler *category.Handler
}
