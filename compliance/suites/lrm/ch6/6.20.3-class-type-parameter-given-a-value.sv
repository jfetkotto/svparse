// lrm: 6.20.3
// expect: error
// kind: semantic
// error-line: 12
//
// T is a type parameter.
class C #(type T = int);
  localparam int q = $bits(T);
endclass
module m;
  int i;
  initial i = C#(5)::q;
endmodule
