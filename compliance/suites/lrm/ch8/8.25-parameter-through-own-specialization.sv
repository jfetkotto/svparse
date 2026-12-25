// lrm: 8.25 6.20.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  class C #(int i = 0);
    localparam int V = C#(1)::V;
  endclass
  localparam int X = C#(1)::V;
  logic [X : 0] y;
endmodule
