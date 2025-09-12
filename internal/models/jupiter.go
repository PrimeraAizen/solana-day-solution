package models

// JupiterQuoteRequest represents the request parameters for getting a quote from Jupiter API
type JupiterQuoteRequest struct {
	InputMint            string `json:"inputMint" form:"inputMint" binding:"required"`
	OutputMint           string `json:"outputMint" form:"outputMint" binding:"required"`
	Amount               string `json:"amount" form:"amount" binding:"required"`
	SlippageBps          string `json:"slippageBps,omitempty" form:"slippageBps"`
	SwapMode             string `json:"swapMode,omitempty" form:"swapMode"`
	DexExclude           string `json:"dexExclude,omitempty" form:"dexExclude"`
	OnlyDirectRoutes     string `json:"onlyDirectRoutes,omitempty" form:"onlyDirectRoutes"`
	AsLegacyTransaction  string `json:"asLegacyTransaction,omitempty" form:"asLegacyTransaction"`
	PlatformFeeBps       string `json:"platformFeeBps,omitempty" form:"platformFeeBps"`
	MaxAccounts          string `json:"maxAccounts,omitempty" form:"maxAccounts"`
	QuoteType            string `json:"quoteType,omitempty" form:"quoteType"`
}

// JupiterQuoteResponse represents the response from Jupiter quote API
type JupiterQuoteResponse struct {
	InputMint               string            `json:"inputMint"`
	InAmount                string            `json:"inAmount"`
	OutputMint              string            `json:"outputMint"`
	OutAmount               string            `json:"outAmount"`
	OtherAmountThreshold    string            `json:"otherAmountThreshold"`
	SwapMode                string            `json:"swapMode"`
	SlippageBps             int               `json:"slippageBps"`
	PlatformFee             *PlatformFee      `json:"platformFee,omitempty"`
	PriceImpactPct          string            `json:"priceImpactPct"`
	RoutePlan               []RoutePlanStep   `json:"routePlan"`
	ContextSlot             int64             `json:"contextSlot"`
	TimeTaken               float64           `json:"timeTaken"`
}

// PlatformFee represents platform fee structure
type PlatformFee struct {
	Amount      string `json:"amount"`
	FeeBps      int    `json:"feeBps"`
}

// RoutePlanStep represents a step in the route plan
type RoutePlanStep struct {
	SwapInfo SwapInfo `json:"swapInfo"`
	Percent  int      `json:"percent"`
}

// SwapInfo contains information about the swap
type SwapInfo struct {
	AmmKey     string `json:"ammKey"`
	Label      string `json:"label"`
	InputMint  string `json:"inputMint"`
	OutputMint string `json:"outputMint"`
	InAmount   string `json:"inAmount"`
	OutAmount  string `json:"outAmount"`
	FeeAmount  string `json:"feeAmount"`
	FeeMint    string `json:"feeMint"`
}

// JupiterSwapRequest represents the request to get swap transaction from Jupiter
type JupiterSwapRequest struct {
	QuoteResponse                JupiterQuoteResponse `json:"quoteResponse" binding:"required"`
	UserPublicKey               string               `json:"userPublicKey" binding:"required"`
	WrapAndUnwrapSol            bool                 `json:"wrapAndUnwrapSol,omitempty"`
	UseSharedAccounts           bool                 `json:"useSharedAccounts,omitempty"`
	FeeAccount                  string               `json:"feeAccount,omitempty"`
	TrackingAccount             string               `json:"trackingAccount,omitempty"`
	ComputeUnitPriceMicroLamports *int64             `json:"computeUnitPriceMicroLamports,omitempty"`
	PriorityLevelWithMaxLamports *PriorityLevel     `json:"priorityLevelWithMaxLamports,omitempty"`
	AsLegacyTransaction         bool                 `json:"asLegacyTransaction,omitempty"`
	UseTokenLedger              bool                 `json:"useTokenLedger,omitempty"`
	DestinationTokenAccount     string               `json:"destinationTokenAccount,omitempty"`
}

// PriorityLevel represents priority level for transactions
type PriorityLevel struct {
	PriorityLevel        string `json:"priorityLevel"`
	MaxLamports          int64  `json:"maxLamports"`
}

// JupiterSwapResponse represents the response from Jupiter swap API
type JupiterSwapResponse struct {
	SwapTransaction             string `json:"swapTransaction"`
	LastValidBlockHeight        int64  `json:"lastValidBlockHeight"`
	PriorityFeeRecommendation   *PriorityFeeRecommendation `json:"priorityFeeRecommendation,omitempty"`
	ComputeUnitLimit            *int64 `json:"computeUnitLimit,omitempty"`
	DynamicSlippageReport       *DynamicSlippageReport `json:"dynamicSlippageReport,omitempty"`
	SimulationError             *SimulationError `json:"simulationError,omitempty"`
}

// PriorityFeeRecommendation represents priority fee recommendation
type PriorityFeeRecommendation struct {
	PriorityLevelWithMaxLamports []PriorityLevel `json:"priorityLevelWithMaxLamports"`
}

// DynamicSlippageReport represents dynamic slippage report
type DynamicSlippageReport struct {
	SlippageBps int    `json:"slippageBps"`
	OtherAmount string `json:"otherAmount"`
}

// SimulationError represents simulation error details
type SimulationError struct {
	Error string `json:"error"`
	Logs  []string `json:"logs"`
}
