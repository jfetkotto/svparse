// lrm: 26.3
// expect: error
// kind: semantic
package p; int a; endpackage
module m; int n; initial n = p::nosuch; endmodule
