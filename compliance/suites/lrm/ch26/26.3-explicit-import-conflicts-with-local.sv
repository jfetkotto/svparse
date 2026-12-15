// lrm: 26.3
// expect: error
// kind: semantic
// error-line: 8
package p; int a; endpackage
module m;
  int a;
  import p::a;
endmodule
