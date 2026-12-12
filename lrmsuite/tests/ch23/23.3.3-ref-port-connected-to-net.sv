// lrm: 23.3.3
// expect: error
// kind: semantic
// error-line: 6
module sub (ref logic a); endmodule
module top; wire w; sub u (.a(w)); endmodule
