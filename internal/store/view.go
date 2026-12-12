package store

type View struct {
	Pools []PoolView
	Routes []RouteState
}

type PoolView struct {
	Name	 string 
	Strategy string
	Backends []BackendState
}
