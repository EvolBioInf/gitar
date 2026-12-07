// The package util collects utilities for the program gitar.
package util

import (
	"fmt"
	"github.com/evolbioinf/clio"
	"log"
	"os"
)

var name, version, date string

// Version prints the program name, version, date, author, author email, and license before it exits.
func Version() {
	author := "EvolBioInf"
	email := "mourato|haubold@evolbio.mpg.de"
	license := "Gnu General Public License, " +
		"https://www.gnu.org/licenses/gpl.html"
	clio.PrintInfo(name, version, date,
		author, email, license)
	os.Exit(0)
}

// PrepLog takes as argument the program name and sets this as the prefix for error messages from the log package.
func PrepLog(progName string) {
	m := fmt.Sprintf("%s: ", progName)
	log.SetPrefix(m)
	log.SetFlags(0)
	name = progName
}

// Check takes as argument an error. If that error is not nil, the program is exited with the error message.
func Check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
