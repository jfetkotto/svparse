// lrm: 5.6.1 16.8
// expect: pass
// A formal argument of a sequence or property declared escaped is used, and
// bound by name, with its plain name.
module m(input logic clk, a, b);
  sequence \s1 (x, \y );
    x ##1 y;
  endsequence
  property p1(\x );
    @(posedge clk) s1(x, .y(b));
  endproperty
  assert property (\p1 (a));
endmodule
