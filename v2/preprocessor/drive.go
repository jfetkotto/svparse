package preprocessor

// driveName stands for the `unconnected_drive setting among the names of
// macros, as nettypeName does for `default_nettype: a caller carrying a Macros
// from file to file sees the setting change as it sees a definition change. No
// macro can have the name.
const driveName = "`unconnected_drive"

// Drive is the setting of `unconnected_drive (LRM 22.9): what the unconnected
// input ports of a module declared while it is in force are pulled to.
type Drive uint8

const (
	// DriveNone: no `unconnected_drive is in force, so an unconnected input
	// floats.
	DriveNone Drive = iota
	// DrivePull0: unconnected inputs are pulled to 0.
	DrivePull0
	// DrivePull1: unconnected inputs are pulled to 1.
	DrivePull1
)

// drives are the words the directive takes, by Drive.
var drives = [...]string{"", "pull0", "pull1"}

// String is the word the directive was given, or "" if none is in force.
func (d Drive) String() string {
	if int(d) < len(drives) {
		return drives[d]
	}
	return ""
}

// trackDrive follows `unconnected_drive, and `nounconnected_drive and
// `resetall, which end it (LRM 22.3, 22.9). An argument checkDirective
// rejects leaves the setting as it was.
func (p *preprocessor) trackDrive(tok Token, args []Token) {
	switch tok.Text {
	case "resetall", "nounconnected_drive":
		p.drive = DriveNone
		p.note(driveName)
	case "unconnected_drive":
		if len(args) != 1 {
			return
		}
		for i := 1; i < len(drives); i++ {
			if args[0].Text == drives[i] {
				p.drive = Drive(i)
				p.note(driveName)
			}
		}
	}
}

// driveSetting is the drive carried by m, of which nil carries none.
func (m *Macros) driveSetting() Drive {
	if m == nil {
		return DriveNone
	}
	return m.drive
}
