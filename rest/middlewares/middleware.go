package middlewares

import "ecommerce/config"

type Middlewares struct{
	cnf config.Config
}

func ConfigMiddlewares(cnf config.Config) *Middlewares{
	return &Middlewares{
		cnf : cnf,
	}
}