package models

// JitoBundleRequest represents the request to submit a bundle to Jito
type JitoBundleRequest struct {
	SignedTransaction string `json:"signedTransaction" binding:"required"`
}

// JitoBundleResponse represents the response from Jito bundle submission
type JitoBundleResponse struct {
	BundleID string `json:"bundleId"`
}

// JitoErrorResponse represents error response from Jito API
type JitoErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// Bundle represents a Jito bundle containing multiple transactions
type Bundle struct {
	Transactions []string `json:"transactions"`
}

// TipAccount represents the tip account configuration
type TipAccount struct {
	PublicKey  string `json:"publicKey"`
	PrivateKey []byte `json:"-"` // Don't include in JSON serialization
}

// BundleStatus represents the status of a submitted bundle
type BundleStatus struct {
	BundleID string `json:"bundleId"`
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
}
