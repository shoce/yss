/*
YSS
Slingshot Storage System
*/
package client
import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)
const (
	AuthHeaderName = "Authorization"
	SP = " "
	NL = "\n"
)
var (
	DEBUG bool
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
	fileurl := client.Url + name
	client.perr(F("DEBUG YssDelete [%s]", fileurl))
	req, err := http.NewRequest(http.MethodDelete, fileurl, nil)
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
	fileurl := client.Url + name
	client.perr(F("DEBUG YssHead [%s]", fileurl))
	req, err := http.NewRequest(http.MethodHead, fileurl, nil)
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
	fileurl := client.Url + name
	client.perr(F("DEBUG YssGet [%s]", fileurl))
	req, err := http.NewRequest(http.MethodGet, fileurl, nil)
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
	fileurl := client.Url + name
	client.perr(F("DEBUG YssPut [%s] len<%d>", fileurl, len(rbb)))
	req, err := http.NewRequest(http.MethodPut, fileurl, bytes.NewBuffer(rbb))
	if err!=nil { return err }
	req.Header.Set(AuthHeaderName, client.Pass)
	resp, err := httpclient.Do(req)
	if err!=nil { return err }
	if resp.StatusCode != 200 {
		return EF("yss response status <%d>[%s]", resp.StatusCode, resp.Status)
	}
	return nil
}
func (client *YssClient) perr(msg string) {
	if strings.HasPrefix(msg, "DEBUG") && ! client.DEBUG { return }
	perr(msg)
}
func fmttime(t time.Time) string {
	ts := F("%d:%02d%02d:%02d%02d-", t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute())
	if _, tzoffset := t.Zone(); tzoffset==0 { ts += "+" } else { ts += "-" }
	return ts
}
func perr(msg string) {
	if strings.HasPrefix(msg, "DEBUG") && ! DEBUG { return }
	fmt.Fprint(os.Stderr, "<"+fmttime(time.Now().Local())+">"+SP+msg+NL)
}

