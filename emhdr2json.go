package emhdr2json

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"net/mail"
	"os"
	"slices"
	"time"
)

type AddrInfo struct {
	Name string `json:"name"`
	Addr string `json:"addr"`
}

type MailHeaderInfo struct {
	Raw     map[string][]string `json:"raw"`
	Date    time.Time           `json:"date"`
	From    AddrInfo            `json:"from"`
	Subject string              `json:"subject"`
	To      []AddrInfo          `json:"to"`
	Cc      []AddrInfo          `json:"cc"`
	Bcc     []AddrInfo          `json:"bcc"`
}

type MailHeader struct{ mail.Header }

func (h MailHeader) ConvertAddrInfo(addr *mail.Address) AddrInfo {
	return AddrInfo{
		Name: addr.Name,
		Addr: addr.Address,
	}
}

func (h MailHeader) ConvertAddrInfoAll(addrs []*mail.Address) []AddrInfo {
	var original iter.Seq[*mail.Address] = slices.Values(addrs)
	var mapd iter.Seq[AddrInfo] = func(yield func(AddrInfo) bool) {
		for orig := range original {
			var converted AddrInfo = h.ConvertAddrInfo(orig)
			if !yield(converted) {
				return
			}
		}
	}
	return slices.Collect(mapd)
}

func (h MailHeader) ConvertFromAddrAll(
	addrs []AddrInfo,
) (fadr AddrInfo, found bool) {
	var empty AddrInfo
	switch len(addrs) {
	case 1:
		return addrs[0], true
	default:
		return empty, false
	}
}

func (h MailHeader) ToHeaderInfo() (MailHeaderInfo, error) {
	var raw map[string][]string = h.Header
	dinf, derr := h.Timestamp()

	fromsr, ferr := h.From()
	var froms []AddrInfo = h.ConvertAddrInfoAll(fromsr)
	frm, _ := h.ConvertFromAddrAll(froms)

	tosr, terr := h.To()
	var tos []AddrInfo = h.ConvertAddrInfoAll(tosr)

	ccsr, cerr := h.Cc()
	var ccs []AddrInfo = h.ConvertAddrInfoAll(ccsr)

	bccsr, berr := h.Bcc()
	var bccs []AddrInfo = h.ConvertAddrInfoAll(bccsr)

	subs, subok := raw["Subject"]
	var subj string
	if subok && 0 < len(subs) {
		subj = subs[0]
	}

	return MailHeaderInfo{
			Raw:     raw,
			Date:    dinf,
			From:    frm,
			Subject: subj,
			To:      tos,
			Cc:      ccs,
			Bcc:     bccs,
		}, errors.Join(
			derr,
			ferr,
			ferr,
			terr,
			cerr,
			berr,
		)
}

func (h MailHeader) From() ([]*mail.Address, error) {
	return h.Header.AddressList("From")
}

func (h MailHeader) GetAddrs(typ string) ([]*mail.Address, error) {
	addrs, err := h.Header.AddressList(typ)
	if errors.Is(err, mail.ErrHeaderNotPresent) {
		return nil, nil
	}
	return addrs, err
}

func (h MailHeader) To() ([]*mail.Address, error) {
	return h.GetAddrs("To")
}

func (h MailHeader) Cc() ([]*mail.Address, error) {
	return h.GetAddrs("Cc")
}

func (h MailHeader) Bcc() ([]*mail.Address, error) {
	return h.GetAddrs("Bcc")
}

func (h MailHeader) Timestamp() (time.Time, error) {
	return h.Header.Date()
}

func (h MailHeader) Raw() map[string][]string {
	return h.Header
}

func (h MailHeader) ToJSON(wtr *json.Encoder) error {
	hinf, err := h.ToHeaderInfo()
	return errors.Join(
		err,
		wtr.Encode(hinf),
	)
}

func (h MailHeader) ToJSONRaw(wtr *json.Encoder) error {
	var raw map[string][]string = h.Raw()
	return wtr.Encode(raw)
}

func ReaderToHeader(rdr io.Reader) (MailHeader, error) {
	msg, err := mail.ReadMessage(rdr)
	if nil != err {
		return MailHeader{}, err
	}

	return MailHeader{Header: msg.Header}, nil
}

func RdrToHdrToJSONToWtr(rdr io.Reader, wtr io.Writer) error {
	hdr, err := ReaderToHeader(rdr)
	if nil != err {
		return err
	}

	var enc *json.Encoder = json.NewEncoder(wtr)
	return hdr.ToJSON(enc)
}

func StdinToMailHdrToParsedToJSONToStdout() error {
	var bwtr *bufio.Writer = bufio.NewWriter(os.Stdout)
	return errors.Join(
		RdrToHdrToJSONToWtr(bufio.NewReader(os.Stdin), bwtr),
		bwtr.Flush(),
	)
}
