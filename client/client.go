package client
import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)
const (
	AuthHeaderName = "Authorization"
	SP = " "
	NL = "\n"
)
var (
	EF = fmt.Errorf
	F = fmt.Sprintf
)
type YssClient struct {
	Url string `yaml:"-"`
	Pass string `yaml:"pass"`
	DEBUG bool `yaml:"DEBUG"`
}
func (client *YssClient) Delete(name string) (error) {
	if client.DEBUG { perr(F("DEBUG YssDelete name[%s]", client.Url)) }
	req, err := http.NewRequest(http.MethodDelete, client.Url+name, nil)
	req.Header.Set(AuthHeaderName, client.Pass)
	if err!=nil { return err }
	resp, err := http.DefaultClient.Do(req)
	if err!=nil { return err }
	if resp.StatusCode != 200 { return EF("yss response status %s", resp.Status) }
	return nil
}
func (client *YssClient) Get(name string) ([]byte, error) {
	if client.DEBUG { perr(F("DEBUG YssGet name[%s]", name)) }
	req, err := http.NewRequest(http.MethodGet, client.Url+name, nil)
	if err!=nil { return nil, err }
	req.Header.Set(AuthHeaderName, client.Pass)
	resp, err := http.DefaultClient.Do(req)
	if err!=nil { return nil, err }
	if resp.StatusCode != 200 {
		return nil, EF("yss response status <%d>[%s]", resp.StatusCode, resp.Status)
	}
	rbb, err := io.ReadAll(resp.Body)
	if err!=nil { return nil, err }
	return rbb, nil
}
func (client *YssClient) Put(name string, rbb []byte) (error) {
	if client.DEBUG { perr(F("DEBUG YssPut name[%s] len<%d>", client.Url, len(rbb))) }
	req, err := http.NewRequest(http.MethodPut, client.Url+name, bytes.NewBuffer(rbb))
	if err!=nil { return err }
	req.Header.Set(AuthHeaderName, client.Pass)
	resp, err := http.DefaultClient.Do(req)
	if err!=nil { return err }
	if resp.StatusCode != 200 { return EF("yss response status %s", resp.Status) }
	return nil
}
func perr(msg string) {
	t := time.Now().Local()
	ts := F( "%d:%02d%02d:%02d%02d:-", t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute())
	fmt.Fprint(os.Stderr, ts+SP+msg+NL)
}

