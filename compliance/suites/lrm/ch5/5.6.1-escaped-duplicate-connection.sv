// lrm: 5.6.1 23.3.2.2
// expect: error
// kind: semantic
// error-line: 9
module sub(input logic a);
endmodule
module m;
  logic x;
  sub u(.a(x), .\a (x));
endmodule
