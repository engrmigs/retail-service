package zatca

import (
	h "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/helpers"
	s "sra-git.yondu.technology/platforms/internal/dynamic-cms/go-core.git/src/services"

	cfg "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/config"
	d "sra-git.yondu.technology/platforms/internal/vessell/malibu/retail-service.git/src/services/device"
)

const (
	Module = "zatca"
)

type Data struct {
	Device            d.Device          `json:"device"`
	CsrData           CsrData           `json:"csrData"`
	SimplifiedInvoice SimplifiedInvoice `json:"simplifiedInvoice"`
}

func (data Data) Onboard() (device d.Device, response s.Response, err error) {
	response, err = (s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/onboard",
		Method: "POST",
		Body:   data,
	}).Consume()
	if err != nil {
		return
	}

	h.Copy(response.Data, &device)

	return
}

func (data Data) Report() (device d.Device, statusCode int, err error) {
	res, err := (s.Request{
		Uri:    cfg.Services[Module] + "/api/v1/" + Module + "/report",
		Method: "POST",
		Body:   data,
	}).Consume()
	if err != nil {
		return
	}

	statusCode = res.StatusCode
	h.Copy(res.Data, &device)

	return
}
