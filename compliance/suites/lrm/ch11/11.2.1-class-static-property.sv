// lrm: 11.2.1 6.20.4
// expect: error
// kind: semantic
// error-line: 7
class C; static int s=3; endclass
module top;
  localparam int a=C::s;
endmodule
