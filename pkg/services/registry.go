package services

import "github.com/gin-gonic/gin"

type Module interface {
	RegisterRoutes(router gin.IRouter)
}

type Registry struct {
	modules []Module
}

func NewRegistry() *Registry {
	return &Registry{}
}

func (r *Registry) Add(module Module) {
	r.modules = append(r.modules, module)
}

func (r *Registry) RegisterRoutes(router gin.IRouter) {
	for _, module := range r.modules {
		module.RegisterRoutes(router)
	}
}
