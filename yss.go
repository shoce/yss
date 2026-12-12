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
	TrashDir string
	ReadPass string
	WritePass string
	NameRe *regexp.Regexp
	EF = fmt.Errorf
	F = fmt.Sprintf
)

func yss(rw http.ResponseWriter, req *http.Request) {
	authpass := req.Header.Get(AuthHeaderName)
	perr(F("DEBUG Authorization [%s]", authpass))
	forbidden := false
	switch req.Method {
	case http.MethodGet, http.MethodHead:
		if authpass != ReadPass && authpass != WritePass { forbidden = true }
	case http.MethodPut, http.MethodDelete:
		if authpass != WritePass { forbidden = true }
	default:
		forbidden = true
	}
	fname := req.URL.Path
	if forbidden {
		perr(F("INFO %s [%s] ACCESS DENIED", req.Method, fname))
		rw.WriteHeader(http.StatusForbidden)
		return
	}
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

	perr(F("DEBUG %s [%s]", req.Method, fname))

	switch req.Method {

	case http.MethodHead:

		finfo, err := os.Stat(path.Join(DataDir, fname))
		if err!=nil {
			if os.IsNotExist(err) {
				perr(F("INFO file [%s] not found", fname))
				rw.WriteHeader(http.StatusNotFound)
				return
			} else {
				perr(F("ERROR stat file [%s] %v", fname, err))
				rw.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
		if finfo!=nil && ! finfo.Mode().IsRegular() {
			perr(F("ERROR file [%s] is not a regular file", fname))
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		perr(F("DEBUG %s [%s] mtime<%s>", req.Method, fname, fmttime(finfo.ModTime())))
		rw.Header().Set("Date", finfo.ModTime().Format(time.RFC1123))
		rw.WriteHeader(http.StatusOK)
		return

	case http.MethodGet:

		finfo, err := os.Stat(path.Join(DataDir, fname))
		if err!=nil {
			if os.IsNotExist(err) {
				perr(F("INFO file [%s] not found", fname))
				rw.WriteHeader(http.StatusNotFound)
				return
			} else {
				perr(F("ERROR stat file [%s] %v", fname, err))
				rw.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
		if finfo!=nil && ! finfo.Mode().IsRegular() {
			perr(F("ERROR file [%s] is not a regular file", fname))
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		bb, err := ioutil.ReadFile(path.Join(DataDir, fname))
		if err!=nil {
			perr(F("ERROR read file [%s] %v", fname, err))
			rw.WriteHeader(http.StatusNotFound)
			return
		}
		perr(F("DEBUG %s [%s] mtime<%s> len<%d>", req.Method, fname, fmttime(finfo.ModTime()), len(bb)))
		//rw.Header().Set("Content-Type", "application/x-yaml")
		rw.Header().Set("Date", finfo.ModTime().Format(time.RFC1123))
		rw.WriteHeader(http.StatusOK)
		_, err = rw.Write(bb)
		if err!=nil {
			perr(F("ERROR write response %v", err))
			return
		}

	case http.MethodPut:

		if req.ContentLength > ContentLengthLimit {
			perr(F("ERROR request content length <%d> is more than allowed <%d>", req.ContentLength, ContentLengthLimit))
			rw.WriteHeader(http.StatusBadRequest)
			return
		}
		finfo, err := os.Stat(path.Join(DataDir, fname))
		if err!=nil {
			if os.IsNotExist(err) {
				perr(F("INFO file [%s] NEW FILE", fname))
			} else {
				perr(F("ERROR stat file [%s] %v", fname, err))
				rw.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
		if finfo!=nil && ! finfo.Mode().IsRegular() {
			perr(F("ERROR file [%s] is not a regular file", fname))
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		bb, err := ioutil.ReadAll(req.Body)
		if err!=nil {
			perr(F("ERROR read request body %v", err))
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		perr(F("DEBUG %s [%s] len<%d>", req.Method, fname, len(bb)))
		fnametemp := fname + "..yss.temp"
		err = os.WriteFile(path.Join(DataDir, fnametemp), bb, 0600)
		if err!=nil {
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

	case http.MethodDelete:

		finfo, err := os.Stat(path.Join(DataDir, fname))
		if err!=nil {
			if os.IsNotExist(err) {
				perr(F("INFO file [%s] not found", fname))
				rw.WriteHeader(http.StatusOK)
				return
			} else {
				perr(F("ERROR stat file [%s] %v", fname, err))
				rw.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
		if finfo!=nil && ! finfo.Mode().IsRegular() {
			perr(F("ERROR file [%s] is not a regular file", fname))
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		err = os.Mkdir(TrashDir, 0700)
		if err!=nil {
			perr(F("ERROR mkdir [%s] %v", TrashDir, err))
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		err = os.Rename(path.Join(DataDir, fname), path.Join(TrashDir, fname))
		if err!=nil {
			perr(F("ERROR rename ([%s] [%s]) %v",path.Join(DataDir, fname), path.Join(TrashDir, fname), err))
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
	TrashDir = path.Join(DataDir, "trash")
	if v := os.Getenv("ReadPass"); v!="" { ReadPass = v }
	perr(F("DEBUG ReadPass [%s]", ReadPass))
	if v := os.Getenv("WritePass"); v!="" { WritePass = v }
	perr(F("DEBUG WritePass [%s]", WritePass))
}

func main() {
	http.HandleFunc("/", yss)
	go func() {
		for {
			perr(F("INFO serving http requests on [%s]", ListenAddr))
			err := http.ListenAndServe(ListenAddr, nil)
			if err!=nil { perr(F("ERROR http listen %+v", err)) }
			retryinterval := 3 * time.Second
			perr(F("INFO retrying http listen in <%s>", retryinterval.Truncate(time.Second)))
			time.Sleep(retryinterval)
		}
	}()
	for { time.Sleep(11 * time.Second) }
}

