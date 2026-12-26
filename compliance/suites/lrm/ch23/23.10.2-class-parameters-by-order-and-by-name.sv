// lrm: 23.10.2 8.25
// expect: error
// kind: semantic
// error-line: 12
// "The two types of module instance parameter value assignment shall not be
// mixed", which the parameters of a class follow.
module m;
  class C #(int n = 1, type T = int);
    localparam int V = n + $bits(T);
  endclass
  int x;
  initial x = C#(2, .T(byte))::V;
  int y = C#(2, byte)::V + C#(.n(2), .T(byte))::V;
endmodule
