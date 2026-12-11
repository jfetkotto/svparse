// lrm: 26.3
// expect: error
// kind: semantic
package p; int a; endpackage
package q; int a; endpackage
module m;
  import p::a;
  import q::a;
endmodule
