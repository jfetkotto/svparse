// lrm: 22.4
// expect: error
// kind: syntax
// error-line: 6
// An include of a file that does not exist is an error.
`include "no_such_file_anywhere.svh"
module m; endmodule
