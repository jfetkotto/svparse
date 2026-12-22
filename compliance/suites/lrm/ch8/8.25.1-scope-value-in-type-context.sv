// lrm: 8.25.1 10.8 6.20.2
// expect: pass
// The parameter values of a specialization named before :: are evaluated as
// those of any specialization (10.8): 8'hFF + 8'h01 is 256 for an int
// parameter, and a parameter declared signed with no range keeps the size of
// its value (6.20.2).
module m;
  class C #(int N = 1); typedef logic [N-1:0] t; endclass
  class S #(parameter signed N = 0); typedef logic [$bits(N)-1:0] t; endclass
  localparam int A = $bits(C#(8'hFF + 8'h01)::t);
  localparam int B = $bits(S#(4'd5)::t);
  if (A != 256) begin : bad_a $error("A is %0d", A); end
  if (B != 4) begin : bad_b $error("B is %0d", B); end
endmodule
