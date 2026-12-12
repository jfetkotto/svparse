// lrm: 26.3
// expect: error
// kind: semantic
// error-line: 9
package p; int a; endpackage
package q; int a; endpackage
module m;
  import p::a;
  import q::a;
endmodule
