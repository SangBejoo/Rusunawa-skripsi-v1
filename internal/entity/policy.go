package entity

// PolicyType defines a type of policy agreement
type PolicyType struct {
	ID      string
	Name    string
	Version string
	Description string
    IsActive    bool
}
