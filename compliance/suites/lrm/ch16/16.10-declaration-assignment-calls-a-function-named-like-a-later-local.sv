// lrm: 16.10 16.8.2
// expect: pass
// The declaration assignment of an assertion local variable may refer to a
// previously declared local variable (LRM 16.10); w is declared after z, so
// w(1) is resolved upward from the declaration (LRM 16.8.2) to the module's
// function w. In the bodies, w is the local variable.
module m;
  logic clk, a;
  function int w(int x); return x; endfunction
  sequence s1;
    int z = w(1), w = 2;
    (a, z = w) ##1 z == 1;
  endsequence
  sequence s2;
    int z = w(1);
    int w = 3;
    (a, z = w) ##1 z == 1;
  endsequence
  property p1;
    int z = w(1), w = 2;
    (a, z = w) |-> z == 1;
  endproperty
  property p2;
    int z = w(1);
    int w = 3;
    (a, z = w) |-> z == 1;
  endproperty
  assert property (@(posedge clk) s1);
  assert property (@(posedge clk) s2);
  assert property (@(posedge clk) p1);
  assert property (@(posedge clk) p2);
endmodule
