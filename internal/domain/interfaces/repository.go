package interfaces

// Repository interface untuk akses data
type Repository interface {
	// FindByID finds a record by ID
	FindByID(id uint) (interface{}, error)
}

// Service interface untuk business logic
type Service interface {
	// Create creates a new record
	Create(req interface{}) (interface{}, error)
}

// Handler interface untuk HTTP handlers
type Handler interface {
	// Handle menangani HTTP request
	Handle() error
}
