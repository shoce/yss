package config
import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
	yaml "gopkg.in/yaml.v3"
)
const (
	SP = " "
	NL = "\n"
)
var (
	EF = fmt.Errorf
	F = fmt.Sprintf
)
type YssConfig struct {
	YssUrl string `yaml:"-"`
	DEBUG bool `yaml:"DEBUG"`
}
func (config *YssConfig) Get() error {
	req, err := http.NewRequest(http.MethodGet, config.YssUrl, nil)
	if err!=nil { return err }
	resp, err := http.DefaultClient.Do(req)
	if err!=nil { return err }
	if resp.StatusCode!=200 { return EF("yss response status %s", resp.Status) }
	rbb, err := io.ReadAll(resp.Body)
	if err!=nil { return err }
	if err := yaml.Unmarshal(rbb, config); err != nil { return err }
	if config.DEBUG { perr(F("DEBUG Config.Get %+v", config)) }
	return nil
}
func (config *YssConfig) Put() error {
	if config.DEBUG { perr(F("DEBUG Config.Put %s %+v", config.YssUrl, config)) }
	rbb, err := yaml.Marshal(config)
	if err!=nil { return err }
	req, err := http.NewRequest(http.MethodPut, config.YssUrl, bytes.NewBuffer(rbb))
	if err!=nil { return err }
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
