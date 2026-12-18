// lrm: 16.7
// expect: pass
// A boolean term of a sequence is an expression_or_dist (Annex A.2.10), so an
// assertion may carry a dist, in any of the assertion statements.
module m(input clk, input req, input [3:0] a, input b);
  assume property (@(posedge clk) req dist {0 := 40, 1 := 60});
  assert property (@(posedge clk) a dist {[0:3] :/ 2, 4'd7 := 1} |-> b);
  cover property (@(posedge clk) b ##1 a dist {1, 2});
  sequence s;
    a dist {1 := 1} throughout b ##1 b;
  endsequence
  property p;
    @(posedge clk) disable iff (!req) a dist {3 := 1} ##1 b;
  endproperty
  assert property (p);
endmodule
