// lrm: 26.2
// expect: error
// kind: semantic
// error-line: 7
module top; int x; endmodule
package p;
  int y = top.x;
endpackage
