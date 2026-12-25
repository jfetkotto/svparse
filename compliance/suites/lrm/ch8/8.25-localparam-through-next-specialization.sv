// lrm: 8.25 6.20.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  class C #(int i = 0);
    localparam int V = C#(i + 1)::V;
  endclass
  logic [C#(2)::V : 0] x;
endmodule
