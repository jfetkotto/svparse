// lrm: 20.7 6.23 8.19
// expect: error
// kind: semantic
// error-line: 7
class C;
  logic [12:0] prop;
  localparam int N = $size(prop);
endclass
module m;
  C obj;
  if (C::N != 13) $error("width");
endmodule
