// lrm: 26.4
// expect: error
// kind: syntax
// error-line: 10
// A package import in a header is followed by a parameter port list or a port
// list (footnote 1 of module_ansi_header).
package p;
endpackage

module m import p::*; endmodule
