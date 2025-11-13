package client

// Amount represents an amount of money.
type Amount float32

// Customer represents a customer.
type Customer struct {
	Email         string           `json:"email"`
	Phone         string           `json:"phone"`
	FirstName     string           `json:"firstName"`
	LastName      string           `json:"lastName"`
	Metadata      []map[string]any `json:"metadata"`
	Id            string           `json:"id,omitempty"`
	TransactionId string           `json:"transactionId,omitempty"`
	CreatedAt     string           `json:"createdAt,omitempty"`
}

// VirtualAccount represents a virtual account for bank Transfer.
type VirtualAccount struct {
	BusinessId  string   `json:"businessId"`
	Amount      Amount   `json:"amount"`
	Currency    string   `json:"currency"`
	OrderId     string   `json:"orderId"`
	Description string   `json:"description"`
	Customer    Customer `json:"customer"`
}

// VirtualAccountRespData represents the response data for Bank Transfer.
type VirtualAccountRespData struct {
	BusinessId                string   `json:"businessId"`
	Amount                    Amount   `json:"amount"`
	Currency                  string   `json:"currency"`
	OrderId                   string   `json:"orderId"`
	Description               string   `json:"description"`
	Customer                  Customer `json:"customer"`
	Id                        string   `json:"id"`
	MerchantId                string   `json:"merchantId"`
	VirtualBankCode           string   `json:"virtualBankCode"`
	VirtualBankAccountNumber  string   `json:"virtualBankAccountNumber"`
	BusinessBankAccountNumber string   `json:"businessBankAccountNumber"`
	BusinessBankCode          string   `json:"businessBankCode"`
	TransactionId             string   `json:"transactionId"`
	Status                    string   `json:"status"`
	ExpiredAt                 string   `json:"expiredAt"`
	SettlementType            string   `json:"settlementType"`
	CreatedAt                 string   `json:"createdAt"`
}

// VirtualTxnResponse represents the response data validating bank transfer transaction.
type VirtualTxnResponse struct {
	Status  bool                   `json:"status"`
	Message string                 `json:"message"`
	Data    VirtualAccountRespData `json:"data"`
}

// NipTransactionData represents the data for a Nip Transaction
type NipTransactionData struct {
	OriginatorAccountNumber string `json:"originatoraccountnumber"`
	OriginatorName          string `json:"originatorname"`
	BankName                string `json:"bankname"`
	BankCode                string `json:"bankcode"`
	Amount                  Amount `json:"amount"`
	Narration               string `json:"narration"`
	CrAccountName           string `json:"craccountname"`
	CrAccount               string `json:"craccount"`
	PaymentReference        string `json:"paymentreference"`
	SessionId               string `json:"sessionid"`
	Id                      string `json:"id"`
	RequestDate             string `json:"requestdate"`
	NibssResponse           string `json:"nibssresponse"`
	SendStatus              string `json:"sendstatus"`
	SendResponse            string `json:"sendresponse"`
	TransactionId           string `json:"transactionId"`
	TransactionStatus       string `json:"transactionStatus"`
	Log                     string `json:"log"`
	CreatedAt               string `json:"createdAt"`
}

// Transaction Response Status Data
type TransactionStatusData struct {
	Id                          string             `json:"id"`
	MerchantId                  string             `json:"merchantId"`
	BusinessId                  string             `json:"businessId"`
	Channel                     string             `json:"channel"`
	CallbackUrl                 string             `json:"callbackUrl"`
	FeeAmount                   Amount             `json:"feeAmount"`
	BusinessName                string             `json:"businessName"`
	Currency                    string             `json:"currency"`
	Status                      string             `json:"status"`
	StatusReason                string             `json:"statusReason"`
	SettlementType              string             `json:"settlementType"`
	CreatedAt                   string             `json:"createdAt"`
	UpdatedAt                   string             `json:"updatedAt"`
	NgnVirtualBankAccountNumber string             `json:"ngnVirtualBankAccountNumber"`
	NgnVirtualBankCode          string             `json:"ngnVirtualBankCode"`
	UsdVirtualAccountNumber     string             `json:"usdVirtualAccountNumber"`
	UsdVirtualBankCode          string             `json:"usdVirtualBankCode"`
	Amount                      Amount             `json:"amount"`
	OrderId                     string             `json:"orderId"`
	Description                 string             `json:"description"`
	PaymentMethodId             Amount             `json:"paymentMethodId"`
	SessionId                   string             `json:"sessionId"`
	IsAmountDiscrepant          bool               `json:"isAmountDiscrepant"`
	AmountSent                  Amount             `json:"amountSent"`
	NipTransaction              NipTransactionData `json:"nipTransaction"`
	VirtualAccount              struct {
		BusinessId                string   `json:"businessId"`
		Amount                    Amount   `json:"amount"`
		Currency                  string   `json:"currency"`
		OrderId                   string   `json:"orderId"`
		Description               string   `json:"description"`
		Customer                  Customer `json:"customer"`
		Id                        string   `json:"id"`
		MerchantId                string   `json:"merchantId"`
		VirtualBankCode           string   `json:"virtualBankCode"`
		VirtualBankAccountNumber  string   `json:"virtualBankAccountNumber"`
		BusinessBankAccountNumber string   `json:"businessBankAccountNumber"`
		BusinessBankCode          string   `json:"businessBankCode"`
		TransactionId             string   `json:"transactionId"`
		Status                    string   `json:"status"`
		ExpiredAt                 string   `json:"expiredAt"`
		SettlementType            string   `json:"settlementType"`
		CreatedAt                 string   `json:"createdAt"`
	} `json:"virtualAccount"`
	Customer Customer `json:"customer"`
}

// Transaction Response
type TransactionStatus struct {
	Status  bool                  `json:"status"`
	Message string                `json:"message"`
	Data    TransactionStatusData `json:"data"`
}
