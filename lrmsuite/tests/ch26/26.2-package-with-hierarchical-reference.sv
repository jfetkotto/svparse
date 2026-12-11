// lrm: 26.2
// expect: error
// kind: semantic
module top; int x; endmodule
package p;
  int y = top.x;
endpackage
