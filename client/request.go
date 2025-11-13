package client

import (
	"context"
	"fmt"
)

type BankTransferOptions struct {
	Headers map[string]string
}

func (c *Client) BankTransfer(body VirtualAccount, ctx context.Context, opts ...BankTransferOptions) (VirtualAccount, error) {

	var result VirtualAccount

	headers := make(map[string]string)
	if len(opts) > 0 && opts[0].Headers != nil {
		headers = opts[0].Headers
	}

	path := "/bank-transfer/api/v1/bankTransfer/virtualAccount"
	err := c.doRequest(ctx, "POST", path, body, headers, result)
	if err != nil {
		return VirtualAccount{}, err
	}

	return result, nil
}

func (c *Client) ValidateBankTransfer(transactionId string, ctx context.Context) (VirtualTxnResponse, error) {

	var path = fmt.Sprintf("/virtual-account/%s/validate", transactionId)

	var result VirtualTxnResponse

	err := c.doRequest(ctx, "GET", path, nil, nil, result)
	if err != nil {
		return VirtualTxnResponse{}, err
	}

	return result, nil
}
