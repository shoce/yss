/*
yaml storage system
*/
/*
GoGet
GoFmt
GoBuildNull
*/
package main
import (
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"path"
	"regexp"
	"strings"
	"time"
)
const (
	SP = " "
	NL = "\n"
	NameReString = "^[a-z][-.a-z0-9]*$"
	ContentLengthLimit = 108 * 1024
	ListenAddrDef = ":80"
	DataDirDef = "/yss/"
	AuthHeaderName = "Authorization"
)
var (
	DEBUG bool
	ListenAddr string = ListenAddrDef
	DataDir string = DataDirDef
	ReadPass string
	WritePass string
	NameRe *regexp.Regexp
	EF = fmt.Errorf
	F = fmt.Sprintf
)

func yss(rw http.ResponseWriter, req *http.Request) {
	authpass := req.Header.Get(AuthHeaderName)
	perr(F("DEBUG Authorization [%s]", authpass))
	if authpass != ReadPass && authpass != WritePass {
		rw.WriteHeader(http.StatusUnauthorized)
		return
	}
	fname := req.URL.Path
	fname = strings.Trim(fname, "/")
	if fname=="" {
		perr("ERROR name empty")
		rw.WriteHeader(http.StatusBadRequest)
		return
	}
	if ! NameRe.MatchString(fname) {
		perr(F("ERROR name [%s] does not match the allowed regexp", fname))
		rw.WriteHeader(http.StatusBadRequest)
		return
	}

	switch req.Method {

	case http.MethodGet:

		bb, err := ioutil.ReadFile(path.Join(DataDir, fname))
		if err!=nil {
			perr(F("ERROR read file [%s] %v", fname, err))
			rw.WriteHeader(http.StatusNotFound)
			return
		}
		perr(F("DEBUG GET [%s]", fname))
		//rw.Header().Set("Content-Type", "application/x-yaml")
		rw.WriteHeader(http.StatusOK)
		_, err = rw.Write(bb)
		if err!=nil {
			perr(F("ERROR write response %v", err))
		}

	case http.MethodPut:

		if authpass != WritePass {
			perr(F("ERROR put file [%s] ACCESS DENIED", fname))
			rw.WriteHeader(http.StatusForbidden)
			return
		}
		if req.ContentLength > ContentLengthLimit {
			perr(F("ERROR request content length <%d> is more than allowed <%d>", req.ContentLength, ContentLengthLimit))
			rw.WriteHeader(http.StatusBadRequest)
			return
		}
		finfo, err := os.Stat(path.Join(DataDir, fname))
		if err!=nil {
			perr(F("ERROR stat file [%s] %v", fname, err))
			if os.IsNotExist(err) {
				rw.WriteHeader(http.StatusNotFound)
			} else {
				rw.WriteHeader(http.StatusInternalServerError)
			}
			return
		}
		if ! finfo.Mode().IsRegular() {
			perr(F("ERROR file [%s] is not a regular file", fname))
			rw.WriteHeader(http.StatusInternalServerError)
		}
		bb, err := ioutil.ReadAll(req.Body)
		if err!=nil {
			perr(F("ERROR read request body %v", err))
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		perr(F("DEBUG put file [%s] len <%d>", fname, req.ContentLength))
		fnametemp := fname + ".temp"
		err = os.WriteFile(path.Join(DataDir, fnametemp), bb, 0644)
		if err != nil {
			perr(F("ERROR write file [%s] %v", fnametemp, err))
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		err = os.Rename(path.Join(DataDir, fnametemp), path.Join(DataDir, fname))
		if err!=nil {
			perr(F("ERROR rename ([%s] [%s]) %v", fnametemp, fname, err))
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		rw.WriteHeader(http.StatusOK)

	default:

		rw.WriteHeader(http.StatusBadRequest)
		return

	}

	return
}

func fmttime(t time.Time) string {
	ts := F(
		"%d:%02d%02d:%02d%02d",
		t.Year()%1000, t.Month(), t.Day(), t.Hour(), t.Minute(),
	)
	// https://pkg.go.dev/time#Time.Zone
	if _, tzoffset := t.Zone(); tzoffset==0 { ts += "+" } else { ts += "-" }
	return ts
}
func perr(msgtext string) {
	if strings.HasSuffix(msgtext, "DEBUG ") && !DEBUG { return }
	tnow := time.Now()
	fmt.Fprint(os.Stderr, "<"+fmttime(tnow)+">"+SP+msgtext+NL)
}

func init() {
	NameRe = regexp.MustCompile(NameReString)
	if v := os.Getenv("DEBUG"); v!="" { DEBUG = true }
	perr(F("DEBUG <%t>", DEBUG))
	if v := os.Getenv("ListenAddr"); v!="" { ListenAddr = v }
	perr(F("DEBUG ListenAddr [%s]", ListenAddr))
	if v := os.Getenv("DataDir"); v!="" { DataDir = v }
	perr(F("DEBUG DataDir [%s]", DataDir))
	if v := os.Getenv("ReadPass"); v!="" { ReadPass = v }
	perr(F("DEBUG ReadPass [%s]", ReadPass))
	if v := os.Getenv("WritePass"); v!="" { WritePass = v }
	perr(F("DEBUG WritePass [%s]", WritePass))
}

func main() {
	http.HandleFunc("/", yss)
	go func() {
		for {
			perr(F("serving http requests on [%s]", ListenAddr))
			err := http.ListenAndServe(ListenAddr, nil)
			if err!=nil { perr(F("ERROR http listen %+v", err)) }
			retryinterval := 3 * time.Second
			perr(F("retrying http listen in <%s>", retryinterval.Truncate(time.Second)))
			time.Sleep(retryinterval)
		}
	}()
	for { time.Sleep(11 * time.Second) }
}

