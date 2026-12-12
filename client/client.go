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
	Timeout time.Duration `yaml:"timeout"`
	DEBUG bool `yaml:"DEBUG"`
}
func (client *YssClient) Delete(name string) (error) {
	httpclient := &http.Client{}
	if v := client.Timeout; v>0 { httpclient.Timeout = v }
	if client.DEBUG { perr(F("DEBUG YssDelete name[%s]", client.Url)) }
	req, err := http.NewRequest(http.MethodDelete, client.Url+name, nil)
	req.Header.Set(AuthHeaderName, client.Pass)
	if err!=nil { return err }
	resp, err := httpclient.Do(req)
	if err!=nil { return err }
	if resp.StatusCode != 200 {
		return EF("yss response status <%d>[%s]", resp.StatusCode, resp.Status)
	}
	return nil
}
func (client *YssClient) Head(name string) (http.Header, error) {
	httpclient := &http.Client{}
	if v := client.Timeout; v>0 { httpclient.Timeout = v }
	if client.DEBUG { perr(F("DEBUG YssHead name[%s]", name)) }
	req, err := http.NewRequest(http.MethodHead, client.Url+name, nil)
	if err!=nil { return nil, err }
	req.Header.Set(AuthHeaderName, client.Pass)
	resp, err := httpclient.Do(req)
	if err!=nil { return nil, err }
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return resp.Header, EF("yss response status <%d>[%s]", resp.StatusCode, resp.Status)
	}
	return resp.Header, nil
}
func (client *YssClient) Get(name string) ([]byte, error) {
	httpclient := &http.Client{}
	if v := client.Timeout; v>0 { httpclient.Timeout = v }
	if client.DEBUG { perr(F("DEBUG YssGet name[%s]", name)) }
	req, err := http.NewRequest(http.MethodGet, client.Url+name, nil)
	if err!=nil { return nil, err }
	req.Header.Set(AuthHeaderName, client.Pass)
	resp, err := httpclient.Do(req)
	if err!=nil { return nil, err }
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, EF("yss response status <%d>[%s]", resp.StatusCode, resp.Status)
	}
	rbb, err := io.ReadAll(resp.Body)
	if err!=nil { return nil, err }
	return rbb, nil
}
func (client *YssClient) Put(name string, rbb []byte) (error) {
	httpclient := &http.Client{}
	if v := client.Timeout; v>0 { httpclient.Timeout = v }
	if client.DEBUG { perr(F("DEBUG YssPut name[%s] len<%d>", client.Url, len(rbb))) }
	req, err := http.NewRequest(http.MethodPut, client.Url+name, bytes.NewBuffer(rbb))
	if err!=nil { return err }
	req.Header.Set(AuthHeaderName, client.Pass)
	resp, err := httpclient.Do(req)
	if err!=nil { return err }
	if resp.StatusCode != 200 {
		return EF("yss response status <%d>[%s]", resp.StatusCode, resp.Status)
	}
	return nil
}
func perr(msg string) {
	t := time.Now().Local()
	ts := F( "%d:%02d%02d:%02d%02d:-", t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute())
	fmt.Fprint(os.Stderr, ts+SP+msg+NL)
}

