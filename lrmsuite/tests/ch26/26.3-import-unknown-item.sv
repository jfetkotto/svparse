// lrm: 26.3
// expect: error
// kind: semantic
// error-line: 6
package p; int a; endpackage
module m; import p::nosuch; endmodule
