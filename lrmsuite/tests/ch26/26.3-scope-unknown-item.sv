// lrm: 26.3
// expect: error
// kind: semantic
// error-line: 6
package p; int a; endpackage
module m; int n; initial n = p::nosuch; endmodule
