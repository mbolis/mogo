package fonts

import (
	_ "embed"
	"io"
	"os"
	"os/exec"
	"strings"
)

//go:embed fonts.conf
var conf string

func Conf(w io.Writer) error {
	pwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	notoCOLR, err := exec.Command("fc-match", "-f", `%{file}\n`, "Noto Color Emoji").Output()
	if err != nil {
		panic(err)
	}

	r := strings.NewReplacer(
		"$PWD", string(pwd),
		"$NOTO_COLR", strings.TrimSpace(string(notoCOLR)),
	)
	_, err = r.WriteString(w, conf)
	return err
}

func WriteConf(path string) error {
	tmpFontsConf, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer tmpFontsConf.Close()

	return Conf(tmpFontsConf)
}
